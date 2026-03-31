-- Workspace invitations
CREATE TABLE IF NOT EXISTS core.workspace_invitation (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    email TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'member',
    invited_by UUID NOT NULL REFERENCES core."user"(id),
    status TEXT NOT NULL DEFAULT 'PENDING',
    token TEXT NOT NULL UNIQUE DEFAULT encode(gen_random_bytes(32), 'hex'),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + interval '7 days'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_workspace_invitation_email ON core.workspace_invitation(email);
CREATE INDEX IF NOT EXISTS idx_workspace_invitation_workspace ON core.workspace_invitation(workspace_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_workspace_invitation_unique ON core.workspace_invitation(workspace_id, email) WHERE status = 'PENDING';
