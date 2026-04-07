-- 023_platform_admin.sql
-- Platform super admin: is_platform_admin flag, is_disabled flag, platform_setting table.

-- Add platform admin and disabled flags to user table
ALTER TABLE core."user" ADD COLUMN IF NOT EXISTS is_platform_admin BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE core."user" ADD COLUMN IF NOT EXISTS is_disabled BOOLEAN NOT NULL DEFAULT false;

-- Partial index for fast platform admin lookup
CREATE INDEX IF NOT EXISTS idx_user_platform_admin ON core."user"(is_platform_admin) WHERE is_platform_admin = true;

-- Set initial platform admin
UPDATE core."user" SET is_platform_admin = true WHERE email = 'hoanganhhung.vp@gmail.com';

-- Platform settings (global, not workspace-scoped)
CREATE TABLE IF NOT EXISTS core.platform_setting (
    key TEXT PRIMARY KEY,
    value JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed default platform settings
INSERT INTO core.platform_setting (key, value) VALUES
    ('platform_name', '"ISO BPMS"'),
    ('signup_enabled', 'true'),
    ('allowed_email_domains', '[]'),
    ('default_modules', '["crm"]')
ON CONFLICT (key) DO NOTHING;
