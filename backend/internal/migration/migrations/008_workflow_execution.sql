-- 008_workflow_execution.sql
-- Workflow execution tracking, human tasks, and unified task inbox.

-- Workflow execution instances
CREATE TABLE IF NOT EXISTS metadata.workflow_execution (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    definition_id UUID NOT NULL REFERENCES metadata.workflow_definition(id),
    trigger_record_id UUID,
    trigger_object_name TEXT,
    status TEXT NOT NULL DEFAULT 'running',
    current_node_id TEXT,
    context JSONB NOT NULL DEFAULT '{}',
    error_message TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_wf_exec_ws_status ON metadata.workflow_execution(workspace_id, status);
CREATE INDEX IF NOT EXISTS idx_wf_exec_def ON metadata.workflow_execution(definition_id);
CREATE INDEX IF NOT EXISTS idx_wf_exec_record ON metadata.workflow_execution(trigger_record_id);

-- Node-level execution state
CREATE TABLE IF NOT EXISTS metadata.workflow_node_state (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    execution_id UUID NOT NULL REFERENCES metadata.workflow_execution(id) ON DELETE CASCADE,
    node_id TEXT NOT NULL,
    node_type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    input JSONB,
    output JSONB,
    error_message TEXT,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_wf_node_exec_node ON metadata.workflow_node_state(execution_id, node_id);
CREATE INDEX IF NOT EXISTS idx_wf_node_exec_status ON metadata.workflow_node_state(execution_id, status);

-- Human-in-the-loop tasks (approval, manual task)
CREATE TABLE IF NOT EXISTS metadata.workflow_human_task (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    execution_id UUID NOT NULL REFERENCES metadata.workflow_execution(id),
    node_id TEXT NOT NULL,
    task_type TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    assignee_id UUID NOT NULL,
    record_id UUID,
    object_name TEXT,
    status TEXT NOT NULL DEFAULT 'pending',
    decision JSONB,
    timeout_at TIMESTAMPTZ,
    escalation_target_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_wf_human_ws_assignee ON metadata.workflow_human_task(workspace_id, assignee_id, status);
CREATE INDEX IF NOT EXISTS idx_wf_human_exec ON metadata.workflow_human_task(execution_id);
CREATE INDEX IF NOT EXISTS idx_wf_human_record ON metadata.workflow_human_task(record_id);
CREATE INDEX IF NOT EXISTS idx_wf_human_timeout ON metadata.workflow_human_task(status, timeout_at);

-- Unified task inbox
CREATE TABLE IF NOT EXISTS metadata.task_assignment (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    assignee_id UUID NOT NULL,
    source_type TEXT NOT NULL,
    source_id UUID NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    record_id UUID,
    object_name TEXT,
    module_name TEXT,
    priority TEXT DEFAULT 'normal',
    status TEXT NOT NULL DEFAULT 'pending',
    due_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_task_inbox ON metadata.task_assignment(workspace_id, assignee_id, status);
CREATE INDEX IF NOT EXISTS idx_task_overdue ON metadata.task_assignment(workspace_id, status, due_at);
