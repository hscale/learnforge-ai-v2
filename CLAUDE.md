# BPMS — Claude Code Instructions

## Project Overview

Metadata-driven Business Process Management System. Go backend + React frontend. Inspired by Twenty CRM but built from scratch with a modular engine architecture.

**No hardcoded entities.** All objects, fields, relations, processes, and automations are defined as metadata and interpreted at runtime.

**B2B style** B2B style, svg icons, do not use emojies/icons(like 🗑️, ✅ etc..).

**Repository:** github.com/netadx1ai/isobpms (private)

---

## Stack

| Layer | Tech | Location |
|-------|------|----------|
| Backend | Go 1.25, Chi v5, pgx v5, JWT | `backend/` |
| Frontend | React 18, Vite, Apollo Client, Tabler Icons | `app/` |
| Database | PostgreSQL 14+ (multi-tenant schemas) | — |
| Workflow Builder | @duradx/workflow-builder-react | `../duradx/packages/workflow-builder-react/` |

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

# Seed mock data (300 records across 9 modules)
python3 backend/seed_data.py

# Twenty comparison (Docker, port 3000 via Colima)
cd ../twenty/packages/twenty-docker
docker-compose up -d
# Access at http://192.168.64.2:3000
```

**Test credentials:** `demo@bpms.dev` / `Demo1234!`

---

## Production Deployment

| Component | URL | Server |
|-----------|-----|--------|
| Frontend | https://app.isobpms.com | 135.181.46.209 (Hetzner ARM64) |
| API | https://app-api.isobpms.com | 135.181.46.209 (Hetzner ARM64) |
| Database | PostgreSQL 15 local | 135.181.46.209 |

**Server:** Debian 12 (aarch64), 8GB RAM, SSH via `operations/ssh-scripts/ssh-209.sh`
**SSL:** Cloudflare Flexible (Cloudflare terminates SSL, origin on port 80)

### Server Layout

```
/opt/apps/bpms/
  api/
    bpms-api          Go binary (linux/arm64)
    .env              DATABASE_URL, JWT_SECRET, PORT=9090
  frontend/           Vite build output (static files)
/var/bpms/storage/    File uploads
/var/log/bpms/        api.log, api-error.log
```

### Services

```bash
# systemd service
systemctl status bpms-api
systemctl restart bpms-api
journalctl -u bpms-api -f

# Nginx sites
/etc/nginx/sites-available/app.isobpms.com       # Frontend (static SPA)
/etc/nginx/sites-available/app-api.isobpms.com    # API proxy → :9090
```

### Deploy Commands

SSH credentials are in `../operations/ssh-scripts/ssh-209.sh` (outside repo). Extract password:
```bash
PASS=$(grep PASS= ../operations/ssh-scripts/ssh-209.sh | cut -d'"' -f2)
HOST="root@135.181.46.209"
```

**Frontend deploy:**
```bash
cd app
VITE_API_URL=https://app-api.isobpms.com npx vite build
tar czf /tmp/fe.tar.gz -C dist .
sshpass -p "$PASS" scp -o StrictHostKeyChecking=no /tmp/fe.tar.gz $HOST:/tmp/fe.tar.gz
sshpass -p "$PASS" ssh -o StrictHostKeyChecking=no $HOST "cd /opt/apps/bpms/frontend && rm -rf * && tar xzf /tmp/fe.tar.gz"
```

**Backend deploy:**
```bash
cd backend
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bpms-api-linux-arm64 ./cmd/api
# CRITICAL: must stop+kill+delete before SCP — "Text file busy" error otherwise
sshpass -p "$PASS" ssh -o StrictHostKeyChecking=no $HOST "systemctl stop bpms-api; systemctl reset-failed bpms-api; killall bpms-api 2>/dev/null; rm -f /opt/apps/bpms/api/bpms-api"
sshpass -p "$PASS" scp -o StrictHostKeyChecking=no bpms-api-linux-arm64 $HOST:/opt/apps/bpms/api/bpms-api
sshpass -p "$PASS" ssh -o StrictHostKeyChecking=no $HOST "chmod +x /opt/apps/bpms/api/bpms-api && systemctl start bpms-api"
```

**Seed data (run on server):**
```bash
sshpass -p "$PASS" scp -o StrictHostKeyChecking=no backend/seed_data.py $HOST:/tmp/
sshpass -p "$PASS" ssh -o StrictHostKeyChecking=no $HOST "python3 /tmp/seed_data.py"
```

### Database

```bash
# Connect
ssh root@135.181.46.209 "su - postgres -c 'psql -d bpms'"
# User: bpms / Bpms2026Prod!
# Migrations auto-run on API startup
```

---

## Marketing Website (isobpms.com)

EmDash CMS site (Astro 6 SSR + SQLite). Separate from the BPMS app.

| Component | URL | Server |
|-----------|-----|--------|
| Website | https://isobpms.com | 135.181.46.209 (port 4000) |

### Source

**Local source:** `website/templates/marketing/` — this is the production source, NOT `demos/simple/`.

- `src/layouts/Base.astro` — main layout with nav, footer, theme switcher
- `src/pages/contact.astro` — contact page (EN) + `vi/`, `ja/`, `ko/`, `fr/`, `zh/` variants
- `src/pages/pricing.astro` — pricing page + language variants
- `src/pages/index.astro` — homepage
- `data.db` — local copy of CMS content (sync from server before building)

### Server Layout

```
/opt/apps/isobpms-website/
  dist/                   Astro SSR build output (deploy this)
  data.db                 CMS content — NEVER overwrite on deploy
  data.db-shm, data.db-wal  SQLite WAL files
  node_modules/           Runtime deps (better-sqlite3, kysely)
  seed/seed.json          Schema + demo content definition
  uploads/                Media files
  public/                 Static assets (favicon, logo)
