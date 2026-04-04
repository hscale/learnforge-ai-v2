# W5H: RBAC, i18n Coverage, Tasks Module

## Who
AIKU Viet + Claude Code (Opus 4.6)

## What
1. Configurable RBAC permission system — role-level (21 permissions x 4 roles) and field-level (canView/canEdit per field per role)
2. i18n coverage fix — found and wrapped 94 hardcoded English strings across 7 frontend files, added 60 new translation keys
3. Tasks standalone module — extracted from CRM hybrid into proper 10th builtin module with 3 objects

## When
2026-04-04

## Where
BPMS backend (Go) + frontend (React/TypeScript), deployed to app.isobpms.com (135.181.46.209)

## Why
- **RBAC**: Roles existed in name only — admin checks were hardcoded `if role == "admin"` with no configurable permission matrix. Any non-admin user had no granular access control.
- **i18n**: Approximately 40% of UI strings were untranslated — new pages (Settings, Onboarding, Data Model) shipped with raw English strings instead of `t()` calls.
- **Tasks**: Tasks was a hybrid mess — a deactivated CRM object plus a separate `task_assignment` table from the BPM engine. Neither was a proper standalone module.

## How

### 1. Configurable RBAC (PRs #28, #29)
1. Created `metadata.role_permission` table — stores workspace_id, role, permission, allowed (boolean)
2. Built `permission.Service` in Go — loads permission matrix, caches per workspace, provides `HasPermission(role, perm)` check
3. Defined 21 permission keys: `modules.install`, `modules.uninstall`, `settings.edit`, `members.manage`, `schema.create`, `schema.edit`, `schema.delete`, `nav.edit`, `i18n.edit`, `records.create`, `records.edit`, `records.delete`, `records.export`, `workflows.create`, `workflows.edit`, `workflows.delete`, `workflows.execute`, `reports.view`, `reports.create`, `audit.view`, `roles.manage`
4. Replaced all `requireAdmin()` middleware calls with `requirePermission("perm.key")` — checks DB instead of hardcoded role string
5. Built Settings > Roles & Permissions page — 21x4 checkbox matrix, saves per-cell via mutation
6. Seeded default permissions on workspace creation (admin=all, editor=most, member=basic, viewer=read-only)

### 2. Field-Level Permissions (PR #30)
1. Wired up existing `metadata.field_permission` table (created in migration 002 but never used)
2. Extended `ConfigBuilder` to load field permissions into `ObjectConfig.FieldPerms` map
3. Added `FindManyWithRole` and `FindOneWithRole` to entity engine — filters SELECT columns based on role's canView permissions
4. Added `UpdateWithRole` — strips non-writable fields from UPDATE payload before execution
5. Built FieldPermissions checkbox UI in Data Model > Field Detail page — per-role canView/canEdit toggles
6. Frontend caches field permissions per object to avoid repeated metadata fetches

### 3. i18n Fix (2 commits)
1. Audited all frontend files for hardcoded English strings — found 94 instances across 7 files
2. Added 60 new translation keys to `en.json` and `vi.json`
3. Wrapped all strings with `t()` in: SettingsRolesPage, SettingsModulesPage, OnboardingPage, DataModelDetailPage, LanguageSettingsPage, TranslationManager, Layout
4. Verified both EN and VI render correctly

### 4. Tasks Standalone Module
1. Created `tasks` module manifest: `task` (11 fields), `taskList` (4 fields), `taskComment` (3 fields)
2. Deactivated the old CRM task object (was already partially disabled)
3. Added triggers: `taskCreated`, `taskCompleted`; action: `createTask`
4. Added navigation items and en/vi translations to manifest
5. Added tasks module to all 8 industry templates
6. Registered as 10th builtin module in startup seed

### PRs Merged
- #26: Dynamic modules (uninstall, preview, sync)
- #27: Documentation updates
- #28: RBAC enforcement (hardcoded admin -> DB-backed)
- #29: Configurable RBAC (permission matrix UI)
- #30: Field-level permissions (read + write enforcement)

## Token Usage (Estimated)
- Input: ~300K tokens
- Output: ~100K tokens
- Model: Claude Opus 4.6 (1M context)
