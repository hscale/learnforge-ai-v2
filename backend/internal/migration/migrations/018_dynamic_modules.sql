-- 018_dynamic_modules.sql
-- Store module definitions in DB for dynamic module management.
-- Enables AI-created modules without recompile/redeploy.

CREATE TABLE IF NOT EXISTS metadata.module_definition (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    version VARCHAR(20) NOT NULL DEFAULT '1.0.0',
    description TEXT,
    icon VARCHAR(100),
    definition JSONB NOT NULL,
    source VARCHAR(20) NOT NULL DEFAULT 'builtin',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(name)
);

CREATE INDEX IF NOT EXISTS idx_module_def_source ON metadata.module_definition(source);
CREATE INDEX IF NOT EXISTS idx_module_def_active ON metadata.module_definition(is_active);

-- Note: Builtin modules are seeded at application startup from embedded JSON files,
-- not in this migration. This avoids duplicating large JSON manifests in SQL.
-- The Go code handles: if module_definition row doesn't exist for a builtin,
-- read from embedded FS and insert into DB.
