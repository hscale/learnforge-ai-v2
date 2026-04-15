//! In-memory cache wrapping a [`ChannelStore`] for fast reads.

use std::collections::HashMap;
use std::sync::Arc;

use async_trait::async_trait;
use tokio::sync::RwLock;
use tracing::{debug, error, info};
use uuid::Uuid;

use super::{ChannelInstance, ChannelSession, ChannelStore, CreateChannelInstance, UpdateChannelInstance};

/// A caching layer that serves reads from memory and delegates writes to an
/// inner persistent store, then updates the cache.
pub struct CachedStore {
    inner: Arc<dyn ChannelStore>,
    cache: RwLock<HashMap<Uuid, ChannelInstance>>,
}

impl CachedStore {
    /// Create a new cached store wrapping the given inner store.
    pub fn new(inner: Arc<dyn ChannelStore>) -> Self {
        Self {
            inner,
            cache: RwLock::new(HashMap::new()),
        }
    }

    /// Reload all enabled channel instances from the inner store into the cache.
    pub async fn refresh(&self) -> anyhow::Result<()> {
        let instances = self.inner.list_enabled().await?;
        let mut map = HashMap::with_capacity(instances.len());
        for inst in instances {
            map.insert(inst.id, inst);
        }
        let count = map.len();
        *self.cache.write().await = map;
        debug!(count, "cache refreshed");
        Ok(())
    }

    /// Spawn a background task that refreshes the cache every 30 seconds.
    ///
    /// Returns a `JoinHandle` that can be used to abort the task on shutdown.
    pub fn spawn_refresh_task(self: &Arc<Self>) -> tokio::task::JoinHandle<()> {
        let store = Arc::clone(self);
        tokio::spawn(async move {
            let mut interval = tokio::time::interval(std::time::Duration::from_secs(30));
            loop {
                interval.tick().await;
                if let Err(e) = store.refresh().await {
                    error!(error = %e, "background cache refresh failed");
                }
            }
        })
    }

    /// Get a snapshot of all cached instances.
    pub async fn cached_instances(&self) -> Vec<ChannelInstance> {
        self.cache.read().await.values().cloned().collect()
    }
}

#[async_trait]
impl ChannelStore for CachedStore {
    async fn list_by_tenant(&self, tenant_id: &str) -> anyhow::Result<Vec<ChannelInstance>> {
        let cache = self.cache.read().await;
        let result: Vec<ChannelInstance> = cache
            .values()
            .filter(|inst| inst.tenant_id == tenant_id)
            .cloned()
            .collect();
        Ok(result)
    }

    async fn list_enabled(&self) -> anyhow::Result<Vec<ChannelInstance>> {
        let cache = self.cache.read().await;
        let result: Vec<ChannelInstance> = cache
            .values()
            .filter(|inst| inst.enabled)
            .cloned()
            .collect();
        Ok(result)
    }

    async fn get(&self, id: Uuid) -> anyhow::Result<Option<ChannelInstance>> {
        let cache = self.cache.read().await;
        Ok(cache.get(&id).cloned())
    }

    async fn get_by_token(&self, token: &str) -> anyhow::Result<Option<ChannelInstance>> {
        let cache = self.cache.read().await;
        let found = cache.values().find(|inst| {
            inst.config
                .get("token")
                .and_then(|v| v.as_str())
                .map(|t| t == token)
                .unwrap_or(false)
        });
        Ok(found.cloned())
    }

    async fn create(&self, params: CreateChannelInstance) -> anyhow::Result<ChannelInstance> {
        let instance = self.inner.create(params).await?;
        if instance.enabled {
            self.cache
                .write()
                .await
                .insert(instance.id, instance.clone());
        }
        Ok(instance)
    }

    async fn update(
        &self,
        id: Uuid,
        params: UpdateChannelInstance,
    ) -> anyhow::Result<Option<ChannelInstance>> {
        let updated = self.inner.update(id, params).await?;
        if let Some(ref inst) = updated {
            let mut cache = self.cache.write().await;
            if inst.enabled {
                cache.insert(inst.id, inst.clone());
            } else {
                cache.remove(&inst.id);
            }
        }
        Ok(updated)
    }

    async fn delete(&self, id: Uuid) -> anyhow::Result<bool> {
        let deleted = self.inner.delete(id).await?;
        if deleted {
            self.cache.write().await.remove(&id);
        }
        Ok(deleted)
    }

    async fn update_health(
        &self,
        id: Uuid,
        status: &str,
        message: Option<&str>,
    ) -> anyhow::Result<()> {
        self.inner.update_health(id, status, message).await?;

        let mut cache = self.cache.write().await;
        if let Some(inst) = cache.get_mut(&id) {
            inst.health_status = status.to_string();
            inst.health_message = message.map(|s| s.to_string());
            inst.last_health_check = Some(chrono::Utc::now());
        }
        Ok(())
    }

    async fn get_session(
        &self,
        instance_id: Uuid,
        sender_id: &str,
    ) -> anyhow::Result<Option<ChannelSession>> {
        // Sessions are not cached — always delegate to inner store.
        self.inner.get_session(instance_id, sender_id).await
    }

    async fn upsert_session(
        &self,
        instance_id: Uuid,
        tenant_id: &str,
        sender_id: &str,
        acp_session_id: &str,
    ) -> anyhow::Result<ChannelSession> {
        self.inner
            .upsert_session(instance_id, tenant_id, sender_id, acp_session_id)
            .await
    }
}