```

**CRITICAL:** `/opt/apps/bpms/website/` is an OLD location — do NOT use it. The systemd service runs from `/opt/apps/isobpms-website/`.

### Services

```bash
# systemd service
systemctl status isobpms-website
systemctl stop isobpms-website
systemctl start isobpms-website
journalctl -u isobpms-website -f

# Nginx
/etc/nginx/sites-available/isobpms.com    # Proxy → :4000
```

### Deploy Commands

**IMPORTANT:** Only deploy `dist/`. NEVER overwrite `data.db` — it contains all CMS content (185 blog posts, pages, etc.).

```bash
# 1. Sync data.db from server to local (before building, to match production content)
sshpass -p "$PASS" scp -o StrictHostKeyChecking=no $HOST:/opt/apps/isobpms-website/data.db website/templates/marketing/data.db

# 2. Build from marketing template
cd website/templates/marketing
pnpm build

# 3. Deploy only dist/
tar czf /tmp/website-dist.tar.gz -C dist .
sshpass -p "$PASS" scp -o StrictHostKeyChecking=no /tmp/website-dist.tar.gz $HOST:/tmp/website-dist.tar.gz
sshpass -p "$PASS" ssh -o StrictHostKeyChecking=no $HOST "systemctl stop isobpms-website; fuser -k 4000/tcp 2>/dev/null; sleep 3; rm -rf /opt/apps/isobpms-website/dist && mkdir -p /opt/apps/isobpms-website/dist && tar xzf /tmp/website-dist.tar.gz -C /opt/apps/isobpms-website/dist && systemctl start isobpms-website"
```

### Contact Info

- Email: `toi8x@netadx.ai`
- Phone: `0965 134 969` (`+84965134969`)
- Updated in: footer (Base.astro) + contact pages (6 languages)

---

## Brand Assets

`brand-assets/` contains official ISO BPMS brand identity, following the NetADX AI parent brand.

| Asset | Path | Notes |
|-------|------|-------|
| Config | `brand-assets/brand-config.json` | Machine-readable colors, typography, spacing |
| CSS | `brand-assets/bpms-brand.css` | CSS variables + utility classes |
| Logo (full) | `brand-assets/logo/bpms-logo-full.svg` | "ISO BPMS" navy+green with workflow mark |
| Logo (dark) | `brand-assets/logo/bpms-logo-dark.svg` | Monochrome navy for light backgrounds |
| Logo (white) | `brand-assets/logo/bpms-logo-white.svg` | White+green for dark backgrounds |
| Logo (square) | `brand-assets/logo/bpms-logo-square.svg` | Social media, app icons |
| Favicon | `brand-assets/logo/bpms-favicon.svg` | Also deployed to `app/public/favicon.svg` |
| Palette | `brand-assets/colors/bpms-color-palette.svg` | Visual swatch of all brand colors |

**Brand colors:** Navy `#132f5e`, Green `#7bc03b` (from NetADX AI), Accent Indigo `#4f46e5` (product-specific).

