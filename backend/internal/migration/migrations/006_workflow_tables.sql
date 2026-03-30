-- 006_workflow_tables.sql
-- Workflow builder tables: node type registry and workflow definitions.

-- Workflow node type registry (triggers, actions, human nodes)
-- Modules contribute their node types here via manifest.
-- workspace_id NULL = global (built-in), non-NULL = workspace-specific.
CREATE TABLE IF NOT EXISTS metadata.workflow_node_type (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID REFERENCES core.workspace(id) ON DELETE CASCADE,
    module_name TEXT,
    type TEXT NOT NULL,
    category TEXT NOT NULL, -- 'trigger', 'action', 'human', 'integration'
    label TEXT NOT NULL,
    description TEXT,
    icon TEXT, -- SVG path data
    color TEXT, -- Tailwind color name
    color_hex TEXT, -- Hex color for canvas rendering
    config_schema JSONB DEFAULT '{}', -- JSON Schema for property editor
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, type)
);

-- Workflow definition (visual workflow saved from builder)
CREATE TABLE IF NOT EXISTS metadata.workflow_definition (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT,
    status TEXT NOT NULL DEFAULT 'draft', -- draft, active, paused, archived
    trigger_type TEXT, -- which node type starts this workflow
    trigger_config JSONB DEFAULT '{}',
    definition JSONB NOT NULL DEFAULT '{}', -- serialized DuraDX builder state
    version INT NOT NULL DEFAULT 1,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_workflow_node_type_workspace ON metadata.workflow_node_type(workspace_id);
CREATE INDEX IF NOT EXISTS idx_workflow_node_type_category ON metadata.workflow_node_type(category);
CREATE INDEX IF NOT EXISTS idx_workflow_definition_workspace ON metadata.workflow_definition(workspace_id);
CREATE INDEX IF NOT EXISTS idx_workflow_definition_status ON metadata.workflow_definition(status);

-- Seed built-in BPMS node types (global, no workspace_id)

-- Trigger nodes
INSERT INTO metadata.workflow_node_type (workspace_id, module_name, type, category, label, description, icon, color, color_hex, config_schema) VALUES
(NULL, 'core', 'recordCreated', 'trigger', 'Record Created', 'Fires when a new record is created', 'M12 9v6m3-3H9m12 0a9 9 0 11-18 0 9 9 0 0118 0z', 'green', '#22c55e', '{"properties":{"objectName":{"type":"string","title":"Object"}}}'),
(NULL, 'core', 'recordUpdated', 'trigger', 'Record Updated', 'Fires when a record is updated', 'M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z', 'blue', '#3b82f6', '{"properties":{"objectName":{"type":"string","title":"Object"},"fieldName":{"type":"string","title":"Specific Field (optional)"}}}'),
(NULL, 'core', 'recordDeleted', 'trigger', 'Record Deleted', 'Fires when a record is deleted', 'M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16', 'red', '#ef4444', '{"properties":{"objectName":{"type":"string","title":"Object"}}}'),
(NULL, 'core', 'fieldChanged', 'trigger', 'Field Changed', 'Fires when a specific field changes value', 'M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z', 'indigo', '#6366f1', '{"properties":{"objectName":{"type":"string","title":"Object"},"fieldName":{"type":"string","title":"Field"},"fromValue":{"type":"string","title":"From Value (optional)"},"toValue":{"type":"string","title":"To Value (optional)"}}}'),
(NULL, 'core', 'stageChanged', 'trigger', 'Stage Changed', 'Fires when a pipeline stage changes', 'M13 7h8m0 0v8m0-8l-8 8-4-4-6 6', 'amber', '#f59e0b', '{"properties":{"objectName":{"type":"string","title":"Object"},"stageField":{"type":"string","title":"Stage Field"},"fromStage":{"type":"string","title":"From Stage (optional)"},"toStage":{"type":"string","title":"To Stage (optional)"}}}'),
(NULL, 'core', 'scheduled', 'trigger', 'Scheduled', 'Fires on a recurring schedule', 'M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z', 'teal', '#14b8a6', '{"properties":{"schedule":{"type":"string","title":"Schedule","enum":["every_hour","every_day","every_week","every_month","custom"]},"cronExpression":{"type":"string","title":"Cron Expression (for custom)"}}}'),
(NULL, 'core', 'manual', 'trigger', 'Manual Trigger', 'Started manually by a user or button click', 'M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z', 'slate', '#64748b', '{"properties":{}}')
ON CONFLICT (workspace_id, type) DO NOTHING;

-- Action nodes
INSERT INTO metadata.workflow_node_type (workspace_id, module_name, type, category, label, description, icon, color, color_hex, config_schema) VALUES
(NULL, 'core', 'createRecord', 'action', 'Create Record', 'Create a new record in any object', 'M12 4v16m8-8H4', 'emerald', '#10b981', '{"properties":{"objectName":{"type":"string","title":"Object"},"fields":{"type":"object","title":"Field Values"}}}'),
(NULL, 'core', 'updateRecord', 'action', 'Update Record', 'Update fields on the triggering or related record', 'M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15', 'blue', '#3b82f6', '{"properties":{"target":{"type":"string","title":"Target","enum":["trigger_record","related_record","specific_record"]},"objectName":{"type":"string","title":"Object (if specific)"},"fields":{"type":"object","title":"Field Updates"}}}'),
(NULL, 'core', 'deleteRecord', 'action', 'Delete Record', 'Soft-delete a record', 'M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16', 'red', '#ef4444', '{"properties":{"target":{"type":"string","title":"Target","enum":["trigger_record","specific_record"]}}}'),
(NULL, 'core', 'sendEmail', 'action', 'Send Email', 'Send an email notification', 'M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z', 'cyan', '#06b6d4', '{"properties":{"to":{"type":"string","title":"To (email or template)"},"subject":{"type":"string","title":"Subject"},"body":{"type":"string","title":"Body (supports {{record.field}})"}}}'),
(NULL, 'core', 'sendNotification', 'action', 'Send Notification', 'Send an in-app notification', 'M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9', 'violet', '#8b5cf6', '{"properties":{"target":{"type":"string","title":"Notify","enum":["record_owner","creator","specific_user","role"]},"message":{"type":"string","title":"Message"}}}'),
(NULL, 'core', 'createTask', 'action', 'Create Task', 'Create a task linked to the record', 'M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4', 'purple', '#a855f7', '{"properties":{"title":{"type":"string","title":"Task Title"},"assignTo":{"type":"string","title":"Assign To","enum":["record_owner","creator","specific_user"]},"dueInDays":{"type":"number","title":"Due In (days)"},"status":{"type":"string","title":"Initial Status","enum":["TODO","IN_PROGRESS"]}}}'),
(NULL, 'core', 'addNote', 'action', 'Add Note', 'Add a note to the record activity timeline', 'M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z', 'orange', '#f97316', '{"properties":{"title":{"type":"string","title":"Note Title"},"body":{"type":"string","title":"Note Body (supports {{record.field}})"}}}'),
(NULL, 'core', 'assignOwner', 'action', 'Assign Owner', 'Change record ownership', 'M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z', 'pink', '#ec4899', '{"properties":{"strategy":{"type":"string","title":"Assignment","enum":["specific_user","round_robin","least_busy","manager"]},"userId":{"type":"string","title":"User ID (if specific)"}}}')
ON CONFLICT (workspace_id, type) DO NOTHING;

-- Human-in-the-loop nodes
INSERT INTO metadata.workflow_node_type (workspace_id, module_name, type, category, label, description, icon, color, color_hex, config_schema) VALUES
(NULL, 'core', 'approval', 'human', 'Approval', 'Pause workflow and wait for approval', 'M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z', 'amber', '#f59e0b', '{"properties":{"approver":{"type":"string","title":"Approver","enum":["manager","specific_user","role"]},"approverId":{"type":"string","title":"User/Role ID (if specific)"},"timeoutHours":{"type":"number","title":"Timeout (hours)"},"escalateTo":{"type":"string","title":"Escalate To (on timeout)"}}}'),
(NULL, 'core', 'manualTask', 'human', 'Manual Task', 'Create a task that must be completed before continuing', 'M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2', 'rose', '#f43f5e', '{"properties":{"title":{"type":"string","title":"Task Title"},"description":{"type":"string","title":"Instructions"},"assignTo":{"type":"string","title":"Assign To","enum":["record_owner","specific_user","role"]},"timeoutHours":{"type":"number","title":"Timeout (hours)"}}}')
ON CONFLICT (workspace_id, type) DO NOTHING;
