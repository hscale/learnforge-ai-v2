# Data Model: BPMS AI-Core Platform

**Branch**: `009-ai-core-metadata` | **Date**: 2026-04-04

## New Entities

### Navigation Item (`metadata.navigation_item`)

Represents a sidebar menu entry. Replaces hardcoded arrays in Layout.tsx.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | Unique identifier |
| workspace_id | UUID | FK → core.workspace, NOT NULL | Workspace scope |
| key | VARCHAR(100) | NOT NULL, UNIQUE per workspace | Stable identifier (e.g., "crm", "crm.people") |
| label_key | VARCHAR(255) | NOT NULL | Translation key (e.g., "core.nav.dashboard") |
| icon | TEXT | | SVG path data for the icon |
| route | VARCHAR(255) | | URL path (null for group headers) |
| parent_id | UUID | FK → self | Parent nav item (null for top-level) |
| display_order | INTEGER | NOT NULL, DEFAULT 0 | Sort order within parent |
| role_filter | VARCHAR(50) | DEFAULT 'member' | Minimum role required (member, admin) |
| source_module | VARCHAR(100) | | Module that created this item (null for core items) |
| is_active | BOOLEAN | DEFAULT true | Soft-disable without removal |
| created_at | TIMESTAMPTZ | DEFAULT now() | |

**Relationships**:
- Self-referential: parent_id → navigation_item.id (parent-child nesting)
- Scoped by workspace_id

**State transitions**: None (static metadata)

**Validation rules**:
- key must be unique within workspace
- route required when parent_id is not null (leaf items must have routes)
- display_order must be non-negative

---

### Language (`metadata.language`)

Represents a supported language for a workspace.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | Unique identifier |
| workspace_id | UUID | FK → core.workspace, NOT NULL | Workspace scope |
| code | VARCHAR(10) | NOT NULL | ISO 639-1 code (en, vi, ja, zh, ko, fr, ar) |
| label | VARCHAR(100) | NOT NULL | Display label in English (e.g., "Japanese") |
| native_label | VARCHAR(100) | | Label in the language itself (e.g., "日本語") |
| direction | VARCHAR(3) | DEFAULT 'ltr' | Text direction: 'ltr' or 'rtl' |
| is_default | BOOLEAN | DEFAULT false | Default language for this workspace |
| is_active | BOOLEAN | DEFAULT true | Whether available for selection |
| created_at | TIMESTAMPTZ | DEFAULT now() | |

**Validation rules**:
- code must be unique within workspace
- Exactly one language must have is_default = true per workspace
- code must be a valid ISO 639-1 code (validated at application layer)

---

### Translation (`metadata.translation`)

Represents a localized string.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | Unique identifier |
| workspace_id | UUID | FK → core.workspace, NOT NULL | Workspace scope |
| namespace | VARCHAR(100) | NOT NULL | Module/domain prefix (core, crm, hrm) |
| key | VARCHAR(255) | NOT NULL | Translation key within namespace |
| lang_code | VARCHAR(10) | NOT NULL | Language code (en, vi, ja) |
| value | TEXT | NOT NULL | Translated string |
| source | VARCHAR(20) | DEFAULT 'human' | Origin: 'ai', 'human', 'import', 'seed' |
| is_verified | BOOLEAN | DEFAULT false | Human-reviewed flag |
| updated_at | TIMESTAMPTZ | DEFAULT now() | Last modification |

**Unique constraint**: (workspace_id, namespace, key, lang_code)

**Validation rules**:
- value must not be empty
- namespace must match a known pattern (core, module name, or custom)
- AI auto-translate sets source='ai', is_verified=false
- Human edits set source='human', is_verified=true
- AI must not overwrite records where is_verified=true

---

### Setting Definition (`metadata.setting_definition`)

