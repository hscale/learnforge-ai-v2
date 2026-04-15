//! Simple in-memory ChannelStore for file mode (no database).

use async_trait::async_trait;
use std::collections::HashMap;
use tokio::sync::RwLock;
use uuid::Uuid;

use super::{ChannelInstance, ChannelSession, ChannelStore, CreateChannelInstance, UpdateChannelInstance};

/// In-memory channel store backed by a HashMap.
pub struct InMemoryStore {
    instances: RwLock<HashMap<Uuid, ChannelInstance>>,
    sessions: RwLock<HashMap<String, ChannelSession>>,
}

impl InMemoryStore {
    pub fn new() -> Self {
        Self {
            instances: RwLock::new(HashMap::new()),
            sessions: RwLock::new(HashMap::new()),
        }
    }
}

#[async_trait]
impl ChannelStore for InMemoryStore {
    async fn list_by_tenant(&self, tenant_id: &str) -> anyhow::Result<Vec<ChannelInstance>> {
        let map = self.instances.read().await;
        Ok(map.values().filter(|i| i.tenant_id == tenant_id).cloned().collect())
    }

    async fn list_enabled(&self) -> anyhow::Result<Vec<ChannelInstance>> {
        let map = self.instances.read().await;
        Ok(map.values().filter(|i| i.enabled).cloned().collect())
    }

    async fn get(&self, id: Uuid) -> anyhow::Result<Option<ChannelInstance>> {
        Ok(self.instances.read().await.get(&id).cloned())
    }

    async fn get_by_token(&self, _token: &str) -> anyhow::Result<Option<ChannelInstance>> {
        Ok(None)
    }

    async fn create(&self, params: CreateChannelInstance) -> anyhow::Result<ChannelInstance> {
        let now = chrono::Utc::now();
        let inst = ChannelInstance {
            id: Uuid::new_v4(),
            tenant_id: params.tenant_id,
            channel_type: params.channel_type,
            name: params.name,
            enabled: params.enabled.unwrap_or(true),
            config: params.config,
            health_status: "unknown".to_string(),
            health_message: None,
            last_health_check: None,
            created_at: now,
            updated_at: now,
        };
        self.instances.write().await.insert(inst.id, inst.clone());
        Ok(inst)
    }

    async fn update(&self, id: Uuid, params: UpdateChannelInstance) -> anyhow::Result<Option<ChannelInstance>> {
        let mut map = self.instances.write().await;
        if let Some(inst) = map.get_mut(&id) {
            if let Some(name) = params.name { inst.name = name; }
            if let Some(enabled) = params.enabled { inst.enabled = enabled; }
            if let Some(config) = params.config { inst.config = config; }
            inst.updated_at = chrono::Utc::now();
            Ok(Some(inst.clone()))
        } else {
            Ok(None)
        }
    }

    async fn delete(&self, id: Uuid) -> anyhow::Result<bool> {
        Ok(self.instances.write().await.remove(&id).is_some())
    }

    async fn update_health(&self, id: Uuid, status: &str, message: Option<&str>) -> anyhow::Result<()> {
        if let Some(inst) = self.instances.write().await.get_mut(&id) {
            inst.health_status = status.to_string();
            inst.health_message = message.map(|s| s.to_string());
            inst.last_health_check = Some(chrono::Utc::now());
        }
        Ok(())
    }

    async fn get_session(&self, instance_id: Uuid, sender_id: &str) -> anyhow::Result<Option<ChannelSession>> {
        let key = format!("{}:{}", instance_id, sender_id);
        Ok(self.sessions.read().await.get(&key).cloned())
    }

    async fn upsert_session(&self, instance_id: Uuid, tenant_id: &str, sender_id: &str, acp_session_id: &str) -> anyhow::Result<ChannelSession> {
        let key = format!("{}:{}", instance_id, sender_id);
        let now = chrono::Utc::now();
        let session = ChannelSession {
            id: Uuid::new_v4(),
            channel_instance_id: instance_id,
            tenant_id: tenant_id.to_string(),
            sender_id: sender_id.to_string(),
            acp_session_id: Some(acp_session_id.to_string()),
            last_message_at: now,
            created_at: now,
        };
        self.sessions.write().await.insert(key, session.clone());
        Ok(session)
    }
}