**Logo mark:** Four connected process nodes branching and converging — represents workflow orchestration. Used inline as SVG in sidebar (`Layout.tsx`) and login page (`LoginPage.tsx`).

**Frontend integration:** Favicon at `app/public/favicon.svg`, inline SVG logo in sidebar (`Layout.tsx`), login (`LoginPage.tsx`), and signup (`SignupPage.tsx`). PWA manifest at `app/public/manifest.json`. Dark theme uses brand indigo `#4f46e5` as `--primary`.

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
      metadata_handler.go             /metadata endpoint — object/field/view/workflow CRUD + DDL
      workflow_handler.go             Workflow CRUD + node type registry API
    metadata/service.go               Object/field CRUD → triggers DDL (CreateTable, AddColumn)
    workflow/service.go               Workflow definition CRUD + node type queries
    migration/                        6 SQL migrations (core, metadata, process, automation, module, workflow)
    module/                           Module system (manifest.json → install → real DB tables + workflow nodes)
      modules/crm/manifest.json       CRM: 5 objects, 38 fields, 3 relations, 2 triggers, 2 actions
    realtime/handler.go               SSE via pg_notify
  seed_data.py                        Mock data seeder (71 records via GraphQL API)

app/
  src/
    main.tsx                          Apollo + Router + ThemeProvider + LocaleProvider
    App.tsx                           Routes (login, signup, crm, objects, settings, workflows)
    graphql/client.ts                 Two Apollo clients: /graphql + /metadata
    hooks/
      useAuth.tsx                     Auth context (login, signup, logout, token storage)
      useTheme.tsx                    Dark/light theme toggle (CSS custom properties, localStorage)
      useLocale.tsx                   i18n EN/VI (JSON dictionaries, React context)
    i18n/
      en.json                         ~80 English translation keys
      vi.json                         ~80 Vietnamese translation keys
    pages/
      LoginPage.tsx, SignupPage.tsx    Auth forms
      CrmDashboard.tsx                Object cards with Tabler icons
      RecordListPage.tsx              Dynamic table with inline edit, filter, sort, kanban, side panel
      RecordDetailPage.tsx            Two-column layout with relations
      DataModelPage.tsx               Object list (Settings > Data Model)
      DataModelDetailPage.tsx         Fields, relations, settings for an object
      WorkflowListPage.tsx            Workflow list with status/trigger columns
      WorkflowEditorPage.tsx          DuraDX workflow builder + BPMS nodes (30+ node types)
    workflow/
      bpms-nodes.ts                   BPMS node type registry (triggers, actions, human) + dynamic loader
      bpms-editors.tsx                Metadata-aware property editors for BPMS nodes
      useWorkspaceObjects.ts          Hook: fetch objects/fields from metadata for editor dropdowns
    components/
      Layout.tsx                      Sidebar + topbar + breadcrumb + theme/locale toggle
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
- **Auth flow:** Two-step — `getLoginTokenFromCredentials` → `getAccessTokensFromLoginToken`. Access token in `tokens.accessToken.token`.
- **Event bus:** Mutations emit events → automation engine evaluates rules → pg_notify for SSE.

### Frontend
- **Two Apollo clients:** `client` for `/graphql` (record CRUD), `metaClient` for `/metadata` (object/field CRUD).
- **Type-aware cells:** `EditableCell` renders differently per field type (TEXT, EMAIL, SELECT, BOOLEAN, CURRENCY, DATE_TIME, LINK, etc.).
- **Single-click to edit** cells. Row background click opens side panel.
- **Column drag-drop** reorder via HTML5 Drag API.
- **Dark/light theme:** CSS custom properties in `:root` (light) and `[data-theme="dark"]` (dark). Toggle via `useTheme()` hook. All colors use semantic variables — never hardcode hex in inline styles.
- **i18n EN/VI:** `useLocale()` hook provides `t(key)` function. Dictionaries in `app/src/i18n/en.json` and `vi.json`.
- **All styles in `index.css`** — no CSS-in-JS or Tailwind. Uses CSS custom properties from `:root`.

### Theming — CSS Variables

All UI colors must use CSS variables. Available semantic variables:

