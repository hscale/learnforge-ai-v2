-- 005_module_tables.sql
-- Module system tables: tracks installed modules per workspace.

-- Module installation tracking
CREATE TABLE IF NOT EXISTS metadata.module_installation (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    module_name TEXT NOT NULL,
    module_version TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, module_name)
);

CREATE INDEX IF NOT EXISTS idx_module_installation_workspace ON metadata.module_installation(workspace_id);

-- Add module_name column to object_metadata and field_metadata
-- (tracks which module installed the metadata)
DO $$ BEGIN
    ALTER TABLE metadata.object_metadata ADD COLUMN module_name TEXT;
EXCEPTION
    WHEN duplicate_column THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE metadata.field_metadata ADD COLUMN module_name TEXT;
EXCEPTION
    WHEN duplicate_column THEN NULL;
END $$;
