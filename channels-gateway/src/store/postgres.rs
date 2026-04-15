//! PostgreSQL implementation of the ChannelStore trait.

use async_trait::async_trait;
use sqlx::postgres::PgPool;
use sqlx::Row;
use uuid::Uuid;

use super::{ChannelInstance, ChannelSession, ChannelStore, CreateChannelInstance, UpdateChannelInstance};

/// PostgreSQL-backed channel store.
pub struct PgChannelStore {
    pool: PgPool,
}

impl PgChannelStore {
    /// Create a new store backed by the given connection pool.
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }

    /// Run pending migrations from the migrations directory.
    pub async fn migrate(&self) -> anyhow::Result<()> {
        // Use runtime migration loading instead of compile-time macro
        // to avoid type inference issues on newer Rust versions.
        let migrator = sqlx::migrate::Migrator::new(
            std::path::Path::new("./migrations")
        ).await.map_err(|e| anyhow::anyhow!("load migrations: {e}"))?;
        migrator
            .run(&self.pool)
            .await
            .map_err(|e| anyhow::anyhow!("migration failed: {e}"))?;
        Ok(())
    }
}

fn row_to_instance(row: &sqlx::postgres::PgRow) -> anyhow::Result<ChannelInstance> {
    Ok(ChannelInstance {
        id: row.try_get("id")?,
        tenant_id: row.try_get("tenant_id")?,
        channel_type: row.try_get("channel_type")?,
        name: row.try_get("name")?,
        enabled: row.try_get("enabled")?,
        config: row.try_get("config")?,
        health_status: row.try_get("health_status")?,
        health_message: row.try_get("health_message")?,
        last_health_check: row.try_get("last_health_check")?,
        created_at: row.try_get("created_at")?,
        updated_at: row.try_get("updated_at")?,
    })
}

fn row_to_session(row: &sqlx::postgres::PgRow) -> anyhow::Result<ChannelSession> {
    Ok(ChannelSession {
        id: row.try_get("id")?,
        channel_instance_id: row.try_get("channel_instance_id")?,
        tenant_id: row.try_get("tenant_id")?,
        sender_id: row.try_get("sender_id")?,
        acp_session_id: row.try_get("acp_session_id")?,
        last_message_at: row.try_get("last_message_at")?,
        created_at: row.try_get("created_at")?,
    })
}

#[async_trait]
impl ChannelStore for PgChannelStore {
    async fn list_by_tenant(&self, tenant_id: &str) -> anyhow::Result<Vec<ChannelInstance>> {
        let rows = sqlx::query(
            "SELECT id, tenant_id, channel_type, name, enabled, config, \
                    health_status, health_message, last_health_check, \
                    created_at, updated_at \
             FROM channel_instances \
             WHERE tenant_id = $1 \
             ORDER BY created_at DESC",
        )
        .bind(tenant_id)
        .fetch_all(&self.pool)
        .await?;

        rows.iter().map(row_to_instance).collect()
    }

    async fn list_enabled(&self) -> anyhow::Result<Vec<ChannelInstance>> {
        let rows = sqlx::query(
            "SELECT id, tenant_id, channel_type, name, enabled, config, \
                    health_status, health_message, last_health_check, \
                    created_at, updated_at \
             FROM channel_instances \
             WHERE enabled = true \
             ORDER BY created_at DESC",
        )
        .fetch_all(&self.pool)
        .await?;

        rows.iter().map(row_to_instance).collect()
    }

    async fn get(&self, id: Uuid) -> anyhow::Result<Option<ChannelInstance>> {
        let row = sqlx::query(
            "SELECT id, tenant_id, channel_type, name, enabled, config, \
                    health_status, health_message, last_health_check, \
                    created_at, updated_at \
             FROM channel_instances \
             WHERE id = $1",
        )
        .bind(id)
        .fetch_optional(&self.pool)
        .await?;

        match row {
            Some(ref r) => Ok(Some(row_to_instance(r)?)),
            None => Ok(None),
        }
    }

    async fn get_by_token(&self, token: &str) -> anyhow::Result<Option<ChannelInstance>> {
        let row = sqlx::query(
            "SELECT id, tenant_id, channel_type, name, enabled, config, \
                    health_status, health_message, last_health_check, \
                    created_at, updated_at \
             FROM channel_instances \
             WHERE config->>'token' = $1",
        )
        .bind(token)
        .fetch_optional(&self.pool)
        .await?;

        match row {
            Some(ref r) => Ok(Some(row_to_instance(r)?)),
            None => Ok(None),
        }
    }

