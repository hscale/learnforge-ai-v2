# Data Model: Workspace Settings Overhaul

**Branch**: `005-workspace-settings` | **Date**: 2026-04-03

---

## Current Schema (core)

### core.user

| Column | Type | Constraints | Notes |
|--------|------|-------------|-------|
| id | UUID | PK, DEFAULT gen_random_uuid() | |
| email | TEXT | NOT NULL, UNIQUE | Read-only in UI |
| password_hash | TEXT | nullable | NULL for Google-only users |
| first_name | TEXT | nullable | |
| last_name | TEXT | nullable | |
| is_email_verified | BOOLEAN | NOT NULL DEFAULT false | |
| default_workspace_id | UUID | FK → workspace.id ON DELETE SET NULL | |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| updated_at | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| deleted_at | TIMESTAMPTZ | nullable | Soft delete |

### core.workspace

| Column | Type | Constraints | Notes |
|--------|------|-------------|-------|
| id | UUID | PK, DEFAULT gen_random_uuid() | |
| display_name | TEXT | NOT NULL | Editable by admin |
| subdomain | TEXT | UNIQUE, nullable | |
| logo | TEXT | nullable | URL string |
| database_schema | TEXT | NOT NULL, UNIQUE | Immutable after creation |
| allow_impersonation | BOOLEAN | NOT NULL DEFAULT false | |
| subscription_status | TEXT | NOT NULL DEFAULT 'active' | |
| metadata_version | INT | NOT NULL DEFAULT 1 | Incremented on metadata changes |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| updated_at | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| deleted_at | TIMESTAMPTZ | nullable | Soft delete |

### core.user_workspace

| Column | Type | Constraints | Notes |
|--------|------|-------------|-------|
| id | UUID | PK, DEFAULT gen_random_uuid() | |
| user_id | UUID | NOT NULL, FK → user.id ON DELETE CASCADE | |
| workspace_id | UUID | NOT NULL, FK → workspace.id ON DELETE CASCADE | |
| role | TEXT | NOT NULL DEFAULT 'member' | Values: owner, super_admin, admin, editor, member, viewer |
| locale | TEXT | NOT NULL DEFAULT 'en' | |
| avatar_url | TEXT | nullable | |
| name_first_name | TEXT | nullable | Per-workspace display name |
| name_last_name | TEXT | nullable | Per-workspace display name |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| updated_at | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| deleted_at | TIMESTAMPTZ | nullable | Soft delete |
| | | UNIQUE(user_id, workspace_id) | |

---

## Schema Changes

### 1. ALTER `core.workspace` — add 3 columns

```sql
ALTER TABLE core.workspace
    ADD COLUMN IF NOT EXISTS timezone TEXT NOT NULL DEFAULT 'UTC',
    ADD COLUMN IF NOT EXISTS default_currency TEXT NOT NULL DEFAULT 'USD',
    ADD COLUMN IF NOT EXISTS date_format TEXT NOT NULL DEFAULT 'YYYY-MM-DD';
```

| New Column | Type | Default | Description |
|------------|------|---------|-------------|
| timezone | TEXT | 'UTC' | IANA timezone identifier (e.g. 'America/New_York', 'Asia/Ho_Chi_Minh') |
| default_currency | TEXT | 'USD' | ISO 4217 currency code (e.g. 'USD', 'EUR', 'VND') |
| date_format | TEXT | 'YYYY-MM-DD' | Display format for dates. Allowed: 'YYYY-MM-DD', 'DD/MM/YYYY', 'MM/DD/YYYY' |

### 2. ALTER `core.user` — add google_sub column

```sql
ALTER TABLE core."user"
    ADD COLUMN IF NOT EXISTS google_sub TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_google_sub
    ON core."user"(google_sub)
    WHERE google_sub IS NOT NULL;
```

| New Column | Type | Default | Description |
|------------|------|---------|-------------|
| google_sub | TEXT | NULL | Google subject ID from ID token. Used for account linking and Google-only login. Nullable, unique (partial index excludes NULLs). |

### 3. No New Tables

All data fits in existing tables. No new junction tables, no new schemas.

---

## Migration File

**File:** `backend/internal/migration/migrations/009_workspace_settings.sql`

```sql
-- 009_workspace_settings.sql
-- Add workspace preferences and Google account linking.

-- Workspace preferences
ALTER TABLE core.workspace
    ADD COLUMN IF NOT EXISTS timezone TEXT NOT NULL DEFAULT 'UTC',
    ADD COLUMN IF NOT EXISTS default_currency TEXT NOT NULL DEFAULT 'USD',
    ADD COLUMN IF NOT EXISTS date_format TEXT NOT NULL DEFAULT 'YYYY-MM-DD';

-- Google account linking
ALTER TABLE core."user"
    ADD COLUMN IF NOT EXISTS google_sub TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_google_sub
    ON core."user"(google_sub)
    WHERE google_sub IS NOT NULL;
```

