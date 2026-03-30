-- 001_core_schema.sql
-- Core schema: shared across all workspaces.
-- Users, workspaces, user-workspace membership, app tokens.

CREATE SCHEMA IF NOT EXISTS core;

-- Users
CREATE TABLE core."user" (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT,
    first_name TEXT,
    last_name TEXT,
    is_email_verified BOOLEAN NOT NULL DEFAULT false,
    default_workspace_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_user_email ON core."user"(email);

-- Workspaces
CREATE TABLE core.workspace (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    display_name TEXT NOT NULL,
    subdomain TEXT UNIQUE,
    logo TEXT,
    database_schema TEXT NOT NULL UNIQUE,
    allow_impersonation BOOLEAN NOT NULL DEFAULT false,
    subscription_status TEXT NOT NULL DEFAULT 'active',
    metadata_version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_workspace_subdomain ON core.workspace(subdomain);

-- User ↔ Workspace membership
CREATE TABLE core.user_workspace (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES core."user"(id) ON DELETE CASCADE,
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    role TEXT NOT NULL DEFAULT 'member',
    locale TEXT NOT NULL DEFAULT 'en',
    avatar_url TEXT,
    name_first_name TEXT,
    name_last_name TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    UNIQUE(user_id, workspace_id)
);

CREATE INDEX idx_user_workspace_user ON core.user_workspace(user_id);
CREATE INDEX idx_user_workspace_workspace ON core.user_workspace(workspace_id);

-- App tokens (refresh tokens, API keys, login tokens)
CREATE TABLE core.app_token (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES core."user"(id) ON DELETE CASCADE,
    workspace_id UUID REFERENCES core.workspace(id) ON DELETE CASCADE,
    type TEXT NOT NULL, -- 'REFRESH', 'API_KEY', 'LOGIN'
    value TEXT NOT NULL UNIQUE,
    name TEXT,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_app_token_value ON core.app_token(value);
CREATE INDEX idx_app_token_user ON core.app_token(user_id);

-- Add foreign key for default workspace
ALTER TABLE core."user"
    ADD CONSTRAINT fk_user_default_workspace
    FOREIGN KEY (default_workspace_id)
    REFERENCES core.workspace(id)
    ON DELETE SET NULL;
