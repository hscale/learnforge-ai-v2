-- Role-based permission system: configurable permission matrix per workspace
-- Each workspace can customize what each role (admin, editor, member, viewer) can do

CREATE TABLE IF NOT EXISTS metadata.role_permission (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    role TEXT NOT NULL,          -- admin, editor, member, viewer
    permission TEXT NOT NULL,    -- permission key like 'module.install', 'record.delete'
    allowed BOOLEAN NOT NULL DEFAULT false,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, role, permission)
);

CREATE INDEX IF NOT EXISTS idx_role_permission_workspace ON metadata.role_permission(workspace_id);
CREATE INDEX IF NOT EXISTS idx_role_permission_role ON metadata.role_permission(workspace_id, role);

-- Seed default permissions for all existing workspaces
DO $$
DECLARE
    ws_id UUID;
BEGIN
    FOR ws_id IN SELECT id FROM core.workspace WHERE deleted_at IS NULL
    LOOP
        -- Admin: everything allowed
        INSERT INTO metadata.role_permission (workspace_id, role, permission, allowed) VALUES
            (ws_id, 'admin', 'module.install', true),
            (ws_id, 'admin', 'module.uninstall', true),
            (ws_id, 'admin', 'module.deactivate', true),
            (ws_id, 'admin', 'module.create_ai', true),
            (ws_id, 'admin', 'schema.create_object', true),
            (ws_id, 'admin', 'schema.modify_object', true),
            (ws_id, 'admin', 'schema.delete_object', true),
            (ws_id, 'admin', 'schema.create_field', true),
            (ws_id, 'admin', 'record.create', true),
            (ws_id, 'admin', 'record.update', true),
            (ws_id, 'admin', 'record.delete', true),
            (ws_id, 'admin', 'record.view', true),
            (ws_id, 'admin', 'settings.manage', true),
            (ws_id, 'admin', 'members.invite', true),
            (ws_id, 'admin', 'members.remove', true),
            (ws_id, 'admin', 'members.change_role', true),
            (ws_id, 'admin', 'workspace.update', true),
            (ws_id, 'admin', 'navigation.manage', true),
            (ws_id, 'admin', 'i18n.manage', true),
            (ws_id, 'admin', 'workflow.manage', true),
            (ws_id, 'admin', 'ai.chat', true)
        ON CONFLICT (workspace_id, role, permission) DO NOTHING;

        -- Editor: CRUD + workflows, no admin ops
        INSERT INTO metadata.role_permission (workspace_id, role, permission, allowed) VALUES
            (ws_id, 'editor', 'module.install', false),
            (ws_id, 'editor', 'module.uninstall', false),
            (ws_id, 'editor', 'module.deactivate', false),
            (ws_id, 'editor', 'module.create_ai', false),
            (ws_id, 'editor', 'schema.create_object', false),
            (ws_id, 'editor', 'schema.modify_object', false),
            (ws_id, 'editor', 'schema.delete_object', false),
            (ws_id, 'editor', 'schema.create_field', false),
            (ws_id, 'editor', 'record.create', true),
            (ws_id, 'editor', 'record.update', true),
            (ws_id, 'editor', 'record.delete', false),
            (ws_id, 'editor', 'record.view', true),
            (ws_id, 'editor', 'settings.manage', false),
            (ws_id, 'editor', 'members.invite', false),
            (ws_id, 'editor', 'members.remove', false),
            (ws_id, 'editor', 'members.change_role', false),
            (ws_id, 'editor', 'workspace.update', false),
            (ws_id, 'editor', 'navigation.manage', false),
            (ws_id, 'editor', 'i18n.manage', false),
            (ws_id, 'editor', 'workflow.manage', true),
            (ws_id, 'editor', 'ai.chat', true)
        ON CONFLICT (workspace_id, role, permission) DO NOTHING;

        -- Member: create + update + view, no delete, no admin
        INSERT INTO metadata.role_permission (workspace_id, role, permission, allowed) VALUES
            (ws_id, 'member', 'module.install', false),
            (ws_id, 'member', 'module.uninstall', false),
            (ws_id, 'member', 'module.deactivate', false),
            (ws_id, 'member', 'module.create_ai', false),
            (ws_id, 'member', 'schema.create_object', false),
            (ws_id, 'member', 'schema.modify_object', false),
            (ws_id, 'member', 'schema.delete_object', false),
            (ws_id, 'member', 'schema.create_field', false),
            (ws_id, 'member', 'record.create', true),
            (ws_id, 'member', 'record.update', true),
            (ws_id, 'member', 'record.delete', false),
            (ws_id, 'member', 'record.view', true),
            (ws_id, 'member', 'settings.manage', false),
            (ws_id, 'member', 'members.invite', false),
            (ws_id, 'member', 'members.remove', false),
            (ws_id, 'member', 'members.change_role', false),
            (ws_id, 'member', 'workspace.update', false),
            (ws_id, 'member', 'navigation.manage', false),
            (ws_id, 'member', 'i18n.manage', false),
            (ws_id, 'member', 'workflow.manage', false),
            (ws_id, 'member', 'ai.chat', true)
        ON CONFLICT (workspace_id, role, permission) DO NOTHING;

        -- Viewer: read-only
        INSERT INTO metadata.role_permission (workspace_id, role, permission, allowed) VALUES
            (ws_id, 'viewer', 'module.install', false),
            (ws_id, 'viewer', 'module.uninstall', false),
            (ws_id, 'viewer', 'module.deactivate', false),
            (ws_id, 'viewer', 'module.create_ai', false),
            (ws_id, 'viewer', 'schema.create_object', false),
            (ws_id, 'viewer', 'schema.modify_object', false),
            (ws_id, 'viewer', 'schema.delete_object', false),
            (ws_id, 'viewer', 'schema.create_field', false),
            (ws_id, 'viewer', 'record.create', false),
            (ws_id, 'viewer', 'record.update', false),
            (ws_id, 'viewer', 'record.delete', false),
            (ws_id, 'viewer', 'record.view', true),
            (ws_id, 'viewer', 'settings.manage', false),
            (ws_id, 'viewer', 'members.invite', false),
            (ws_id, 'viewer', 'members.remove', false),
            (ws_id, 'viewer', 'members.change_role', false),
            (ws_id, 'viewer', 'workspace.update', false),
            (ws_id, 'viewer', 'navigation.manage', false),
            (ws_id, 'viewer', 'i18n.manage', false),
            (ws_id, 'viewer', 'workflow.manage', false),
            (ws_id, 'viewer', 'ai.chat', false)
        ON CONFLICT (workspace_id, role, permission) DO NOTHING;
    END LOOP;
END $$;
