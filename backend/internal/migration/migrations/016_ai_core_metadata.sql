-- 016_ai_core_metadata.sql
-- Dynamic navigation, i18n, settings, and schema change log tables.
-- Foundation for AI-core platform: everything is metadata.

-- ============================================================
-- 1. Navigation Items
-- ============================================================
CREATE TABLE IF NOT EXISTS metadata.navigation_item (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    key VARCHAR(100) NOT NULL,
    label_key VARCHAR(255) NOT NULL,
    icon TEXT,
    route VARCHAR(255),
    parent_id UUID REFERENCES metadata.navigation_item(id) ON DELETE CASCADE,
    display_order INTEGER NOT NULL DEFAULT 0,
    role_filter VARCHAR(50) NOT NULL DEFAULT 'member',
    source_module VARCHAR(100),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, key)
);

CREATE INDEX IF NOT EXISTS idx_nav_item_workspace ON metadata.navigation_item(workspace_id, display_order);
CREATE INDEX IF NOT EXISTS idx_nav_item_parent ON metadata.navigation_item(parent_id);
CREATE INDEX IF NOT EXISTS idx_nav_item_module ON metadata.navigation_item(source_module);

-- ============================================================
-- 2. Languages
-- ============================================================
CREATE TABLE IF NOT EXISTS metadata.language (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    code VARCHAR(10) NOT NULL,
    label VARCHAR(100) NOT NULL,
    native_label VARCHAR(100),
    direction VARCHAR(3) NOT NULL DEFAULT 'ltr',
    is_default BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, code)
);

CREATE INDEX IF NOT EXISTS idx_language_workspace ON metadata.language(workspace_id);

-- ============================================================
-- 3. Translations
-- ============================================================
CREATE TABLE IF NOT EXISTS metadata.translation (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    namespace VARCHAR(100) NOT NULL,
    key VARCHAR(255) NOT NULL,
    lang_code VARCHAR(10) NOT NULL,
    value TEXT NOT NULL,
    source VARCHAR(20) NOT NULL DEFAULT 'human',
    is_verified BOOLEAN NOT NULL DEFAULT false,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, namespace, key, lang_code)
);

CREATE INDEX IF NOT EXISTS idx_translation_lookup ON metadata.translation(workspace_id, lang_code);
CREATE INDEX IF NOT EXISTS idx_translation_namespace ON metadata.translation(workspace_id, namespace, lang_code);

-- ============================================================
-- 4. Setting Definitions
-- ============================================================
CREATE TABLE IF NOT EXISTS metadata.setting_definition (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    category VARCHAR(100) NOT NULL,
    key VARCHAR(255) NOT NULL,
    label_key VARCHAR(255) NOT NULL,
    description_key VARCHAR(255),
    input_type VARCHAR(50) NOT NULL,
    options JSONB,
    default_value TEXT,
    validation JSONB,
    display_order INTEGER NOT NULL DEFAULT 0,
    source_module VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, key)
);

CREATE INDEX IF NOT EXISTS idx_setting_def_workspace ON metadata.setting_definition(workspace_id, category);

-- ============================================================
-- 5. Setting Values
-- ============================================================
CREATE TABLE IF NOT EXISTS metadata.setting_value (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    setting_key VARCHAR(255) NOT NULL,
    value TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID REFERENCES core."user"(id),
    UNIQUE(workspace_id, setting_key)
);

CREATE INDEX IF NOT EXISTS idx_setting_val_workspace ON metadata.setting_value(workspace_id);

-- ============================================================
-- 6. Schema Change Log (for AI rollback)
-- ============================================================
CREATE TABLE IF NOT EXISTS metadata.schema_change_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    change_type VARCHAR(50) NOT NULL,
    target_object VARCHAR(100),
    target_field VARCHAR(100),
    change_detail JSONB NOT NULL,
    rollback_sql TEXT NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    rolled_back_at TIMESTAMPTZ,
    initiated_by VARCHAR(20) NOT NULL DEFAULT 'ai',
    session_id VARCHAR(100)
);

CREATE INDEX IF NOT EXISTS idx_schema_change_workspace ON metadata.schema_change_log(workspace_id, applied_at DESC);

-- ============================================================
-- 7. Seed: Default languages for all existing workspaces
-- ============================================================
DO $$
DECLARE
    ws RECORD;
BEGIN
    FOR ws IN SELECT id FROM core.workspace LOOP
        -- English (default)
        INSERT INTO metadata.language (workspace_id, code, label, native_label, direction, is_default, is_active)
        VALUES (ws.id, 'en', 'English', 'English', 'ltr', true, true)
        ON CONFLICT (workspace_id, code) DO NOTHING;
        -- Vietnamese
        INSERT INTO metadata.language (workspace_id, code, label, native_label, direction, is_default, is_active)
        VALUES (ws.id, 'vi', 'Vietnamese', 'Tiếng Việt', 'ltr', false, true)
        ON CONFLICT (workspace_id, code) DO NOTHING;
    END LOOP;
END $$;

-- ============================================================
-- 8. Seed: Core navigation items for all existing workspaces
-- ============================================================
DO $$
DECLARE
    ws RECORD;
    nav_dashboard_id UUID;
    nav_inbox_id UUID;
    nav_workflows_id UUID;
    nav_settings_id UUID;
