-- 015_workflow_module_name.sql
-- Add module_name to workflow_definition for module association.
ALTER TABLE metadata.workflow_definition ADD COLUMN IF NOT EXISTS module_name TEXT;
CREATE INDEX IF NOT EXISTS idx_wf_def_module ON metadata.workflow_definition(module_name);
