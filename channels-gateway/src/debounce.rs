//! Inbound message debouncing for rapid senders.
//!
//! Accumulates rapid messages per sender within a configurable time window and
//! emits them as a single concatenated message, reducing unnecessary agent runs.
//!
//! Adapted from OpenClaw — zero coupling to OpenClaw runtime.

use std::collections::HashMap;
use std::sync::Arc;
use std::time::Duration;

use tokio::sync::Mutex;
use tokio::task::JoinHandle;

/// Result of submitting a message to the debouncer.
pub enum DebounceResult {
    /// The message was accumulated; wait on the receiver for the combined result.
    Pending(tokio::sync::oneshot::Receiver<String>),
    /// Debouncing is disabled (window = 0); pass through immediately.
    Passthrough(String),
}

struct DebouncerEntry {
    messages: Vec<String>,
    timer_handle: JoinHandle<()>,
    result_tx: Option<tokio::sync::oneshot::Sender<String>>,
}

/// Accumulates rapid inbound messages per sender and fires a single combined
/// message after the debounce window elapses without new input.
pub struct MessageDebouncer {
    window: Duration,
    entries: Arc<Mutex<HashMap<String, DebouncerEntry>>>,
}

impl MessageDebouncer {
    /// Create a new debouncer. Zero duration disables debouncing.
    pub fn new(window: Duration) -> Self {
        Self {
            window,
            entries: Arc::new(Mutex::new(HashMap::new())),
        }
    }

    /// Returns `true` when debouncing is active.
    pub fn enabled(&self) -> bool {
        !self.window.is_zero()
    }

    /// Submit a message for debouncing. Each new message resets the timer.
    pub async fn debounce(&self, sender_key: &str, message: &str) -> DebounceResult {
        if !self.enabled() {
            return DebounceResult::Passthrough(message.to_owned());
        }

        let mut entries = self.entries.lock().await;
        let entries_ref = Arc::clone(&self.entries);
        let key = sender_key.to_owned();
        let window = self.window;

        if let Some(entry) = entries.get_mut(&key) {
            entry.timer_handle.abort();
            entry.messages.push(message.to_owned());

            let (tx, rx) = tokio::sync::oneshot::channel();
            entry.result_tx = Some(tx);

            let key_clone = key.clone();
            entry.timer_handle = tokio::spawn(async move {
                tokio::time::sleep(window).await;
                fire_debounced(&entries_ref, &key_clone).await;
            });

            DebounceResult::Pending(rx)
        } else {
            let (tx, rx) = tokio::sync::oneshot::channel();

            let key_clone = key.clone();
            let entries_spawn = Arc::clone(&self.entries);
            let handle = tokio::spawn(async move {
                tokio::time::sleep(window).await;
                fire_debounced(&entries_spawn, &key_clone).await;
            });

            entries.insert(
                key,
                DebouncerEntry {
                    messages: vec![message.to_owned()],
                    timer_handle: handle,
                    result_tx: Some(tx),
                },
            );

            DebounceResult::Pending(rx)
        }
    }
}

async fn fire_debounced(entries: &Mutex<HashMap<String, DebouncerEntry>>, key: &str) {
    let mut map = entries.lock().await;
    if let Some(entry) = map.remove(key) {
        let combined = entry.messages.join("\n");
        if let Some(tx) = entry.result_tx {
            let _ = tx.send(combined);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn passthrough_when_disabled() {
        let d = MessageDebouncer::new(Duration::ZERO);
        assert!(!d.enabled());
        match d.debounce("user1", "hello").await {
            DebounceResult::Passthrough(msg) => assert_eq!(msg, "hello"),
            DebounceResult::Pending(_) => panic!("expected Passthrough"),
        }
    }

    #[tokio::test]
    async fn single_message_fires_after_window() {
        let d = MessageDebouncer::new(Duration::from_millis(50));
        let rx = match d.debounce("user1", "hello").await {
            DebounceResult::Pending(rx) => rx,
            DebounceResult::Passthrough(_) => panic!("expected Pending"),
        };
        assert_eq!(rx.await.unwrap(), "hello");
    }

    #[tokio::test]
    async fn multiple_messages_concatenated() {
        let d = MessageDebouncer::new(Duration::from_millis(100));
        let _rx1 = match d.debounce("user1", "hello").await {
            DebounceResult::Pending(rx) => rx,
            _ => panic!(),
        };
        tokio::time::sleep(Duration::from_millis(30)).await;
        let rx2 = match d.debounce("user1", "world").await {
            DebounceResult::Pending(rx) => rx,
            _ => panic!(),
        };
        assert_eq!(rx2.await.unwrap(), "hello\nworld");
    }

    #[tokio::test]
    async fn different_senders_independent() {
        let d = MessageDebouncer::new(Duration::from_millis(50));
        let rx_a = match d.debounce("alice", "hi alice").await {
            DebounceResult::Pending(rx) => rx,
            _ => panic!(),
        };
        let rx_b = match d.debounce("bob", "hi bob").await {
            DebounceResult::Pending(rx) => rx,
            _ => panic!(),
        };
        assert_eq!(rx_a.await.unwrap(), "hi alice");
        assert_eq!(rx_b.await.unwrap(), "hi bob");
    }
}
