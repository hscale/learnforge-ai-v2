## W5H Summary — 2026-04-04

### Who
- Developer: AIKU Viet (hoangiso)
- AI: Claude Opus 4.6 (auto mode via speckit pipeline)

### What
Three features implemented across 3 branches (009, 010, 011) transforming BPMS from metadata-driven BPM with AI sidecar into a fully AI-core platform:

**Feature 009: AI Core Metadata**
- 6 new DB tables (navigation_item, language, translation, setting_definition, setting_value, schema_change_log)
- 3 new Go service packages (navigation, i18n, setting)
- AI auto-translate service (LLM-based batch translation)
- Dynamic sidebar from metadata (replaced hardcoded nav)
- Dynamic i18n from DB (replaced static JSON files, 600+ strings migrated)
- 6 new AI tools (ai_add_field, ai_undo_schema_change, ai_configure_setting, ai_get_system_status, ai_bulk_update, ai_aggregate_query)
- 3 new frontend pages (LanguageSettingsPage, TranslationManager, OnboardingPage)

**Feature 010: Dynamic Modules**
- module_definition table for DB-stored module manifests
- DefinitionStore with DB-first loading, embedded FS fallback
- 9 builtin modules auto-seeded to DB on startup
- ai_create_module AI tool — generates complete modules from natural language
- Enhanced Modules page with source badges, Create Module button, uninstall
- Module installer made resilient (non-fatal relation errors)

**Feature 011: AI Onboarding Wizard**
- 8 industry templates (Consulting, SaaS, E-commerce, Agency, Manufacturing, Healthcare, Education, NGO)
- OnboardingPage with AI description input + template grid
- installTemplate batch endpoint
- onboardingStatus check with auto-redirect for new users

### When
- Date: 2026-04-04
- Duration: Single session (~3 hours)
- Pipeline: speckit.specify → speckit.plan → speckit.tasks → speckit.implement → deploy → e2e-fix (3 cycles)

### Where
- Development: macOS (Apple Silicon)
- Production: 135.181.46.209 (Hetzner ARM64, Debian 12)
- URLs: app.isobpms.com (frontend), app-api.isobpms.com (API)

### Why
- BPMS had hardcoded navigation, static i18n JSON files, and compiled-in module manifests
- Goal: make everything metadata-driven so AI can create, configure, translate, and evolve the entire system
- Users should describe their business → AI builds the workspace (zero code, zero deploy)

### How
- Used speckit pipeline (specify → plan → tasks → implement) in auto mode
- 3 deploy cycles with e2e-fix browser testing between each
- Fixed 3 issues found during e2e (raw label keys, double-wrapped SettingsLayout, module__custom label)
- Made module installer resilient to AI-generated relation errors

### Steps (chronological)
1. speckit.specify — created spec for 009-ai-core-metadata (6 user stories, 29 requirements)
2. speckit.plan — research, data model, API contracts, quickstart
3. speckit.tasks — 57 tasks across 9 phases
4. speckit.implement — Phase 1-9 implementation
   - Migration 016 (6 tables) + 017 (600+ translation seeds)
   - 3 backend services (navigation, i18n, setting)
   - 25 metadata handler resolvers
   - Module installer extension (nav + translations + settings on install)
   - Layout.tsx sidebar rewrite (metadata-driven)
   - useLocale.tsx rewrite (DB-backed with localStorage cache)
   - 6 new AI tools
   - System prompt updated with 17 tools
5. Deploy #1 → e2e-fix found 3 issues → fixed → Deploy #2
6. speckit.specify + implement for 010-dynamic-modules
   - Migration 018 (module_definition table)
   - DefinitionStore + SeedBuiltins
   - ai_create_module tool (LLM generates full manifests)
   - Enhanced SettingsModulesPage
7. Deploy #3 → e2e verified AI module creation (Fleet Management)
8. speckit for 011-ai-onboarding
   - 8 industry templates
   - OnboardingPage wizard
   - Template install endpoint
   - Dashboard auto-redirect for new users
9. Deploy #4 → e2e verified onboarding page

### Token Usage (estimated)
- Context: ~800K tokens consumed across the session
- Output: ~50K tokens of code generated
- Files created: 15 new files
- Files modified: 12 existing files
- Migrations: 3 new (016, 017, 018)
- Deploys: 4 (backend + frontend each)

### Metrics
| Metric | Before | After |
|--------|--------|-------|
| AI tools | 10 | 17 |
| Navigation | Hardcoded arrays | Metadata-driven |
| i18n | 2 static JSON files | DB-backed, auto-translate |
| Module source | 9 embedded JSON files | DB-stored, AI-creatable |
| Languages supported | 2 (EN/VI) | Unlimited (AI translates) |
| Module creation | Edit JSON → recompile → deploy | AI chat → 10 seconds |
| Onboarding | None | AI wizard + 8 templates |