| Variable | Purpose |
|----------|---------|
| `--bg`, `--bg-card`, `--bg-sidebar`, `--bg-topbar`, `--bg-input` | Backgrounds |
| `--text`, `--text-light`, `--text-heading`, `--text-sidebar` | Text colors |
| `--primary`, `--primary-hover`, `--primary-light` | Primary action |
| `--accent`, `--accent-hover`, `--accent-ring` | Interactive elements (links, checkboxes, focus rings) |
| `--danger`, `--danger-hover` | Destructive actions |
| `--border`, `--border-focus` | Borders |
| `--success-bg/text`, `--warning-bg/text`, `--error-bg/text/border` | Status badges |
| `--info-bg/text`, `--purple-bg/text`, `--neutral-bg/text` | Category badges |
| `--overlay` | Modal/command palette backdrops |
| `--text-on-primary` | White text on solid buttons |
| `--highlight-bg/border` | Inline add row highlight |
| `--kanban-amount`, `--kanban-company` | Kanban card accents |
| `--shadow`, `--shadow-lg` | Box shadows |

**Rule:** Never use hardcoded `#hex`, `rgb()`, or `rgba()` in inline styles or CSS class definitions. Always use `var(--name)`. The only exception is TYPE_COLORS and STAGE_COLORS maps which are intentional hue indicators for small colored text/dots.

### Multi-Tenancy
- Each workspace gets its own PostgreSQL schema (`workspace_<id>`).
- Entity tables live in workspace schema. Created by module installer or metadata API.
- Metadata lives in shared `metadata` schema, scoped by `workspace_id`.

---

## API Endpoints

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| POST | `/graphql` | Optional | Entity CRUD + auth + process operations |
| POST | `/metadata` | JWT | Object/field/view/workflow CRUD + node type registry |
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

## Seed Data

`backend/seed_data.py` creates 300 realistic mock records across all 9 modules via GraphQL API:
- **CRM:** 12 companies, 20 people, 16 opportunities, 15 tasks, 8 notes (71 records)
- **HRM:** 3 departments, 8 employees, 4 leave requests, 5 attendance, 3 payroll (23 records)
- **Project:** 3 projects, 5 phases, 6 milestones, 15 work packages, 10 time entries, 5 risks, 4 stakeholders, 3 change requests, 6 resources (57 records)
- **Finance:** 4 accounts, 6 invoices, 8 payments, 10 expenses, 2 budgets (30 records)
- **Inventory:** 5 suppliers, 2 warehouses, 8 products, 12 stock movements, 4 purchase orders (31 records)
- **Document:** 3 folders, 8 documents, 4 approvals, 3 templates (18 records)
- **Helpdesk:** 3 SLAs, 10 tickets, 5 KB articles, 6 feedback (24 records)
- **Procurement:** 5 vendors, 6 purchase requests, 4 contracts, 3 RFQs (18 records)
- **Marketing:** 4 campaigns, 10 leads, 3 email templates, 3 audiences, 8 conversions (28 records)

Run: `python3 backend/seed_data.py` (requires backend running on port 9090)

---

## DuraDX Integration

DuraDX workflow builder at `../duradx/packages/workflow-builder-react/`:
- Pre-built React canvas with 13 infrastructure node types
- Vite aliases in `app/vite.config.ts` resolve peer deps (react, zustand, @xyflow/react) from local node_modules
- Exports: `BuilderCanvas`, `NodePalette`, `PropertyPanel`, `BuilderToolbar`
- Extension API: `registerNodeTypes()`, `registerNodeCategories()`, `registerEditors()`
- Must wrap in `<ReactFlowProvider>`
- Dark theme: toggle `.dark` CSS class when app theme changes

---

## Workflow Builder Architecture

### Plugin Auto-Registration

Modules contribute workflow triggers and actions via their `manifest.json`. On module install, these are stored in `metadata.workflow_node_type`. The frontend fetches them at editor load time and registers dynamically with DuraDX.

```
Module Manifest → metadata.workflow_node_type → Frontend registerNodeTypes()
```

### BPMS Node Types (30+ total)

**Built-in Triggers** (7): `recordCreated`, `recordUpdated`, `recordDeleted`, `fieldChanged`, `stageChanged`, `scheduled`, `manual`

**Built-in Actions** (8): `createRecord`, `updateRecord`, `deleteRecord`, `sendEmail`, `sendNotification`, `createTask`, `addNote`, `assignOwner`

**Human-in-the-Loop** (2): `approval`, `manualTask`

**DuraDX Infrastructure** (13): `activity`, `httpCall`, `condition`, `parallel`, `loop`, `wait`, `signal`, `timer`, `childWorkflow`, `compensation`, `transform`, `validate`, `notify`

