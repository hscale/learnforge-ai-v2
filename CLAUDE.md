# BPMS — Claude Code Instructions

## Project Overview

Metadata-driven Business Process Management System. Go backend + React frontend. Inspired by Twenty CRM but built from scratch with a modular engine architecture.

**No hardcoded entities.** All objects, fields, relations, processes, and automations are defined as metadata and interpreted at runtime.

---

## Stack

| Layer | Tech | Location |
|-------|------|----------|
| Backend | Go 1.25, Chi v5, pgx v5, JWT | `backend/` |
| Frontend | React 18, Vite, Apollo Client, Tabler Icons | `app/` |
| Database | PostgreSQL 14+ (multi-tenant schemas) | — |
| Workflow Builder | @duradx/workflow-builder-react (available) | `../duradx/packages/workflow-builder-react/` |

---

## Running Locally

```bash
# Backend (port 9090)
cd backend
export DATABASE_URL="postgres://$(whoami)@localhost:5432/bpms?sslmode=disable"
export JWT_SECRET="bpms-dev-secret-key"
export PORT=9090
go run ./cmd/api

# Frontend (port 3001)
cd app
VITE_API_URL=http://localhost:9090 npx vite --port 3001

# Twenty comparison (Docker, port 3000 via Colima)
cd ../twenty/packages/twenty-docker
docker-compose up -d
# Access at http://192.168.64.2:3000
```

**Test credentials:** `demo@bpms.dev` / `Demo1234!`

---

## Architecture

```
backend/
  cmd/api/main.go                     Entry point — wires all engines
  internal/
    auth/token.go                     JWT (access/refresh/login tokens)
    config/                           Env-based config
    core/
      models/models.go                Domain types (no CRM structs — all metadata-driven)
      repository/generic.go           Dynamic CRUD — builds SQL from ObjectConfig
      service/auth_service.go         Signup, login, token exchange, module install
    engine/
      entity/                         Entity engine (config_builder, table_manager, engine)
      event/                          Event bus (sync hooks, async subscribers, pg_notify)
      process/                        State machine (Start, Transition, Cancel, GetHistory)
      automation/                     Rule engine (conditions + actions on entity events)
      view/                           View engine (saved views with filters/sorts)
    graphql/
      handler.go                      Two-phase routing: static auth + dynamic entity
      auth_resolver.go                12 auth resolvers
      entity_resolver.go              Generic CRUD resolvers
      process_resolver.go             Process API resolvers
      schema_generator.go             Dynamic SDL from metadata (cached per version)
      metadata_handler.go             /metadata endpoint — object/field/view CRUD + DDL
    metadata/service.go               Object/field CRUD → triggers DDL (CreateTable, AddColumn)
    migration/                        5 SQL migrations (core, metadata, process, automation, module)
    module/                           Module system (manifest.json → install → real DB tables)
      modules/crm/manifest.json       CRM: 5 objects, 38 fields, 3 relations
    realtime/handler.go               SSE via pg_notify

app/
  src/
    main.tsx                          Apollo + Router + Auth providers
    App.tsx                           Routes (login, signup, crm, objects, settings, workflows)
    graphql/client.ts                 Two Apollo clients: /graphql + /metadata
    hooks/useAuth.tsx                 Auth context (login, signup, logout, token storage)
    pages/
      LoginPage.tsx, SignupPage.tsx    Auth forms
      CrmDashboard.tsx                Object cards with Tabler icons
      RecordListPage.tsx              Dynamic table with inline edit, filter, sort, kanban, side panel
      RecordDetailPage.tsx            Two-column layout with relations
      DataModelPage.tsx               Object list (Settings > Data Model)
      DataModelDetailPage.tsx         Fields, relations, settings for an object
      WorkflowListPage.tsx            Workflow list
      WorkflowEditorPage.tsx          Workflow step builder
    components/
      Layout.tsx                      Light sidebar + thin topbar + breadcrumb
      SidePanel.tsx                   Record detail side panel (Twenty-style)
      EditableCell.tsx                Type-aware inline cell editor (16 field types)
      FilterBar.tsx                   Filter/sort controls
      KanbanBoard.tsx                 Pipeline board with drag-drop
      CommandPalette.tsx              Global search (Cmd+K)
      RecordForm.tsx                  Reusable field form
      RelatedRecords.tsx              Related entity cards
      ActivityTimeline.tsx            Timeline placeholder
      FieldTypePicker.tsx             Visual type grid (like Twenty's field type selector)
      RelationEditor.tsx              Relation config with visual preview
      SettingsLayout.tsx              Settings sidebar wrapper
    utils/strings.ts                  snakeToLabel, pluralToSingular
```

---

## Key Conventions

