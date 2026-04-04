-- AI conversation persistence tables
-- Stores chat sessions and messages for history, audit, and context resumption

CREATE TABLE IF NOT EXISTS core.conversation (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    message_count INTEGER NOT NULL DEFAULT 0,
    tool_call_count INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',  -- active, archived
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_conversation_workspace_user ON core.conversation(workspace_id, user_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS core.conversation_message (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES core.conversation(id) ON DELETE CASCADE,
    seq INTEGER NOT NULL,  -- message order within conversation
    role TEXT NOT NULL,     -- user, assistant, tool
    content JSONB NOT NULL, -- message content (text or structured)
    tool_name TEXT,         -- for tool calls/results
    tool_input JSONB,       -- tool call input parameters
    tool_output JSONB,      -- tool call result
    tool_success BOOLEAN,   -- tool execution success/failure
    tool_duration_ms INTEGER, -- tool execution time
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_conversation_message_conv ON core.conversation_message(conversation_id, seq);
