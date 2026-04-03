-- 014_workspace_settings.sql
-- Add workspace preferences and Google account linking.

ALTER TABLE core.workspace
    ADD COLUMN IF NOT EXISTS timezone TEXT NOT NULL DEFAULT 'UTC',
    ADD COLUMN IF NOT EXISTS default_currency TEXT NOT NULL DEFAULT 'USD',
    ADD COLUMN IF NOT EXISTS date_format TEXT NOT NULL DEFAULT 'YYYY-MM-DD';

ALTER TABLE core."user"
    ADD COLUMN IF NOT EXISTS google_sub TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_google_sub
    ON core."user"(google_sub)
    WHERE google_sub IS NOT NULL;