    async fn create(&self, params: CreateChannelInstance) -> anyhow::Result<ChannelInstance> {
        let id = Uuid::new_v4();
        let enabled = params.enabled.unwrap_or(true);
        let now = chrono::Utc::now();

        let row = sqlx::query(
            "INSERT INTO channel_instances \
                (id, tenant_id, channel_type, name, enabled, config, \
                 health_status, created_at, updated_at) \
             VALUES ($1, $2, $3, $4, $5, $6, 'unknown', $7, $7) \
             RETURNING id, tenant_id, channel_type, name, enabled, config, \
                       health_status, health_message, last_health_check, \
                       created_at, updated_at",
        )
        .bind(id)
        .bind(&params.tenant_id)
        .bind(&params.channel_type)
        .bind(&params.name)
        .bind(enabled)
        .bind(&params.config)
        .bind(now)
        .fetch_one(&self.pool)
        .await?;

        row_to_instance(&row)
    }

    async fn update(
        &self,
        id: Uuid,
        params: UpdateChannelInstance,
    ) -> anyhow::Result<Option<ChannelInstance>> {
        let row = sqlx::query(
            "UPDATE channel_instances SET \
                name = COALESCE($1, name), \
                enabled = COALESCE($2, enabled), \
                config = COALESCE($3, config), \
                updated_at = now() \
             WHERE id = $4 \
             RETURNING id, tenant_id, channel_type, name, enabled, config, \
                       health_status, health_message, last_health_check, \
                       created_at, updated_at",
        )
        .bind(params.name.as_deref())
        .bind(params.enabled)
        .bind(params.config.as_ref())
        .bind(id)
        .fetch_optional(&self.pool)
        .await?;

        match row {
            Some(ref r) => Ok(Some(row_to_instance(r)?)),
            None => Ok(None),
        }
    }

    async fn delete(&self, id: Uuid) -> anyhow::Result<bool> {
        let result = sqlx::query("DELETE FROM channel_instances WHERE id = $1")
            .bind(id)
            .execute(&self.pool)
            .await?;

        Ok(result.rows_affected() > 0)
    }

    async fn update_health(
        &self,
        id: Uuid,
        status: &str,
        message: Option<&str>,
    ) -> anyhow::Result<()> {
        sqlx::query(
            "UPDATE channel_instances SET \
                health_status = $1, \
                health_message = $2, \
                last_health_check = now(), \
                updated_at = now() \
             WHERE id = $3",
        )
        .bind(status)
        .bind(message)
        .bind(id)
        .execute(&self.pool)
        .await?;

        Ok(())
    }

    async fn get_session(
        &self,
        instance_id: Uuid,
        sender_id: &str,
    ) -> anyhow::Result<Option<ChannelSession>> {
        let row = sqlx::query(
            "SELECT id, channel_instance_id, tenant_id, sender_id, \
                    acp_session_id, last_message_at, created_at \
             FROM channel_sessions \
             WHERE channel_instance_id = $1 AND sender_id = $2",
        )
        .bind(instance_id)
        .bind(sender_id)
        .fetch_optional(&self.pool)
        .await?;

        match row {
            Some(ref r) => Ok(Some(row_to_session(r)?)),
            None => Ok(None),
        }
    }

    async fn upsert_session(
        &self,
        instance_id: Uuid,
        tenant_id: &str,
        sender_id: &str,
        acp_session_id: &str,
    ) -> anyhow::Result<ChannelSession> {
        let id = Uuid::new_v4();
        let now = chrono::Utc::now();

        let row = sqlx::query(
            "INSERT INTO channel_sessions \
                (id, channel_instance_id, tenant_id, sender_id, \
                 acp_session_id, last_message_at, created_at) \
             VALUES ($1, $2, $3, $4, $5, $6, $6) \
             ON CONFLICT (channel_instance_id, sender_id) \
             DO UPDATE SET \
                acp_session_id = EXCLUDED.acp_session_id, \
                last_message_at = EXCLUDED.last_message_at \
             RETURNING id, channel_instance_id, tenant_id, sender_id, \
                       acp_session_id, last_message_at, created_at",
        )
        .bind(id)
        .bind(instance_id)
        .bind(tenant_id)
        .bind(sender_id)
        .bind(acp_session_id)
        .bind(now)
        .fetch_one(&self.pool)
        .await?;

        row_to_session(&row)
    }
}
