-- Add unique constraint for field_permission upserts
CREATE UNIQUE INDEX IF NOT EXISTS idx_field_permission_unique
    ON metadata.field_permission(workspace_id, field_metadata_id, role);
