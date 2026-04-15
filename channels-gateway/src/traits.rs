//! Channel trait — the core abstraction for messaging platform adapters.
//!
//! Adapted from OpenClaw's Channel trait. Each platform (Telegram, Discord,
//! Slack, etc.) implements this trait. The gateway orchestrates multiple
//! channels and bridges them to the OpenClaw agent service via SaaS-Core.

use async_trait::async_trait;
use tokio::sync::mpsc;

use crate::types::{InboundMessage, OutboundMessage};

/// Core channel trait — implement for any messaging platform.
#[async_trait]
pub trait Channel: Send + Sync {
    /// Human-readable channel name (e.g. "telegram", "discord", "slack").
    fn name(&self) -> &str;

    /// Send a message through this channel.
    async fn send(&self, message: &OutboundMessage) -> anyhow::Result<()>;

    /// Start listening for incoming messages (long-running).
    /// Messages are sent through the mpsc channel to the gateway orchestrator.
    async fn listen(&self, tx: mpsc::Sender<InboundMessage>) -> anyhow::Result<()>;

    /// Check if the channel connection is healthy.
    async fn health_check(&self) -> bool {
        true
    }

    /// Signal that the bot is processing (e.g. "typing" indicator).
    async fn start_typing(&self, _recipient: &str) -> anyhow::Result<()> {
        Ok(())
    }

    /// Stop any active typing indicator.
    async fn stop_typing(&self, _recipient: &str) -> anyhow::Result<()> {
        Ok(())
    }

    /// Whether this channel supports progressive draft updates.
    fn supports_draft_updates(&self) -> bool {
        false
    }

    /// Whether this channel supports multi-message streaming delivery.
    fn supports_multi_message_streaming(&self) -> bool {
        false
    }

    /// Minimum delay (ms) between paragraph sends in multi-message mode.
    fn multi_message_delay_ms(&self) -> u64 {
        800
    }

    /// Send an initial draft message. Returns platform message ID for later edits.
    async fn send_draft(&self, _message: &OutboundMessage) -> anyhow::Result<Option<String>> {
        Ok(None)
    }

    /// Update a previously sent draft with new accumulated content.
    async fn update_draft(
        &self,
        _recipient: &str,
        _message_id: &str,
        _text: &str,
    ) -> anyhow::Result<()> {
        Ok(())
    }

    /// Finalize a draft with the complete response.
    async fn finalize_draft(
        &self,
        _recipient: &str,
        _message_id: &str,
        _text: &str,
    ) -> anyhow::Result<()> {
        Ok(())
    }

    /// Cancel and remove a previously sent draft.
    async fn cancel_draft(&self, _recipient: &str, _message_id: &str) -> anyhow::Result<()> {
        Ok(())
    }

    /// Add a reaction (emoji) to a message.
    async fn add_reaction(
        &self,
        _channel_id: &str,
        _message_id: &str,
        _emoji: &str,
    ) -> anyhow::Result<()> {
        Ok(())
    }

    /// Remove a reaction from a message.
    async fn remove_reaction(
        &self,
        _channel_id: &str,
        _message_id: &str,
        _emoji: &str,
    ) -> anyhow::Result<()> {
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    struct DummyChannel;

    #[async_trait]
    impl Channel for DummyChannel {
        fn name(&self) -> &str {
            "dummy"
        }

        async fn send(&self, _message: &OutboundMessage) -> anyhow::Result<()> {
            Ok(())
        }

        async fn listen(&self, tx: mpsc::Sender<InboundMessage>) -> anyhow::Result<()> {
            tx.send(InboundMessage {
                id: "1".into(),
                sender: "tester".into(),
                reply_target: "tester".into(),
                content: "hello".into(),
                channel: "dummy".into(),
                timestamp: 123,
                thread_ts: None,
                interruption_scope_id: None,
                attachments: vec![],
            })
            .await
            .map_err(|e| anyhow::anyhow!(e.to_string()))
        }
    }

    #[tokio::test]
    async fn default_methods_return_success() {
        let ch = DummyChannel;
        assert!(ch.health_check().await);
        assert!(ch.start_typing("bob").await.is_ok());
        assert!(ch.stop_typing("bob").await.is_ok());
        assert!(!ch.supports_draft_updates());
        assert!(!ch.supports_multi_message_streaming());
    }

    #[tokio::test]
    async fn listen_sends_message() {
        let ch = DummyChannel;
        let (tx, mut rx) = mpsc::channel(1);
        ch.listen(tx).await.unwrap();
        let msg = rx.recv().await.expect("should receive message");
        assert_eq!(msg.sender, "tester");
        assert_eq!(msg.content, "hello");
    }
}