### Backend
- **No hardcoded entity structs.** All CRUD goes through `GenericRepo` with runtime `ObjectConfig` from metadata.
- **SQL injection safety:** All dynamic DDL uses `pgx.Identifier.Sanitize()`.
- **GraphQL variables only.** The handler reads `req.Variables`, not inline query args. Frontend must use `$variable` syntax.
- **Response shape:** Lists return `data.{singular}.edges[].node` + `totalCount`. FindOne returns `data.{singular}`.
- **Field names:** Metadata stores camelCase (`nameFirstName`), DB columns are snake_case (`name_first_name`).
- **Auth flow:** Two-step — `getLoginTokenFromCredentials` → `getAccessTokensFromLoginToken`. Tokens stored as Bearer in Authorization header.
- **Event bus:** Mutations emit events → automation engine evaluates rules → pg_notify for SSE.

### Frontend
- **Two Apollo clients:** `client` for `/graphql` (record CRUD), `metaClient` for `/metadata` (object/field CRUD).
- **Type-aware cells:** `EditableCell` renders differently per field type (TEXT, EMAIL, SELECT, BOOLEAN, CURRENCY, DATE_TIME, LINK, etc.).
- **Single-click to edit** cells. Row background click opens side panel.
- **Column drag-drop** reorder via HTML5 Drag API.
- **Light theme** matching Twenty CRM: white content, #fafafa sidebar, #f0f0f0 borders, 13px body, Inter font.
- **All styles in `index.css`** — no CSS-in-JS or Tailwind. Uses CSS custom properties from `:root`.

### Multi-Tenancy
- Each workspace gets its own PostgreSQL schema (`workspace_<id>`).
- Entity tables live in workspace schema. Created by module installer or metadata API.
- Metadata lives in shared `metadata` schema, scoped by `workspace_id`.

---

## API Endpoints

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| POST | `/graphql` | Optional | Entity CRUD + auth + process operations |
| POST | `/metadata` | JWT | Object/field/view metadata CRUD |
| GET | `/graphql/schema` | JWT | Dynamic GraphQL SDL per workspace |
| GET | `/events` | JWT | SSE realtime stream |
| GET | `/graphql` | No | GraphQL Playground UI |
| GET | `/healthz` | No | Health check |

---

## Field Types

TEXT, NUMBER, BOOLEAN, DATE_TIME, UUID, RELATION, CURRENCY, JSON, EMAIL, PHONE, LINK, SELECT, MULTI_SELECT, INTEGER, RATING, PERCENT

---

## Module System

Modules are JSON manifests (`module/modules/crm/manifest.json`). `registry.Install()` does:
1. Insert `object_metadata` + `field_metadata` per object
2. `table_manager.CreateTable()` — real DDL with typed columns
3. `table_manager.AddForeignKey()` for relations
4. Create utility tables (attachment, favorite, note_target, task_target)
5. Record in `module_installation`, bump `metadata_version`

CRM module ships with: Person (11 fields), Company (15 fields), Opportunity (8 fields), Task (6 fields), Note (3 fields), 3 relations.

---

## DuraDX Integration

DuraDX workflow builder is available at `../duradx/packages/workflow-builder-react/`:
- Pre-built React canvas with 13 node types
- Install: `npm install ../duradx/packages/workflow-builder-react @xyflow/react zustand`
- Exports: `BuilderCanvas`, `NodePalette`, `PropertyPanel`, `BuilderToolbar`
- Currently using a self-contained workflow editor. Can upgrade to DuraDX builder for full drag-drop canvas.

---

## Twenty CRM (Reference)

Running via Docker at `http://192.168.64.2:3000` for UI comparison.
- Login: `demo@twenty.dev` / `Demo1234!`
- Docker: `cd ../twenty/packages/twenty-docker && docker-compose up -d`
- Requires Colima with `--network-address` flag for macOS access.

---

## Testing

```bash
# Backend API tests (30 tests)
python3 backend/e2e_test.py  # or the inline test script

# Frontend build
cd app && npx vite build

# E2E browser tests
agent-browser --session bpms open http://localhost:3001
```

---

## Common Tasks

### Add a new CRM field
```bash
# Via metadata API
curl -X POST http://localhost:9090/metadata -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation($input:CreateFieldInput!){createOneField(input:$input){id}}","variables":{"input":{"objectMetadataId":"...","name":"revenue","label":"Revenue","type":"CURRENCY"}}}'
```
This creates the field metadata AND adds the column to the DB table.

### Create a custom object
Use the frontend: Settings > Data Model > "+ Add object". Or via API:
```bash
curl -X POST http://localhost:9090/metadata -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation($input:CreateObjectInput!){createOneObject(input:$input){id}}","variables":{"input":{"nameSingular":"invoice","namePlural":"invoices","labelSingular":"Invoice","labelPlural":"Invoices"}}}'
```
This creates the metadata AND the real DB table. Immediately queryable at `/graphql`.