**CRM Module** (4): `crm.stageChanged`, `crm.newLead`, `crm.createFollowUp`, `crm.updateDealStage`

### Adding Module Triggers/Actions

Add `triggers` and `actions` arrays to the module's `manifest.json`:

```json
{
  "triggers": [{
    "type": "mymodule.eventName",
    "label": "Human Label",
    "description": "...",
    "icon": "M12 ...",
    "category": "trigger",
    "color": "amber",
    "colorHex": "#f59e0b",
    "configSchema": { "properties": { "field": { "type": "string" } } }
  }],
  "actions": [...]
}
```

On `registry.Install()`, these are auto-inserted into `metadata.workflow_node_type` and immediately available in the builder palette.

### Workflow Persistence

Workflows are stored in `metadata.workflow_definition` (replaces localStorage):
- Status lifecycle: `draft` → `active` → `paused` → `archived`
- `definition` column: serialized DuraDX builder state (nodes + edges as JSONB)
- `trigger_type` + `trigger_config`: which event starts the workflow
- CRUD via `/metadata` endpoint: `createWorkflow`, `updateWorkflow`, `deleteWorkflow`, `workflows`, `workflow`

### Property Editors

BPMS editors in `app/src/workflow/bpms-editors.tsx` are **metadata-aware**:
- Object picker dropdown (fetches from metadata API)
- Field picker filtered by selected object
- SELECT field options from metadata (e.g., pipeline stages)
- Template variable hints: `{{record.fieldName}}`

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

---

## Known Patterns & Gotchas

- **UUID serialization:** pgx scans UUIDs as `[16]byte`. `generic.go` converts via `uuid.UUID(v).String()` in scanRows.
- **Nil map panic:** Always guard `vars["data"]` — nil when frontend sends inline args instead of variables.
- **FK constraints:** Module installer inserts system "id" field metadata for each object to satisfy foreign key references.
- **RecordListPage state reset:** `useEffect` on `plural` param resets viewMode, filters, sort, columns when navigating between object types (prevents kanban state leaking to non-kanban objects).
- **DuraDX Vite aliases:** DuraDX source lives outside `app/` — must alias `react`, `zustand`, `@xyflow/react` in `vite.config.ts` to resolve from local node_modules.
- **Tag/badge colors in dark mode:** Use CSS variables (`--success-bg/text`, `--info-bg/text`, etc.) not hardcoded hex. The `tagColor()` function in EditableCell returns `{bg, text}` objects.

## Active Technologies
- Go 1.25 (backend), React 18 + TypeScript (frontend) + Chi v5, pgx v5, Apollo Client, Vite (001-bpms-modules)
- PostgreSQL 14+ with multi-tenant workspace schemas (001-bpms-modules)
- Go 1.25 (backend), TypeScript + React 18 (frontend) + Chi v5, pgx v5, Apollo Client, @dnd-kit/core (new), @xyflow/react (existing) (004-bpm-execution-gap)
- PostgreSQL 14+ with multi-tenant `metadata` schema — 4 new tables (004-bpm-execution-gap)
- Go 1.25 (backend), TypeScript + React 18 (frontend) + Chi v5, pgx v5, Apollo Client, Vite, Google Identity Services (GSI) (005-workspace-settings)
- PostgreSQL 14+ with multi-tenant workspace schemas (`core` schema for settings) (005-workspace-settings)
- Go 1.25 (backend), TypeScript + React 18 (frontend) + Chi v5, pgx v5, Apollo Client, Vite, @duradx/workflow-builder-reac (009-ai-core-metadata)
- PostgreSQL 14+ with multi-tenant schemas (core, metadata, workspace_<id>) (009-ai-core-metadata)
- Go 1.25 (backend), TypeScript + React 18 (frontend) + Chi v5, pgx v5, JWT (golang-jwt/v5), Vite, raw fetch (no Apollo for platform API) (053-platform-admin-dashboard)
- PostgreSQL 14+ — `core` schema for platform tables (user flag, platform_setting) (053-platform-admin-dashboard)
- TypeScript 5.x (React 18, Vite) + React 18, React Router, Apollo Client, @tabler/icons-react, existing useAIChat hook (054-ai-first-ux)
- N/A (frontend-only; session storage for chat state, dashboard metrics via GraphQL) (054-ai-first-ux)

## Recent Changes
- 001-bpms-modules: Added Go 1.25 (backend), React 18 + TypeScript (frontend) + Chi v5, pgx v5, Apollo Client, Vite
