//! Tenant resolution — maps channel instances and senders to tenants and sessions.

use std::sync::Arc;

use anyhow::{Context, Result};
use uuid::Uuid;

use crate::store::memory::CachedStore;
use crate::store::ChannelStore;

/// Routes messages to the correct tenant based on the channel instance.
pub struct TenantRouter {
    store: Arc<CachedStore>,
}

impl TenantRouter {
    /// Create a new tenant router backed by the given cached store.
    pub fn new(store: Arc<CachedStore>) -> Self {
        Self { store }
    }

    /// Resolve the tenant ID that owns the given channel instance.
    ///
    /// Returns `None` if the instance is not found in the cache.
    pub async fn resolve_tenant(&self, channel_instance_id: Uuid) -> Option<String> {
        let instance = self.store.get(channel_instance_id).await.ok()??;
        Some(instance.tenant_id)
    }

    /// Look up or create a session for the given sender on the given channel instance.
    ///
    /// Returns `(tenant_id, acp_session_id)`. If no session exists yet, one is
    /// created with a new ACP session ID (a fresh UUID).
    pub async fn get_or_create_session(
        &self,
        instance_id: Uuid,
        sender_id: &str,
    ) -> Result<(String, String)> {
        // First, resolve the tenant from the channel instance.
        let instance = self
            .store
            .get(instance_id)
            .await?
            .with_context(|| format!("channel instance {instance_id} not found"))?;

        let tenant_id = &instance.tenant_id;

        // Check for an existing session.
        if let Some(session) = self.store.get_session(instance_id, sender_id).await? {
            if let Some(ref acp_id) = session.acp_session_id {
                return Ok((tenant_id.clone(), acp_id.clone()));
            }
        }

        // No session or no ACP session ID — create one.
        let acp_session_id = Uuid::new_v4().to_string();
        self.store
            .upsert_session(instance_id, tenant_id, sender_id, &acp_session_id)
            .await
            .context("failed to upsert session")?;

        Ok((tenant_id.clone(), acp_session_id))
    }
}
