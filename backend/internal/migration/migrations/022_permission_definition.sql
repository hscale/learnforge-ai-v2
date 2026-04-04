-- Module-contributed permission definitions
-- Stores permissions registered by installed modules, complementing the hardcoded AllPermissions list.

CREATE TABLE IF NOT EXISTS metadata.permission_definition (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    key TEXT NOT NULL,              -- e.g., "crm.view_pipeline"
    label TEXT NOT NULL,            -- human-readable label
    description TEXT,               -- longer explanation
    category TEXT NOT NULL,         -- grouping label (usually module name)
    source_module TEXT,             -- which module registered this
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, key)
);

CREATE INDEX IF NOT EXISTS idx_permission_definition_workspace ON metadata.permission_definition(workspace_id);
CREATE INDEX IF NOT EXISTS idx_permission_definition_module ON metadata.permission_definition(workspace_id, source_module);
