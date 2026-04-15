//! Gateway orchestrator — manages channel lifecycle and message routing.
//!
//! This replaces OpenClaw's 11,738-line mod.rs with a clean, decoupled design.
//! The gateway:
//! 1. Spawns listeners for each enabled channel
//! 2. Receives inbound messages via mpsc
//! 3. Forwards them to the OpenClaw agent service (via SaaS-Core)
//! 4. Routes agent responses back through the appropriate channel

use std::collections::HashMap;
use std::sync::Arc;
use std::time::Duration;

use tokio::sync::{mpsc, RwLock};
use tracing::{error, info, warn};

use uuid::Uuid;

use crate::config::{ChannelConfig, ForwardMode, GatewayConfig};
use crate::debounce::{DebounceResult, MessageDebouncer};
use crate::store::ChannelStore;
use crate::traits::Channel;
use crate::types::{InboundMessage, OutboundMessage};

/// The gateway orchestrator.
pub struct Gateway {
    channels: RwLock<HashMap<String, Arc<dyn Channel>>>,
    config: GatewayConfig,
    debouncer: MessageDebouncer,
    agent_client: reqwest::Client,
    /// Cache of sender → session_id for conversation continuity.
    sessions: RwLock<HashMap<String, String>>,
}

impl Gateway {
    /// Create a new gateway from config.
    pub fn new(config: GatewayConfig) -> Self {
        let debouncer = MessageDebouncer::new(Duration::from_millis(config.debounce_ms));

        Self {
            channels: RwLock::new(HashMap::new()),
            config,
            debouncer,
            agent_client: reqwest::Client::builder()
                .timeout(Duration::from_secs(300))
                .build()
                .unwrap_or_default(),
            sessions: RwLock::new(HashMap::new()),
        }
    }

    /// Register a channel adapter.
    pub async fn register(&self, name: &str, channel: Arc<dyn Channel>) {
        self.channels
            .write()
            .await
            .insert(name.to_string(), channel);
        info!(channel = name, "registered channel");
    }

    /// Start all registered channel listeners.
    /// Returns the inbound message receiver for the main loop.
    pub async fn start_listeners(&self) -> mpsc::Receiver<InboundMessage> {
        let (tx, rx) = mpsc::channel(256);
        let channels = self.channels.read().await;

        for (name, channel) in channels.iter() {
            let tx = tx.clone();
            let channel = Arc::clone(channel);
            let name = name.clone();

            tokio::spawn(async move {
                info!(channel = %name, "starting listener");
                loop {
                    if let Err(e) = channel.listen(tx.clone()).await {
                        error!(channel = %name, error = %e, "listener failed, restarting in 10s");
                        tokio::time::sleep(Duration::from_secs(10)).await;
                    }
                }
            });
        }

        rx
    }

    /// Run the main message processing loop.
    pub async fn run(self: &Arc<Self>, mut rx: mpsc::Receiver<InboundMessage>) {
        info!("gateway: message processing loop started");

        while let Some(msg) = rx.recv().await {
            let gateway = Arc::clone(self);
            tokio::spawn(async move {
                if let Err(e) = gateway.process_message(msg).await {
                    error!(error = %e, "failed to process inbound message");
                }
            });
        }
    }

    /// Process a single inbound message: debounce → forward → (optionally) send response.
    async fn process_message(&self, msg: InboundMessage) -> anyhow::Result<()> {
        let sender_key = format!("{}:{}", msg.channel, msg.sender);

        // Debounce rapid messages from the same sender
        let content = match self.debouncer.debounce(&sender_key, &msg.content).await {
            DebounceResult::Passthrough(text) => text,
            DebounceResult::Pending(rx) => match rx.await {
                Ok(combined) => combined,
                Err(_) => return Ok(()), // Superseded by newer message
            },
        };

        // Show typing indicator
        if let Some(channel) = self.channels.read().await.get(&msg.channel) {
            let _ = channel.start_typing(&msg.reply_target).await;
        }

        match self.config.forward_mode {
            ForwardMode::Webhook => {
                // Webhook mode: POST raw message to forward_url, optionally send response
                let response = self.forward_to_webhook(&msg, &content).await?;
                if let Some(reply) = response {
                    let outbound = OutboundMessage::new(reply, &msg.reply_target)
                        .in_thread(msg.thread_ts);
                    self.send(&msg.channel, &outbound).await?;
                }
            }
            ForwardMode::Agent => {
                // Agent mode: forward to SaaS-Core → claude-rust, always reply
                let response = self.forward_to_agent(&msg, &content).await?;
                let outbound = OutboundMessage::new(response, &msg.reply_target)
                    .in_thread(msg.thread_ts);
                self.send(&msg.channel, &outbound).await?;
            }
        }

        Ok(())
    }

