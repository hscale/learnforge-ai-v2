# Changelog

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
