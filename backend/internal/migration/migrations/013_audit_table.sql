-- Audit trail table
CREATE TABLE IF NOT EXISTS metadata.audit_entry (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL,
    actor_id UUID,
    actor_name TEXT NOT NULL DEFAULT '',
    action_type TEXT NOT NULL,  -- create, update, delete, approve, reject, workflow_start, workflow_complete
    target_type TEXT NOT NULL,  -- object name (e.g., "opportunity")
    target_id UUID,
    target_name TEXT NOT NULL DEFAULT '',
    changes JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_audit_entry_workspace ON metadata.audit_entry(workspace_id);
CREATE INDEX IF NOT EXISTS idx_audit_entry_workspace_created ON metadata.audit_entry(workspace_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_entry_actor ON metadata.audit_entry(workspace_id, actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_entry_action ON metadata.audit_entry(workspace_id, action_type);
CREATE INDEX IF NOT EXISTS idx_audit_entry_target ON metadata.audit_entry(workspace_id, target_type);
