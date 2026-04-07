# Data Model: Platform Super Admin Dashboard

**Feature**: 053-platform-admin-dashboard  
**Date**: 2026-04-07

## Schema Changes

### Modified Tables

#### `core."user"` — Add platform admin flag and disabled status

| Column | Type | Default | Description |
|--------|------|---------|-------------|
| `is_platform_admin` | BOOLEAN | `false` | Platform-level admin access (independent of workspace roles) |
| `is_disabled` | BOOLEAN | `false` | Account disabled by platform admin (blocks authentication) |

**Index**: `idx_user_platform_admin ON core."user"(is_platform_admin) WHERE is_platform_admin = true` (partial index for fast lookup of platform admins)

#### `core.workspace` — No schema changes

Uses existing `subscription_status` column (`'active'` / `'suspended'`) for workspace suspension. No new columns needed.

### New Tables

#### `core.platform_setting`

Global platform configuration. One row per setting key. Not workspace-scoped.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `key` | TEXT | PRIMARY KEY | Setting identifier |
| `value` | JSONB | NOT NULL | Setting value (typed per key) |
| `updated_at` | TIMESTAMPTZ | DEFAULT now() | Last modification timestamp |

**Seed data** (inserted by migration):

| Key | Default Value | Description |
|-----|--------------|-------------|
| `platform_name` | `"ISO BPMS"` | Display name for the platform |
| `signup_enabled` | `true` | Whether public signup is allowed |
| `allowed_email_domains` | `[]` | Empty = all domains allowed; non-empty = whitelist |
| `default_modules` | `["crm"]` | Module names to auto-install on new workspace creation |

## Entity Relationships

```
core."user"
  ├── is_platform_admin (bool) — grants access to /platform/* routes
  ├── is_disabled (bool) — blocks authentication
  └── 1:N → core.user_workspace → core.workspace
                                     └── subscription_status ('active'|'suspended')

core.platform_setting
  └── standalone key-value store (no FK relationships)
```

## State Transitions

### Workspace Status
```
active ──[platform admin suspends]──→ suspended
suspended ──[platform admin activates]──→ active
```

### User Account Status
```
enabled (is_disabled=false) ──[platform admin disables]──→ disabled (is_disabled=true)
disabled ──[platform admin enables]──→ enabled
```

## JWT Claims Extension

The `Claims` struct in `backend/internal/auth/token.go` adds:

```
IsPlatformAdmin bool `json:"isPlatformAdmin,omitempty"`
```

This is included in ACCESS tokens only. The frontend reads this from the decoded JWT to show/hide the platform admin navigation link and guard routes.

## Validation Rules

- `is_platform_admin`: Cannot remove the flag from the last platform admin (enforced in service layer, not DB constraint).
- `is_disabled`: Cannot disable a user who is the last platform admin (enforced in service layer).
- `platform_setting.key`: Only predefined keys are accepted (validated in service layer).
- `allowed_email_domains`: Validated as an array of valid domain strings (no `@` prefix).
- `default_modules`: Validated against known module names from the definition store.
