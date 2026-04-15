# Adding a New Channel

## 1. Create the adapter file

Create `src/channels/my_platform.rs`:

```rust
use async_trait::async_trait;
use tokio::sync::mpsc;
use tracing::{info, warn};

use crate::channels::traits::{Channel, ChannelMessage, SendMessage};

pub struct MyPlatformChannel {
    token: String,
    client: reqwest::Client,
}

impl MyPlatformChannel {
    pub fn new(token: &str) -> Self {
        Self {
            token: token.to_string(),
            client: reqwest::Client::new(),
        }
    }
}

#[async_trait]
impl Channel for MyPlatformChannel {
    fn name(&self) -> &str {
        "my_platform"
    }

    async fn send(&self, message: &SendMessage) -> anyhow::Result<()> {
        // POST to platform API
        self.client
            .post("https://api.myplatform.com/send")
            .bearer_auth(&self.token)
            .json(&serde_json::json!({
                "to": message.recipient,
                "text": message.content,
            }))
            .send()
            .await?;
        Ok(())
    }

    async fn listen(&self, tx: mpsc::Sender<ChannelMessage>) -> anyhow::Result<()> {
        info!("my_platform: starting listener");
        loop {
            // Poll for new messages
            let resp = self.client
                .get("https://api.myplatform.com/messages")
                .bearer_auth(&self.token)
                .send()
                .await?;

            let messages: Vec<serde_json::Value> = resp.json().await?;

            for msg in messages {
                let inbound = ChannelMessage {
                    id: msg["id"].as_str().unwrap_or("").to_string(),
                    sender: msg["from"].as_str().unwrap_or("").to_string(),
                    reply_target: msg["from"].as_str().unwrap_or("").to_string(),
                    content: msg["text"].as_str().unwrap_or("").to_string(),
                    channel: "my_platform".into(),
                    timestamp: 0,
                    thread_ts: None,
                    interruption_scope_id: None,
                    attachments: vec![],
                };

                if tx.send(inbound).await.is_err() {
                    return Ok(());
                }
            }

            tokio::time::sleep(std::time::Duration::from_secs(3)).await;
        }
    }
}
```

## 2. Register in mod.rs

Add to `src/channels/mod.rs`:

```rust
pub mod my_platform;
```

If the channel needs external crates, use a feature gate:

```rust
#[cfg(feature = "my-platform")]
pub mod my_platform;
```

## 3. Optional: Add streaming support

Override trait methods for richer delivery:

```rust
fn supports_draft_updates(&self) -> bool { true }

async fn send_draft(&self, message: &SendMessage) -> anyhow::Result<Option<String>> {
    // Send initial message, return platform message ID
}

async fn update_draft(&self, recipient: &str, message_id: &str, text: &str) -> anyhow::Result<()> {
    // Edit the message in-place with new content
}

async fn finalize_draft(&self, recipient: &str, message_id: &str, text: &str) -> anyhow::Result<()> {
    // Final edit with complete formatted response
}
```

## 4. Wire into the gateway

In `src/main.rs`, add registration:

```rust
"my_platform" => {
    let ch = MyPlatformChannel::new(&channel_config.token.unwrap_or_default());
    gateway.register("my_platform", Arc::new(ch)).await;
}
```

## 5. Add config section

In `channels-gateway.toml`:

```toml
[channels.my_platform]
enabled = true
token = "api-token-here"
```

## Checklist

- [ ] Implement `Channel` trait (name, send, listen)
- [ ] Handle platform message limits (chunking)
- [ ] Handle platform-specific formatting (Markdown variants)
- [ ] Add allowed_senders filtering if needed
- [ ] Add typing indicators if platform supports them
- [ ] Add error retry with backoff in listen loop
- [ ] Register in mod.rs
- [ ] Wire in main.rs
- [ ] Add config section
- [ ] Test with real platform credentials
