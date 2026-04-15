//! Gateway configuration — loaded from TOML or environment variables.

use serde::{Deserialize, Serialize};
use std::collections::HashMap;

/// Forward mode for inbound messages.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
#[serde(rename_all = "lowercase")]
pub enum ForwardMode {
    /// Forward to an AI agent service (SaaS-Core → claude-rust ACP). Default.
    Agent,
    /// Forward raw message as JSON POST to a webhook URL (e.g. BPMS).
    Webhook,
}

impl Default for ForwardMode {
    fn default() -> Self {
        ForwardMode::Agent
    }
}

/// Top-level gateway configuration.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GatewayConfig {
    /// Server listen address.
    #[serde(default = "default_listen")]
    pub listen: String,
    /// Server port.
    #[serde(default = "default_port")]
    pub port: u16,
    /// SaaS-Core URL (routes to claude-rust ACP behind the scenes).
    #[serde(default = "default_agent_url")]
    pub agent_url: String,
    /// Forward mode: "agent" (default) or "webhook".
    #[serde(default)]
    pub forward_mode: ForwardMode,
    /// Webhook forward URL (required when forward_mode = "webhook").
    /// Inbound messages are POSTed here as JSON.
    #[serde(default)]
    pub forward_url: Option<String>,
    /// Message debounce window in milliseconds. 0 = disabled.
    #[serde(default = "default_debounce_ms")]
    pub debounce_ms: u64,
    /// Configuration mode: "file" (static TOML) or "database" (multi-tenant SaaS).
    #[serde(default = "default_config_mode")]
    pub config_mode: String,
    /// PostgreSQL connection URL (required when config_mode = "database").
    #[serde(default)]
    pub database_url: Option<String>,
    /// Bearer token for the admin API (optional, no auth if unset).
    #[serde(default)]
    pub admin_auth_token: Option<String>,
    /// Hex-encoded AES-256 encryption key for channel secrets (64 hex chars).
    #[serde(default)]
    pub encryption_key: Option<String>,
    /// Channel configurations.
    #[serde(default)]
    pub channels: HashMap<String, ChannelConfig>,
}

/// Per-channel configuration.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ChannelConfig {
    /// Whether this channel is enabled.
    #[serde(default = "default_true")]
    pub enabled: bool,
    /// Bot token or API key.
    #[serde(default)]
    pub token: Option<String>,
    /// Webhook secret for verifying inbound webhooks.
    #[serde(default)]
    pub webhook_secret: Option<String>,
    /// Allowed sender IDs. Empty = allow all.
    #[serde(default)]
    pub allowed_senders: Vec<String>,
    /// Platform-specific extra configuration.
    #[serde(default)]
    pub extra: HashMap<String, serde_json::Value>,
}

impl Default for GatewayConfig {
    fn default() -> Self {
        Self {
            listen: default_listen(),
            port: default_port(),
            agent_url: default_agent_url(),
            forward_mode: ForwardMode::default(),
            forward_url: None,
            debounce_ms: default_debounce_ms(),
            config_mode: default_config_mode(),
            database_url: None,
            admin_auth_token: None,
            encryption_key: None,
            channels: HashMap::new(),
        }
    }
}

impl GatewayConfig {
    /// Load config from a TOML file, falling back to defaults.
    pub fn load(path: &str) -> anyhow::Result<Self> {
        let content = std::fs::read_to_string(path)?;
        let config: Self = toml::from_str(&content)?;
        Ok(config)
    }
}

fn default_config_mode() -> String {
    "file".into()
}
fn default_listen() -> String {
    "0.0.0.0".into()
}
fn default_port() -> u16 {
    3200
}
fn default_agent_url() -> String {
    "http://127.0.0.1:8080".into() // SaaS-Core default port
}
fn default_debounce_ms() -> u64 {
    1500
}
fn default_true() -> bool {
    true
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn default_config_has_sane_values() {
        let c = GatewayConfig::default();
        assert_eq!(c.port, 3200);
        assert_eq!(c.agent_url, "http://127.0.0.1:3100");
        assert_eq!(c.debounce_ms, 1500);
    }

    #[test]
    fn parse_minimal_toml() {
        let toml_str = r#"
            port = 4000

            [channels.telegram]
            token = "123:ABC"
            allowed_senders = ["alice", "bob"]
        "#;
        let config: GatewayConfig = toml::from_str(toml_str).unwrap();
        assert_eq!(config.port, 4000);
        let tg = config.channels.get("telegram").unwrap();
        assert_eq!(tg.token.as_deref(), Some("123:ABC"));
        assert_eq!(tg.allowed_senders.len(), 2);
    }
}
