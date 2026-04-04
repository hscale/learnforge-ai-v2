# Session Summary: Notes Module + i18n + Installer Fix

**Date:** 2026-04-04
**Branch:** 009-ai-core-metadata → main
**Commits:** 3 (`0b27c91`, `5ba9859`, `1eab20a`)
**Tokens:** ~150K (main conversation + 2 background i18n agents ~70K each)

---

## W5H Analysis

### Who
Claude Code AI agent (Opus 4.6) for AIKU Viet

### What
- Extracted Notes as standalone universal module from CRM (11th builtin module)
- Fixed i18n coverage: wrapped ~80 hardcoded English strings in workflow editors, onboarding, and modules pages
- Fixed module installer to use upsert (ON CONFLICT DO UPDATE) for object/field metadata — handles module migration

### When
2026-04-04

### Where
BPMS platform (app.isobpms.com), backend Go + frontend React

### Why
- Notes (like Tasks before it) should be universal — usable across all modules, not just CRM. Any record in any module can have notes attached via linkedRecordId/linkedObjectName.
- i18n strings were hardcoded in workflow editors (bpms-editors.tsx had ~60 raw English strings), onboarding page, and modules page — breaking Vietnamese UI.
- Module installer failed when migrating objects between modules because INSERT would conflict on existing metadata rows.

### How
Created notes/manifest.json with full module definition, removed note from CRM manifest, updated Go embed/loader/templates, used parallel agents for i18n, fixed installer with upsert + AddColumn logic.

---

## Steps

### 1. Created standalone notes module manifest
- `backend/internal/module/modules/notes/manifest.json`
- Objects: `note` (7 fields: title, body, linkedRecordId, linkedObjectName, priority, isPinned, createdById), `noteComment` (3 fields: body, noteId, authorId)
- 1 relation: noteComment → note
- 1 trigger: `notes.noteCreated`
- 1 action: `notes.addNote`
- Navigation group order 55, with en+vi translations

### 2. Removed note from CRM manifest
- Removed note object definition and fields from `crm/manifest.json`
- Removed `crm.notes` navigation item
- Removed note-related translations from CRM
- Added `crm.quotes` navigation item

### 3. Updated Go embed and module registry
- Updated `go:embed` directive to include `modules/notes/manifest.json`
- Added notes to `SeedBuiltins()` (now 11 modules total)
- Added notes to `allModules` slice
- Updated all 8 industry templates (consulting, saas, ecommerce, agency, manufacturing, healthcare, education, ngo) to include notes module

### 4. Built + deployed backend, cleaned stale data
- Cross-compiled for linux/arm64
- Deployed to production server (135.181.46.209)
- Manually cleaned stale data from prod DB:
  - DELETE 2 stale `crm.notes` entries from `metadata.navigation_item`
  - DELETE 8 stale note translations from `metadata.translation`

### 5. Parallel i18n fix (2 background agents)
- **Agent 1:** `bpms-editors.tsx` — wrapped ~60 hardcoded strings (field labels, placeholders, dropdown options, section headers)
- **Agent 2:** `WorkflowListPage.tsx`, `OnboardingPage.tsx`, `SettingsModulesPage.tsx` — remaining hardcoded strings
- Total: 87 new keys added to both `en.json` and `vi.json`

### 6. Built + deployed frontend
- Vite build with production API URL
- Deployed static assets to production server

### 7. Fixed module installer (upsert logic)
- `object_metadata` INSERT now uses `ON CONFLICT (workspace_id, name_singular) DO UPDATE RETURNING id`
- `field_metadata` INSERT now uses `ON CONFLICT (object_metadata_id, name) DO UPDATE RETURNING id`
- `CreateTable IF NOT EXISTS` followed by `AddColumn` for each field — ensures missing columns are added to existing tables
- Relation metadata insert made non-fatal (logs warning on duplicate, continues)

### 8. Built + deployed backend, verified
- Deployed updated installer
- Verified `installModule("notes")` succeeds on fresh and existing workspaces
- Verified `installModule("tasks")` still succeeds (regression check)
