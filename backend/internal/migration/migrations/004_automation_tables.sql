-- 004_automation_tables.sql
-- Automation engine tables: rules and actions.

-- Automation rules (when X → do Y)
CREATE TABLE IF NOT EXISTS metadata.automation_rule (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT,
    trigger_event TEXT NOT NULL, -- e.g., 'entity.created', 'entity.updated'
    trigger_object TEXT, -- optional: filter to specific object type
    condition JSONB, -- condition expression (field comparisons)
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Automation actions (what to do when rule fires)
CREATE TABLE IF NOT EXISTS metadata.automation_action (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rule_id UUID NOT NULL REFERENCES metadata.automation_rule(id) ON DELETE CASCADE,
    action_type TEXT NOT NULL, -- 'UPDATE_FIELD', 'CREATE_RECORD', 'SEND_WEBHOOK', 'START_PROCESS'
    config JSONB NOT NULL DEFAULT '{}',
    position INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_automation_rule_workspace ON metadata.automation_rule(workspace_id);
CREATE INDEX IF NOT EXISTS idx_automation_rule_trigger ON metadata.automation_rule(trigger_event, trigger_object);
CREATE INDEX IF NOT EXISTS idx_automation_action_rule ON metadata.automation_action(rule_id);