---

## Entity Relationships

```
core.user 1 ──── N core.user_workspace N ──── 1 core.workspace
    │                                              │
    └── default_workspace_id ──────────────────────┘
                    FK (ON DELETE SET NULL)
```

- **User 1:N UserWorkspace** — a user belongs to many workspaces via membership records.
- **Workspace 1:N UserWorkspace** — a workspace has many members.
- **User.default_workspace_id → Workspace.id** — foreign key with ON DELETE SET NULL. Determines which workspace loads on login.
- **UserWorkspace UNIQUE(user_id, workspace_id)** — prevents duplicate memberships.

---

## Validation Rules

### updateWorkspace

| Field | Rule |
|-------|------|
| display_name | Required, non-empty, max 100 characters |
| timezone | Must be a valid IANA timezone (validated against Go `time.LoadLocation`) |
| default_currency | Must be exactly 3 uppercase letters (ISO 4217: USD, EUR, VND, etc.) |
| date_format | Must be one of: `YYYY-MM-DD`, `DD/MM/YYYY`, `MM/DD/YYYY` |
| logo | Optional, valid URL or empty string |
| **Authorization** | Caller must have role `admin`, `super_admin`, or `owner` in workspace |

### updateProfile

| Field | Rule |
|-------|------|
| first_name | Required, non-empty, max 100 characters |
| last_name | Optional, max 100 characters |
| **Scope** | Updates `core.user.first_name` / `last_name` (global identity) |

### changePassword

| Field | Rule |
|-------|------|
| current_password | Required; must match existing password_hash via bcrypt |
| new_password | Required; minimum 8 characters |
| confirm_password | Required; must equal new_password (frontend validation) |
| **Precondition** | User must have a non-NULL password_hash (not Google-only) |
| **Side effect** | Revoke all existing refresh tokens for the user |

### createWorkspace

| Field | Rule |
|-------|------|
| display_name | Required, non-empty, max 100 characters |
| **Side effects** | 1. Create workspace row with generated `database_schema` (`workspace_<uuid_prefix>`) |
| | 2. Create PostgreSQL schema |
| | 3. Insert user_workspace row with role `owner` |
| | 4. Set as user's `default_workspace_id` |

### leaveWorkspace

| Field | Rule |
|-------|------|
| workspace_id | Required; must be a workspace the user belongs to |
| **Cannot leave if** | User's role is `owner` (must transfer ownership first) |
| **Cannot leave if** | User is the only member with `admin` or higher role |
| **Side effect** | Soft-delete user_workspace row (set deleted_at) |
| **Side effect** | If left workspace was default, set default_workspace_id to another workspace or NULL |

---

## State Transitions

### Workspace Lifecycle

```
[created] ──── active ──── [soft deleted]
                              (deleted_at set)
```

No state machine. Workspaces are always active until soft-deleted. Only the `owner` can delete a workspace.

### User-Workspace Membership Lifecycle

```
[join/invite] ──── active ──── [leave/remove]
                                 (deleted_at set)
```

Membership is binary: the user_workspace row exists with `deleted_at IS NULL` (active) or `deleted_at IS NOT NULL` (removed). Re-joining creates a new row or clears deleted_at.

### Password State

```
NULL (Google-only) ──── [set password] ──── has password_hash
                                                │
                                          [change password]
                                                │
                                          new password_hash
```

Google-only users have `password_hash = NULL`. They can optionally set a password to enable email+password login alongside Google.

### Google Linking State

```
NULL (no Google) ──── [link Google] ──── google_sub set
```

Users who signed up with email+password can link their Google account. The `google_sub` column transitions from NULL to a Google subject ID. Unlinking is not supported in this iteration.

---

## Indexes

Existing indexes remain unchanged. One new index added:

| Index | Table | Column(s) | Type | Notes |
|-------|-------|-----------|------|-------|
| idx_user_google_sub | core.user | google_sub | UNIQUE (partial) | WHERE google_sub IS NOT NULL — allows multiple NULLs |

No additional indexes needed for the new workspace columns (timezone, default_currency, date_format) as they are never queried as filter/join conditions.

---

## GraphQL Mutations (Data Flow)

| Mutation | Tables Modified | Returns |
|----------|----------------|---------|
| updateWorkspace | core.workspace | Updated workspace object |
| updateProfile | core.user | Updated user object |
| changePassword | core.user, core.app_token (revoke) | Success boolean |
| createWorkspace | core.workspace, core.user_workspace, core.user | New workspace object |
| leaveWorkspace | core.user_workspace, core.user | Success boolean |
| linkGoogleAccount | core.user (set google_sub) | Updated user object |

All mutations update the `updated_at` timestamp on modified rows.
