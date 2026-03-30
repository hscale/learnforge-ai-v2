-- 002_metadata_schema.sql
-- Metadata schema: object and field definitions, views.
-- Rows scoped by workspace_id.

CREATE SCHEMA IF NOT EXISTS metadata;

-- Object metadata: defines CRM objects (person, company, etc. + custom objects)
CREATE TABLE metadata.object_metadata (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    name_singular TEXT NOT NULL,
    name_plural TEXT NOT NULL,
    label_singular TEXT NOT NULL,
    label_plural TEXT NOT NULL,
    description TEXT,
    icon TEXT,
    is_custom BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT true,
    is_system BOOLEAN NOT NULL DEFAULT false,
    is_remote BOOLEAN NOT NULL DEFAULT false,
    is_searchable BOOLEAN NOT NULL DEFAULT true,
    is_label_synced_with_name BOOLEAN NOT NULL DEFAULT true,
    label_identifier_field_metadata_id UUID,
    image_identifier_field_metadata_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(workspace_id, name_singular)
);

CREATE INDEX idx_object_metadata_workspace ON metadata.object_metadata(workspace_id);

-- Field metadata: defines fields on objects
CREATE TABLE metadata.field_metadata (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    object_metadata_id UUID NOT NULL REFERENCES metadata.object_metadata(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    label TEXT NOT NULL,
    type TEXT NOT NULL,
    description TEXT,
    icon TEXT,
    is_custom BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT true,
    is_system BOOLEAN NOT NULL DEFAULT false,
    is_nullable BOOLEAN NOT NULL DEFAULT true,
    is_unique BOOLEAN NOT NULL DEFAULT false,
    default_value JSONB,
    options JSONB,
    settings JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(object_metadata_id, name)
);

CREATE INDEX idx_field_metadata_workspace ON metadata.field_metadata(workspace_id);
CREATE INDEX idx_field_metadata_object ON metadata.field_metadata(object_metadata_id);

-- Relation metadata: defines relations between objects
CREATE TABLE metadata.relation_metadata (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    relation_type TEXT NOT NULL, -- 'ONE_TO_MANY', 'MANY_TO_ONE', 'MANY_TO_MANY', 'ONE_TO_ONE'
    source_object_metadata_id UUID NOT NULL REFERENCES metadata.object_metadata(id) ON DELETE CASCADE,
    source_field_metadata_id UUID NOT NULL REFERENCES metadata.field_metadata(id) ON DELETE CASCADE,
    target_object_metadata_id UUID NOT NULL REFERENCES metadata.object_metadata(id) ON DELETE CASCADE,
    target_field_metadata_id UUID NOT NULL REFERENCES metadata.field_metadata(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_relation_metadata_workspace ON metadata.relation_metadata(workspace_id);

-- Index metadata: defines database indexes on objects
CREATE TABLE metadata.index_metadata (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    object_metadata_id UUID NOT NULL REFERENCES metadata.object_metadata(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    is_unique BOOLEAN NOT NULL DEFAULT false,
    index_where_clause TEXT,
    index_type TEXT NOT NULL DEFAULT 'BTREE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Index field metadata
CREATE TABLE metadata.index_field_metadata (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    index_metadata_id UUID NOT NULL REFERENCES metadata.index_metadata(id) ON DELETE CASCADE,
    field_metadata_id UUID NOT NULL REFERENCES metadata.field_metadata(id) ON DELETE CASCADE,
    "order" INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- View definitions
CREATE TABLE metadata.view (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    object_metadata_id UUID NOT NULL REFERENCES metadata.object_metadata(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT 'table', -- 'table', 'kanban', 'calendar', 'timeline'
    icon TEXT,
    position INT NOT NULL DEFAULT 0,
    is_compact BOOLEAN NOT NULL DEFAULT false,
    key TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_view_workspace_object ON metadata.view(workspace_id, object_metadata_id);

-- View field visibility and order
CREATE TABLE metadata.view_field (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    view_id UUID NOT NULL REFERENCES metadata.view(id) ON DELETE CASCADE,
    field_metadata_id UUID NOT NULL REFERENCES metadata.field_metadata(id) ON DELETE CASCADE,
    position INT NOT NULL DEFAULT 0,
    size INT NOT NULL DEFAULT 150,
    is_visible BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- View filters
CREATE TABLE metadata.view_filter (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    view_id UUID NOT NULL REFERENCES metadata.view(id) ON DELETE CASCADE,
    field_metadata_id UUID NOT NULL REFERENCES metadata.field_metadata(id) ON DELETE CASCADE,
    operand TEXT NOT NULL,
    value TEXT,
    display_value TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- View sorts
CREATE TABLE metadata.view_sort (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    view_id UUID NOT NULL REFERENCES metadata.view(id) ON DELETE CASCADE,
    field_metadata_id UUID NOT NULL REFERENCES metadata.field_metadata(id) ON DELETE CASCADE,
    direction TEXT NOT NULL DEFAULT 'AscNullsLast',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Object-level permissions
CREATE TABLE metadata.object_permission (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    object_metadata_id UUID NOT NULL REFERENCES metadata.object_metadata(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    can_read BOOLEAN NOT NULL DEFAULT true,
    can_create BOOLEAN NOT NULL DEFAULT true,
    can_update BOOLEAN NOT NULL DEFAULT true,
    can_delete BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Field-level permissions
CREATE TABLE metadata.field_permission (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES core.workspace(id) ON DELETE CASCADE,
    field_metadata_id UUID NOT NULL REFERENCES metadata.field_metadata(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    can_read BOOLEAN NOT NULL DEFAULT true,
    can_update BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
