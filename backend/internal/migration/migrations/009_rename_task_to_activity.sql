-- 009_rename_task_to_activity.sql
-- Rename CRM "Task/Tasks" labels to "Activity/Activities" to avoid
-- confusion with workflow task_assignment inbox items.

UPDATE metadata.object_metadata
SET label_singular = 'Activity',
    label_plural = 'Activities',
    description = 'A sales activity — call, email, follow-up, meeting',
    updated_at = now()
WHERE name_singular = 'task'
  AND module_name = 'crm';
