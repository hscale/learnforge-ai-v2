-- 003_process_tables.sql
-- Process engine tables: definitions, states, transitions, instances.

-- Process definition (e.g., "Opportunity Pipeline")
CREATE TABLE IF NOT EXISTS metadata.process_definition (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    object_metadata_id UUID NOT NULL REFERENCES metadata.object_metadata(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT,
    state_field TEXT NOT NULL, -- which field on the entity tracks the state
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, name)
);

-- Process states (e.g., INCOMING, MEETING, PROPOSAL, WON, LOST)
CREATE TABLE IF NOT EXISTS metadata.process_state (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    process_definition_id UUID NOT NULL REFERENCES metadata.process_definition(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    label TEXT NOT NULL,
    color TEXT,
    position INT NOT NULL DEFAULT 0,
    is_initial BOOLEAN NOT NULL DEFAULT false,
    is_final BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(process_definition_id, name)
);

-- Process transitions (e.g., INCOMING → MEETING)
CREATE TABLE IF NOT EXISTS metadata.process_transition (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    process_definition_id UUID NOT NULL REFERENCES metadata.process_definition(id) ON DELETE CASCADE,
    from_state_id UUID NOT NULL REFERENCES metadata.process_state(id) ON DELETE CASCADE,
    to_state_id UUID NOT NULL REFERENCES metadata.process_state(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    condition JSONB, -- optional condition expression
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Transition actions (side effects on transition)
CREATE TABLE IF NOT EXISTS metadata.transition_action (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transition_id UUID NOT NULL REFERENCES metadata.process_transition(id) ON DELETE CASCADE,
    action_type TEXT NOT NULL, -- 'UPDATE_FIELD', 'CREATE_RECORD', 'SEND_WEBHOOK', etc.
    config JSONB NOT NULL DEFAULT '{}',
    position INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Process instance (tracks a record's progress through a process)
CREATE TABLE IF NOT EXISTS metadata.process_instance (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    process_definition_id UUID NOT NULL REFERENCES metadata.process_definition(id) ON DELETE CASCADE,
    record_id UUID NOT NULL,
    current_state_id UUID NOT NULL REFERENCES metadata.process_state(id),
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Process history (records all transitions)
CREATE TABLE IF NOT EXISTS metadata.process_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    instance_id UUID NOT NULL REFERENCES metadata.process_instance(id) ON DELETE CASCADE,
    from_state_id UUID NOT NULL REFERENCES metadata.process_state(id),
    to_state_id UUID NOT NULL REFERENCES metadata.process_state(id),
    transitioned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    transitioned_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_process_definition_workspace ON metadata.process_definition(workspace_id);
CREATE INDEX IF NOT EXISTS idx_process_state_definition ON metadata.process_state(process_definition_id);
CREATE INDEX IF NOT EXISTS idx_process_transition_definition ON metadata.process_transition(process_definition_id);
CREATE INDEX IF NOT EXISTS idx_process_instance_workspace ON metadata.process_instance(workspace_id);
CREATE INDEX IF NOT EXISTS idx_process_instance_record ON metadata.process_instance(record_id);
CREATE INDEX IF NOT EXISTS idx_process_history_instance ON metadata.process_history(instance_id);
