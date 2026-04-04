# W5H: Dynamic Modules (010)

## Who
AIKU Viet (developer) + Claude Code (AI pair programmer, claude-opus-4-6 with 1M context)

## What
Dynamic module system — complete uninstall with dependency checks, module preview before AI install, navigation + translations for all 9 modules, auto-sync on startup, and code cleanup removing duplication and bugs.

## When
2026-04-04

## Where
BPMS backend (Go) + frontend (React/TypeScript), branch `feat/dynamic-modules` (PR #26 merged to main), plus refactor commit 6a150fa pushed directly to main. Deployed to app.isobpms.com (server 135.181.46.209).

## Why
Spec 010 required a complete dynamic module lifecycle. Most infrastructure was built in 009 (AI core metadata), but significant gaps remained:
- Uninstall was incomplete — did not drop workspace tables or clean up relations, nav items, translations, settings, or workflow node types
- Only CRM had navigation and translation arrays in its manifest; the other 8 modules had none
- AI-generated modules installed immediately with no preview step
- Manifest changes to builtin modules did not sync to DB after initial seed

## How

### Step 1: Complete Uninstall Flow
- Rewrote `resolveUninstallModule` in `metadata_handler.go`
- Queries object names BEFORE deleting metadata (otherwise table names are lost)
- Drops workspace tables, cleans relations, nav items, translations, settings, workflow node types
- All cleanup happens in correct dependency order

### Step 2: Cross-Module Dependency Check
- Before uninstall, queries whether other installed modules have FK relations targeting this module's objects
- Returns warning with dependent module names if found
- Supports `force=true` variable to override and uninstall anyway

### Step 3: Navigation + Translations for All 9 Module Manifests
- Added `navigation` and `translations` arrays to 8 module manifests (HRM, Project, Finance, Inventory, Document, Helpdesk, Procurement, Marketing)
- CRM already had them from 009
- Total: 64 nav items (4 core + 60 from modules)
- Vietnamese translations for all object labels

### Step 4: Module Preview Before AI Install
- New `generateModulePreview` mutation — calls LLM to generate manifest JSON, returns objects/fields/relations preview without installing
- New `installModuleFromManifest` mutation — takes manifest JSON directly and installs
- Exported `GenerateManifest()` from `tool_create_module.go` for reuse
- Two-step UI flow in `SettingsModulesPage.tsx`: describe module -> preview objects/fields -> confirm install

### Step 5: Auto-Sync on Startup
- `SyncModuleExtras()` runs on API startup after `SeedBuiltins()`
- Checks installed modules for missing nav items and translations, registers them
- `SeedBuiltins()` changed to always upsert so manifest changes propagate to DB

### Step 6: Code Cleanup
- Removed duplicate `camelToSnake` function from `metadata_handler.go` (now uses exported `module.CamelToSnake`)
- Deduplicated Install() phases 4b/4c — now calls `RegisterNavItems()` and `RegisterTranslations()` instead of inline code
- Fixed double `metadata_version` bump bug (Install already bumps; callers were bumping again)
- Fixed ignored query errors in uninstall path
- Added TypeScript interfaces in frontend (`ModulePreview`, `PreviewObject`, etc.)
- Replaced stringly-typed error detection with proper patterns

### Files Changed (14 + 4 cleanup)
- `backend/internal/graphql/metadata_handler.go` — uninstall fix, dependency check, preview/install endpoints
- `backend/internal/module/registry.go` — RegisterNavItems(), RegisterTranslations(), exported CamelToSnake
- `backend/internal/module/definition_store.go` — SeedBuiltins always upserts, SyncModuleExtras()
- `backend/cmd/api/main.go` — wire moduleCreator, SyncModuleExtras call
- `backend/internal/ai/tool_create_module.go` — exported GenerateManifest
- `app/src/pages/SettingsModulesPage.tsx` — two-step preview UI, proper types
- 8 module `manifest.json` files — navigation + translations arrays

## Token Usage (Estimated)
- ~150K input tokens, ~50K output tokens across the session
- 3 parallel explore agents for initial codebase research
- 2 parallel agents for manifest generation (4 modules each)
- 3 parallel agents for code review (reuse, quality, efficiency)