Schema for a workspace setting. Defines what settings exist and how to render them.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | Unique identifier |
| workspace_id | UUID | FK → core.workspace, NOT NULL | Workspace scope |
| category | VARCHAR(100) | NOT NULL | Grouping (general, appearance, notifications, module-specific) |
| key | VARCHAR(255) | NOT NULL, UNIQUE per workspace | Setting identifier (e.g., "general.company_name") |
| label_key | VARCHAR(255) | NOT NULL | Translation key for the label |
| description_key | VARCHAR(255) | | Translation key for help text |
| input_type | VARCHAR(50) | NOT NULL | Render type: text, number, toggle, select, color, json, textarea |
| options | JSONB | | For select type: [{"value":"v","label_key":"k"}] |
| default_value | TEXT | | Default value as string |
| validation | JSONB | | Rules: {"required": true, "min": 0, "max": 100, "pattern": "..."} |
| display_order | INTEGER | DEFAULT 0 | Sort within category |
| source_module | VARCHAR(100) | | Module that registered this setting |
| created_at | TIMESTAMPTZ | DEFAULT now() | |

---

### Setting Value (`metadata.setting_value`)

Actual setting values per workspace.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | Unique identifier |
| workspace_id | UUID | FK → core.workspace, NOT NULL | Workspace scope |
| setting_key | VARCHAR(255) | NOT NULL | References setting_definition.key |
| value | TEXT | NOT NULL | Current value as string |
| updated_at | TIMESTAMPTZ | DEFAULT now() | |
| updated_by | UUID | FK → core.users | Who changed it |

**Unique constraint**: (workspace_id, setting_key)

---

### Schema Change Log (`metadata.schema_change_log`)

Audit trail for AI-initiated schema changes with rollback capability.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | Unique identifier |
| workspace_id | UUID | FK → core.workspace, NOT NULL | |
| change_type | VARCHAR(50) | NOT NULL | create_object, add_field, modify_field, remove_field, add_relation |
| target_object | VARCHAR(100) | | Object name affected |
| target_field | VARCHAR(100) | | Field name affected (if applicable) |
| change_detail | JSONB | NOT NULL | Full details of the change |
| rollback_sql | TEXT | NOT NULL | SQL to reverse this change |
| applied_at | TIMESTAMPTZ | DEFAULT now() | |
| rolled_back_at | TIMESTAMPTZ | | Null if not rolled back |
| initiated_by | VARCHAR(20) | DEFAULT 'ai' | 'ai' or 'human' |
| session_id | VARCHAR(100) | | AI chat session that triggered this |

## Modified Entities

### Module Manifest (JSON, not a DB table)

Extended with three new optional arrays:

| New Field | Type | Description |
|-----------|------|-------------|
| navigation | array | Navigation items to register on install |
| settings | array | Setting definitions to register on install |
| translations | object | Base translations keyed by language code |

### Existing `metadata.workflow_definition`

No schema changes. AI workflow composer creates records using existing columns (name, description, trigger_type, trigger_config, definition, status='draft').

## Entity Relationship Summary

```
core.workspace
  ├── metadata.navigation_item (1:N, scoped)
  │     └── self-reference: parent_id (tree structure)
  ├── metadata.language (1:N, scoped)
  ├── metadata.translation (1:N, scoped)
  │     └── references language by lang_code
  ├── metadata.setting_definition (1:N, scoped)
  ├── metadata.setting_value (1:N, scoped)
  │     └── references setting_definition by key
  └── metadata.schema_change_log (1:N, scoped)
```

## Migration File

All new tables go in `backend/internal/migration/migrations/016_ai_core_metadata.sql`.

Seed data in the migration:
- 2 default languages per workspace: English (default), Vietnamese
- ~15 core navigation items (Dashboard, Tasks, Approvals, Workflows, Settings tree)
- ~20 core setting definitions (company_name, timezone, currency, date_format, theme, language, etc.)
- Migration of existing en.json/vi.json content as seed translations with source='seed'