BEGIN
    FOR ws IN SELECT id FROM core.workspace LOOP
        -- Top-level items
        nav_dashboard_id := gen_random_uuid();
        INSERT INTO metadata.navigation_item (id, workspace_id, key, label_key, icon, route, display_order, role_filter)
        VALUES (nav_dashboard_id, ws.id, 'dashboard', 'dashboard',
                'M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6',
                '/dashboard', 0, 'member')
        ON CONFLICT (workspace_id, key) DO NOTHING;

        nav_inbox_id := gen_random_uuid();
        INSERT INTO metadata.navigation_item (id, workspace_id, key, label_key, icon, route, display_order, role_filter)
        VALUES (nav_inbox_id, ws.id, 'inbox', 'inbox',
                'M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4',
                '/tasks', 10, 'member')
        ON CONFLICT (workspace_id, key) DO NOTHING;

        nav_workflows_id := gen_random_uuid();
        INSERT INTO metadata.navigation_item (id, workspace_id, key, label_key, icon, route, display_order, role_filter)
        VALUES (nav_workflows_id, ws.id, 'workflows', 'workflows',
                'M4 5a1 1 0 011-1h14a1 1 0 011 1v2a1 1 0 01-1 1H5a1 1 0 01-1-1V5zm0 8a1 1 0 011-1h6a1 1 0 011 1v2a1 1 0 01-1 1H5a1 1 0 01-1-1v-2zm12 0a1 1 0 011-1h2a1 1 0 011 1v6a1 1 0 01-1 1h-2a1 1 0 01-1-1v-6z',
                '/workflows', 900, 'member')
        ON CONFLICT (workspace_id, key) DO NOTHING;

        -- Settings group (admin only)
        nav_settings_id := gen_random_uuid();
        INSERT INTO metadata.navigation_item (id, workspace_id, key, label_key, icon, route, display_order, role_filter)
        VALUES (nav_settings_id, ws.id, 'settings', 'settings',
                'M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z',
                '/settings/data-model', 950, 'member')
        ON CONFLICT (workspace_id, key) DO NOTHING;
    END LOOP;
END $$;

-- ============================================================
-- 9. Seed: Core setting definitions for all existing workspaces
-- ============================================================
DO $$
DECLARE
    ws RECORD;
BEGIN
    FOR ws IN SELECT id FROM core.workspace LOOP
        -- General settings
        INSERT INTO metadata.setting_definition (workspace_id, category, key, label_key, description_key, input_type, default_value, display_order)
        VALUES (ws.id, 'general', 'general.company_name', 'core.setting.company_name', 'core.setting.company_name_desc', 'text', '', 0)
        ON CONFLICT (workspace_id, key) DO NOTHING;

        INSERT INTO metadata.setting_definition (workspace_id, category, key, label_key, input_type, options, default_value, display_order)
        VALUES (ws.id, 'general', 'general.timezone', 'core.setting.timezone', 'select',
                '[{"value":"UTC","label_key":"UTC"},{"value":"America/New_York","label_key":"America/New_York"},{"value":"America/Chicago","label_key":"America/Chicago"},{"value":"America/Denver","label_key":"America/Denver"},{"value":"America/Los_Angeles","label_key":"America/Los_Angeles"},{"value":"Europe/London","label_key":"Europe/London"},{"value":"Europe/Paris","label_key":"Europe/Paris"},{"value":"Europe/Berlin","label_key":"Europe/Berlin"},{"value":"Asia/Tokyo","label_key":"Asia/Tokyo"},{"value":"Asia/Shanghai","label_key":"Asia/Shanghai"},{"value":"Asia/Ho_Chi_Minh","label_key":"Asia/Ho_Chi_Minh"},{"value":"Asia/Singapore","label_key":"Asia/Singapore"},{"value":"Australia/Sydney","label_key":"Australia/Sydney"}]'::jsonb,
                'UTC', 1)
        ON CONFLICT (workspace_id, key) DO NOTHING;

        INSERT INTO metadata.setting_definition (workspace_id, category, key, label_key, input_type, options, default_value, display_order)
        VALUES (ws.id, 'general', 'general.currency', 'core.setting.currency', 'select',
                '[{"value":"USD","label_key":"USD"},{"value":"EUR","label_key":"EUR"},{"value":"GBP","label_key":"GBP"},{"value":"JPY","label_key":"JPY"},{"value":"VND","label_key":"VND"},{"value":"CNY","label_key":"CNY"},{"value":"KRW","label_key":"KRW"},{"value":"SGD","label_key":"SGD"},{"value":"AUD","label_key":"AUD"},{"value":"CAD","label_key":"CAD"}]'::jsonb,
                'USD', 2)
        ON CONFLICT (workspace_id, key) DO NOTHING;

        INSERT INTO metadata.setting_definition (workspace_id, category, key, label_key, input_type, options, default_value, display_order)
        VALUES (ws.id, 'general', 'general.date_format', 'core.setting.date_format', 'select',
                '[{"value":"YYYY-MM-DD","label_key":"YYYY-MM-DD"},{"value":"MM/DD/YYYY","label_key":"MM/DD/YYYY"},{"value":"DD/MM/YYYY","label_key":"DD/MM/YYYY"}]'::jsonb,
                'YYYY-MM-DD', 3)
        ON CONFLICT (workspace_id, key) DO NOTHING;

        -- Appearance settings
        INSERT INTO metadata.setting_definition (workspace_id, category, key, label_key, input_type, options, default_value, display_order)
        VALUES (ws.id, 'appearance', 'appearance.theme', 'core.setting.theme', 'select',
                '[{"value":"light","label_key":"core.setting.theme_light"},{"value":"dark","label_key":"core.setting.theme_dark"},{"value":"system","label_key":"core.setting.theme_system"}]'::jsonb,
                'system', 0)
        ON CONFLICT (workspace_id, key) DO NOTHING;

        INSERT INTO metadata.setting_definition (workspace_id, category, key, label_key, input_type, default_value, display_order)
        VALUES (ws.id, 'appearance', 'appearance.language', 'core.setting.language', 'select', 'en', 1)
        ON CONFLICT (workspace_id, key) DO NOTHING;
    END LOOP;
END $$;