    /// Forward a message to SaaS-Core → claude-rust ACP.
    /// Manages session lifecycle: creates session on first message per sender,
    /// reuses for subsequent messages.
    async fn forward_to_agent(
        &self,
        msg: &InboundMessage,
        content: &str,
    ) -> anyhow::Result<String> {
        let sender_key = format!("{}:{}", msg.channel, msg.sender);
        let base_url = &self.config.agent_url;

        // Get or create session for this sender
        let session_id = {
            let sessions = self.sessions.read().await;
            sessions.get(&sender_key).cloned()
        };

        let session_id = match session_id {
            Some(id) => id,
            None => {
                // Create new session via SaaS-Core
                let resp = self
                    .agent_client
                    .post(format!("{}/api/chat/sessions", base_url))
                    .header("X-Project-Slug", &msg.channel)
                    .json(&serde_json::json!({}))
                    .send()
                    .await?;

                if !resp.status().is_success() {
                    let body = resp.text().await.unwrap_or_default();
                    anyhow::bail!("failed to create session: {body}");
                }

                let body: serde_json::Value = resp.json().await?;
                let id = body["session_id"]
                    .as_str()
                    .ok_or_else(|| anyhow::anyhow!("no session_id in response"))?
                    .to_string();

                self.sessions.write().await.insert(sender_key.clone(), id.clone());
                info!(sender = %sender_key, session = %id, "created new session");
                id
            }
        };

        // Send message via SaaS-Core (non-streaming for simplicity in channel context)
        let resp = self
            .agent_client
            .post(format!("{}/api/chat/sessions/{}/message", base_url, session_id))
            .header("X-Project-Slug", &msg.channel)
            .json(&serde_json::json!({ "message": content }))
            .send()
            .await?;

        if !resp.status().is_success() {
            let status = resp.status();
            let body = resp.text().await.unwrap_or_default();

            // If session expired/invalid, clear cache and retry once
            if status.as_u16() == 404 || status.as_u16() == 410 {
                self.sessions.write().await.remove(&sender_key);
                warn!(session = %session_id, "session expired, will recreate on next message");
            }

            anyhow::bail!("agent returned {status}: {body}");
        }

        let body: serde_json::Value = resp.json().await?;

        // Extract response text from ACP result
        // ACP returns { result: { stop_reason: "end_turn" } } with content in notifications
        // For non-streaming, the result contains the full response
        let response = body["result"]
            .as_str()
            .or_else(|| body["result"]["text"].as_str())
            .or_else(|| body["content"].as_str())
            .unwrap_or("(no response)")
            .to_string();

        Ok(response)
    }

    /// Forward a message to an external webhook endpoint (e.g. BPMS).
    /// Returns an optional reply text — if the webhook response contains a
    /// `reply` field, the gateway sends it back through the originating channel.
    async fn forward_to_webhook(
        &self,
        msg: &InboundMessage,
        content: &str,
    ) -> anyhow::Result<Option<String>> {
        let forward_url = self
            .config
            .forward_url
            .as_deref()
            .or(Some(self.config.agent_url.as_str()))
            .unwrap_or("http://127.0.0.1:9090/webhooks/channel-message");

        let payload = serde_json::json!({
            "channel_type": msg.channel,
            "sender": {
                "id": msg.sender,
                "reply_target": msg.reply_target,
            },
            "message": {
                "id": msg.id,
                "content": content,
                "timestamp": msg.timestamp,
                "thread_ts": msg.thread_ts,
            },
            "metadata": {
                "interruption_scope_id": msg.interruption_scope_id,
                "attachment_count": msg.attachments.len(),
            }
        });

        let resp = self
            .agent_client
            .post(forward_url)
            .header("Content-Type", "application/json")
            .json(&payload)
            .send()
            .await?;

        if !resp.status().is_success() {
            let status = resp.status();
            let body = resp.text().await.unwrap_or_default();
            anyhow::bail!("webhook forward returned {status}: {body}");
        }

        // If the webhook returns a reply, send it back through the channel
        let body: serde_json::Value = resp.json().await.unwrap_or(serde_json::json!({}));
        let reply = body["reply"].as_str().map(|s| s.to_string());

        Ok(reply)
    }

    /// Send a message through a specific channel.
    pub async fn send(&self, channel_name: &str, message: &OutboundMessage) -> anyhow::Result<()> {
        let channels = self.channels.read().await;
        let channel = channels
            .get(channel_name)
            .ok_or_else(|| anyhow::anyhow!("unknown channel: {channel_name}"))?;

        channel.send(message).await
    }

    /// Handle an inbound webhook from a platform.
    pub async fn handle_webhook(&self, _channel: &str, _body: &str) -> anyhow::Result<()> {
        // TODO: Parse platform-specific webhook payload and inject into message queue
        warn!("webhook handler not yet implemented");
        Ok(())
    }

    /// Reload channels from the store (database mode).
    ///
    /// Loads all enabled channel instances and logs them. Actual adapter
    /// construction is deferred until the channel trait bridge is implemented.
    pub async fn reload_channels(&self, store: &dyn ChannelStore) {
        match store.list_enabled().await {
            Ok(instances) => {
                info!(count = instances.len(), "reload_channels: loaded enabled instances from store");
                for inst in &instances {
                    info!(
                        id = %inst.id,
                        tenant = %inst.tenant_id,
                        channel_type = %inst.channel_type,
                        name = %inst.name,
                        "channel instance loaded (adapter construction pending)"
                    );
                }
            }
            Err(e) => {
                error!(error = %e, "reload_channels: failed to load channel instances");
            }
        }
    }

    /// Stop a specific channel listener by instance ID.
    pub async fn stop_channel(&self, instance_id: Uuid) {
        let key = instance_id.to_string();
        let removed = self.channels.write().await.remove(&key);
        if removed.is_some() {
            info!(id = %instance_id, "channel stopped");
        }
    }

    /// Start a single channel instance.
    ///
    /// Adapter construction is deferred until the channel trait bridge is
    /// implemented; for now this logs the intent.
    pub async fn start_channel(&self, instance: &crate::store::ChannelInstance) {
        info!(
            id = %instance.id,
            channel_type = %instance.channel_type,
            "start_channel: would start adapter (pending trait bridge)"
        );
    }

    /// Get status of all registered channels.
    pub async fn channel_status(&self) -> Vec<serde_json::Value> {
        let channels = self.channels.read().await;
        let mut status = Vec::new();

        for (name, channel) in channels.iter() {
            let healthy = channel.health_check().await;
            status.push(serde_json::json!({
                "name": name,
                "healthy": healthy,
                "supports_drafts": channel.supports_draft_updates(),
                "supports_multi_message": channel.supports_multi_message_streaming(),
            }));
        }

        status
    }
}
