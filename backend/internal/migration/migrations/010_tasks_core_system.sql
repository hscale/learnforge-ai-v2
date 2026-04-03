-- 010_tasks_core_system.sql
-- Promote tasks from CRM module entity to core system concept.
-- The task_assignment table (from migration 008) becomes the canonical task system.
-- CRM task records remain in workspace schemas but are no longer managed as a module entity.

-- Remove task object from CRM module metadata (for all workspaces)
UPDATE metadata.object_metadata
SET module_name = NULL,
    description = 'System task — managed via inbox',
    is_active = false,
    updated_at = now()
WHERE name_singular = 'task'
  AND module_name = 'crm';

-- Add body column to task_assignment if not exists
ALTER TABLE metadata.task_assignment ADD COLUMN IF NOT EXISTS body TEXT;
