//! Persistence layer for channel instances and sessions.

pub mod postgres;
pub mod memory;
pub mod crypto;
pub mod inmemory;

use async_trait::async_trait;
use serde::{Deserialize, Serialize};
use uuid::Uuid;

/// A channel instance record.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ChannelInstance {
    pub id: Uuid,
    pub tenant_id: String,
    pub channel_type: String,
    pub name: String,
    pub enabled: bool,
    pub config: serde_json::Value,
    pub health_status: String,
    pub health_message: Option<String>,
    pub last_health_check: Option<chrono::DateTime<chrono::Utc>>,
    pub created_at: chrono::DateTime<chrono::Utc>,
    pub updated_at: chrono::DateTime<chrono::Utc>,
}

/// Parameters for creating a channel instance.
#[derive(Debug, Clone, Deserialize)]
pub struct CreateChannelInstance {
    pub tenant_id: String,
    pub channel_type: String,
    pub name: String,
    pub enabled: Option<bool>,
    pub config: serde_json::Value,
}

/// Parameters for updating a channel instance.
#[derive(Debug, Clone, Deserialize)]
pub struct UpdateChannelInstance {
    pub name: Option<String>,
    pub enabled: Option<bool>,
    pub config: Option<serde_json::Value>,
}

/// A channel session record.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ChannelSession {
    pub id: Uuid,
    pub channel_instance_id: Uuid,
    pub tenant_id: String,
    pub sender_id: String,
    pub acp_session_id: Option<String>,
    pub last_message_at: chrono::DateTime<chrono::Utc>,
    pub created_at: chrono::DateTime<chrono::Utc>,
}

/// Trait for channel instance persistence.
#[async_trait]
pub trait ChannelStore: Send + Sync {
    async fn list_by_tenant(&self, tenant_id: &str) -> anyhow::Result<Vec<ChannelInstance>>;
    async fn list_enabled(&self) -> anyhow::Result<Vec<ChannelInstance>>;
    async fn get(&self, id: Uuid) -> anyhow::Result<Option<ChannelInstance>>;
    async fn get_by_token(&self, token: &str) -> anyhow::Result<Option<ChannelInstance>>;
    async fn create(&self, params: CreateChannelInstance) -> anyhow::Result<ChannelInstance>;
    async fn update(&self, id: Uuid, params: UpdateChannelInstance) -> anyhow::Result<Option<ChannelInstance>>;
    async fn delete(&self, id: Uuid) -> anyhow::Result<bool>;
    async fn update_health(&self, id: Uuid, status: &str, message: Option<&str>) -> anyhow::Result<()>;

    // Session methods
    async fn get_session(&self, instance_id: Uuid, sender_id: &str) -> anyhow::Result<Option<ChannelSession>>;
    async fn upsert_session(&self, instance_id: Uuid, tenant_id: &str, sender_id: &str, acp_session_id: &str) -> anyhow::Result<ChannelSession>;
}
