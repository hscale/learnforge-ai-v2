-- 011_production_ready.sql
-- Notification and audit trail tables for production BPMS.

CREATE TABLE IF NOT EXISTS metadata.notification (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    recipient_id UUID NOT NULL,
    type TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT,
    link TEXT,
    is_read BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_notification_recipient ON metadata.notification(workspace_id, recipient_id, is_read);
CREATE INDEX IF NOT EXISTS idx_notification_created ON metadata.notification(workspace_id, created_at DESC);

CREATE TABLE IF NOT EXISTS metadata.audit_entry (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    actor_id UUID NOT NULL,
    actor_name TEXT,
    action_type TEXT NOT NULL,
    target_type TEXT,
    target_id UUID,
    target_name TEXT,
    changes JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_audit_workspace ON metadata.audit_entry(workspace_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_actor ON metadata.audit_entry(workspace_id, actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_target ON metadata.audit_entry(workspace_id, target_type, target_id);
