-- channels-gateway: multi-tenant channel instances
-- Migration 001: Create channel_instances and channel_sessions tables

CREATE TABLE IF NOT EXISTS channel_instances (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       TEXT NOT NULL,
    channel_type    TEXT NOT NULL,
    name            TEXT NOT NULL,
    enabled         BOOLEAN NOT NULL DEFAULT true,
    config          JSONB NOT NULL DEFAULT '{}',
    config_encrypted BYTEA,
    health_status   TEXT NOT NULL DEFAULT 'unknown',
    health_message  TEXT,
    last_health_check TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_channel_instances_tenant ON channel_instances(tenant_id);
CREATE INDEX IF NOT EXISTS idx_channel_instances_tenant_type ON channel_instances(tenant_id, channel_type);
CREATE UNIQUE INDEX IF NOT EXISTS uq_channel_instances_name_tenant ON channel_instances(tenant_id, name);

CREATE TABLE IF NOT EXISTS channel_sessions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_instance_id UUID NOT NULL REFERENCES channel_instances(id) ON DELETE CASCADE,
    tenant_id           TEXT NOT NULL,
    sender_id           TEXT NOT NULL,
    acp_session_id      TEXT,
    last_message_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_channel_sessions_lookup ON channel_sessions(channel_instance_id, sender_id);
CREATE INDEX IF NOT EXISTS idx_channel_sessions_tenant ON channel_sessions(tenant_id);
