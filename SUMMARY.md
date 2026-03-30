# W5H Summary — BPMS Platform Build

## Who
- Developer: Claude Code (AI agent) + User (hoangiso)

## What
Built a complete metadata-driven Business Process Management System from scratch:
- Go backend with 6 core engines (entity, process, automation, event, view, module)
- React frontend with 30 components (Twenty CRM-inspired UI)
- CRM module with 5 objects, 38 fields, 3 relations
- DuraDX workflow builder integration
- Dark/light theme + EN/VI i18n

## When
- 2026-03-30 to 2026-03-31 (single session)

## Where
- Repository: github.com/netadx1ai/isobpms (private)
- Backend: Go 1.25 + PostgreSQL 14+
- Frontend: React 18 + Vite + Apollo Client

## Why
- Needed a metadata-driven BPMS that matches Twenty CRM's UX
- Zero-code entity creation (create objects/fields via API → instant DB tables)
- Modular architecture (CRM is just one module, can add HRM, Project, etc.)

## How

### Steps Executed
1. **Phase 1**: Entity engine + module system (config_builder, table_manager, engine, manifest, registry)
2. **Phase 2**: Dynamic GraphQL (schema_generator, auth_resolver, entity_resolver, handler rewrite)
3. **Phase 3**: Event bus + SSE realtime (sync hooks, pg_notify, SSE handler)
4. **Phase 4**: Process engine (state machine, transitions, history)
5. **Phase 5**: Automation engine (rules, conditions, actions)
6. **Phase 6**: View engine + relation resolver
7. **Frontend v1**: Lightweight React app (auth, dashboard, CRUD, detail)
8. **E2E testing**: 30/30 API tests pass, browser E2E verification
9. **Twenty UI clone**: Light theme, side panel, inline editing, type-aware cells
10. **6 features**: Filters/sort, data model UI, search ⌘K, kanban, rich detail, workflow UI
11. **DuraDX integration**: Workflow builder with 13 node types
12. **Dark/light theme**: CSS custom properties + toggle
13. **i18n EN/VI**: JSON dictionaries + locale context
14. **UX polish**: Field type picker, relation editor, settings layout, breadcrumbs, column resize/reorder

### Token Usage
- Estimated total: ~800K-1M tokens across planning, exploration, coding, and verification
- Multiple parallel subagents used for bulk file creation and modification

### Files Created
- Backend: 35 Go files + 5 SQL migrations + 1 JSON manifest
- Frontend: ~30 TypeScript/React files + 2 JSON i18n files
- Docs: README.md, CLAUDE.md, CHANGELOG.md, architecture.md, lessons-learned.md
