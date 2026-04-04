# Implementation Plan: BPMS AI-Core Platform

**Branch**: `009-ai-core-metadata` | **Date**: 2026-04-04 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/009-ai-core-metadata/spec.md`

## Summary

Transform BPMS from a metadata-driven BPM with an AI sidecar (10 tools, static i18n, hardcoded navigation) into a fully AI-core platform where AI creates, configures, translates, and evolves the entire system through metadata. This requires 4 new metadata tables (navigation_item, language, translation, setting_definition), migration of static JSON i18n to DB-backed translations with AI auto-translate, dynamic sidebar rendering from metadata, metadata-driven settings UI, and expansion of the AI tool registry from 10 to 25+ tools covering schema, workflow, navigation, i18n, and system operations.

## Technical Context

**Language/Version**: Go 1.25 (backend), TypeScript + React 18 (frontend)
**Primary Dependencies**: Chi v5, pgx v5, Apollo Client, Vite, @duradx/workflow-builder-react
**Storage**: PostgreSQL 14+ with multi-tenant schemas (core, metadata, workspace_<id>)
**Testing**: backend/e2e_test.py (Python), `npx vite build` (frontend gate)
**Target Platform**: Web application (SPA + REST/GraphQL API)
**Project Type**: Web service (Go API) + SPA (React frontend)
**Performance Goals**: <200ms p95 for list queries, <100ms for single record, <2s TTI, <500KB gzipped JS
**Constraints**: Translation fetch must not degrade page load; AI auto-translate batch must complete <60s for 200+ keys
**Scale/Scope**: <50 modules, <500 objects, <10,000 translation keys, 10 active languages

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Metadata-Driven Architecture | PASS | This feature extends metadata-driven to navigation, i18n, settings — fully aligned |
| II. Security & Data Safety | PASS | All new tables use parameterized queries via pgx; AI tools respect JWT auth + role checks |
| III. Code Quality | PASS | Replacing hardcoded arrays with metadata lookups reduces complexity; AI tool pattern follows existing registry |
| IV. Testing Standards | PASS | Each phase includes e2e tests; migration tested via seed_data.py |
| V. User Experience Consistency | PASS | Dynamic sidebar preserves existing visual patterns; i18n migrates from static to dynamic without UX change |
| VI. Performance Requirements | WATCH | Translation fetch at page load must be cached; lazy-load translations per module if >5000 keys |

## Project Structure

### Documentation (this feature)

```text
specs/009-ai-core-metadata/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   ├── navigation-api.md
│   ├── i18n-api.md
│   ├── settings-api.md
│   └── ai-tools-api.md
└── tasks.md             # Phase 2 output (via /speckit.tasks)
```

### Source Code (repository root)

```text
backend/
├── cmd/api/main.go                          # Wire new services + AI tools
├── internal/
│   ├── migration/migrations/
│   │   └── 016_ai_core_metadata.sql         # navigation, language, translation, setting tables
│   ├── navigation/
│   │   └── service.go                       # Navigation CRUD + module auto-register
│   ├── i18n/
│   │   ├── service.go                       # Translation CRUD + batch fetch
│   │   └── auto_translate.go                # AI batch translation via LLM
│   ├── setting/
│   │   └── service.go                       # Setting definition + value CRUD
│   ├── ai/
│   │   ├── tool_schema_ops.go               # create_object, add_field, modify_field, remove_field, add_relation
│   │   ├── tool_workflow_compose.go          # create_workflow_from_nl, add_workflow_step
│   │   ├── tool_navigation.go               # set_menu_items, create_view
│   │   ├── tool_i18n.go                     # add_language, translate_keys, verify_translation
│   │   ├── tool_settings.go                 # configure_setting, get_system_status
│   │   └── tool_data_ops.go                 # bulk_update, aggregate_query
│   ├── graphql/
│   │   └── metadata_handler.go              # Extend with navigation/i18n/setting endpoints
│   └── module/
│       └── registry.go                      # Extend Install() to auto-register nav items + translations

app/
├── src/
│   ├── hooks/
│   │   └── useLocale.tsx                    # Rewrite: fetch from /metadata API, cache in localStorage
│   ├── components/
│   │   ├── Layout.tsx                       # Rewrite sidebar: render from navigation metadata
│   │   └── TranslationManager.tsx           # Admin UI: review/verify/edit translations
│   ├── pages/
│   │   ├── SettingsDynamicPage.tsx           # Dynamic settings rendered from metadata
│   │   └── LanguageSettingsPage.tsx          # Language management (add/remove/set default)
│   └── i18n/
│       ├── en.json                          # Kept as seed data source, then migrated to DB
│       └── vi.json                          # Kept as seed data source, then migrated to DB
```

**Structure Decision**: Extends existing backend/app structure with new service packages (navigation, i18n, setting) following the same pattern as existing services (metadata, workflow). No new top-level directories.

## Complexity Tracking

> No constitution violations. Performance watch item mitigated by localStorage caching + cache invalidation on metadata_version bump.
