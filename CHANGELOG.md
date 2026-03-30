# Changelog

## v0.2.0 — 2026-03-31

### Workflow Builder UX Overhaul — Plugin Auto-Registration Architecture

**Workflow Node Type Registry**
- New `metadata.workflow_node_type` table — centralized registry for triggers, actions, and human nodes
- 17 built-in BPMS node types seeded on migration: 7 triggers, 8 actions, 2 human-in-the-loop
- Module manifest extended with `triggers` and `actions` arrays for plugin auto-registration
- CRM module ships with 4 module-specific nodes: Deal Stage Changed, New Lead, Create Follow-Up Task, Update Deal Stage

**Backend Workflow CRUD**
- New `metadata.workflow_definition` table — replaces localStorage persistence
- New `workflow/service.go` — full CRUD + status lifecycle (draft/active/paused/archived)
- New `workflow_handler.go` — GraphQL operations: `workflowNodeTypes`, `workflows`, `workflow`, `createWorkflow`, `updateWorkflow`, `deleteWorkflow`
- Wired into `/metadata` endpoint via handler delegation pattern

**Frontend BPMS Nodes**
- `bpms-nodes.ts` — registers 3 BPMS categories (Triggers, Actions, Human Tasks) + 17 built-in node types with DuraDX builder
- `bpms-editors.tsx` — 12 metadata-aware property editors with object/field pickers, template variable hints
- `useWorkspaceObjects.ts` — hook fetches objects + fields from metadata API for editor dropdowns
- Dynamic loading: `loadAndRegisterNodeTypes()` fetches module-contributed node types from API at editor load

**Improved Workflow Pages**
- WorkflowEditorPage: backend persistence, status badge + activate/pause toggle, BPMS node palette
- WorkflowListPage: status column with colored badges, trigger type column, activate/pause/duplicate actions
- Backward-compatible: falls back to localStorage if API unavailable

---

## v0.1.1 — 2026-03-31

### Theme Polish + Seed Data

**Dark/light theme overhaul**
- Added 18 semantic CSS variables (accent, success, warning, error, info, purple, neutral, overlay, highlight, kanban)
- Replaced ~50+ hardcoded hex colors across CSS and TSX files with theme variables
- Both light and dark modes now fully readable across all pages
- Badge/tag colors adapt per theme (pastel light → saturated dark backgrounds)
- Removed redundant dark-mode CSS overrides (now handled by variables)

**Seed data**
- Added `backend/seed_data.py` — seeds 71 realistic CRM records via GraphQL API
- 12 companies, 20 people, 16 opportunities, 15 tasks, 8 notes
- Opportunities span all 6 pipeline stages ($38K–$1.2M)
- People have avatars, emails, LinkedIn, job titles, linked to companies

**Bug fixes**
- Fixed RecordListPage state persistence: viewMode/filters/sort now reset when navigating between object types (kanban state no longer leaks to non-kanban objects)
- Fixed Notes page not rendering table when navigated from Tasks kanban view

**Docs**
- Updated CLAUDE.md with CSS variable reference, theming rules, seed data, gotchas
- Updated README.md with frontend section, seed data, correct port numbers
- Updated architecture.md with frontend and theming details

---

## v0.1.0 — 2026-03-30

### Initial Release — Metadata-Driven BPMS Platform

**Backend (Go)**
- Entity engine: metadata-driven CRUD for any object type
- Process engine: state machine with Start/Transition/Cancel/GetHistory
- Automation engine: event-driven rules with conditions and actions
- Event bus: sync hooks + async subscribers + pg_notify for SSE
- View engine: saved views with filters, sorts, field ordering
- Module system: JSON manifest → metadata + real DB tables (CRM module ships with 5 objects)
- Dynamic GraphQL schema generation per workspace
- Multi-tenant PostgreSQL (schema-per-workspace)
- JWT auth with two-step token exchange
- 5 SQL migrations (core, metadata, process, automation, module)

**Frontend (React)**
- CRM dashboard with metadata-driven object cards
- Record list with inline editable cells (16 field types)
- Side panel detail view (Twenty-style)
- Kanban pipeline board with drag-drop
- Data model settings: objects, fields, relations editor
- Visual field type picker grid
- Relation editor with preview diagram
- Workflow editor using DuraDX builder (React Flow + 13 node types)
- Global search (Cmd+K) across all entities
- Table filters, sort, column drag-reorder, footer aggregations
- Settings layout with sidebar navigation
- Dark/light theme toggle (CSS custom properties)
- EN/VI language switch (i18n with JSON dictionaries)
- Breadcrumb navigation

**Infrastructure**
- Go backend: 35 files, 352KB
- React frontend: 30 files, Vite build
- PostgreSQL 14+ with pgx driver
- Zero external CSS frameworks (single index.css)
- DuraDX workflow builder integration
