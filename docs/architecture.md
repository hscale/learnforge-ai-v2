# BPMS Architecture

## Design Principles

1. **Metadata is the single source of truth** — Engines interpret metadata at runtime. No hardcoded entity structs.
2. **Real typed tables** — Each entity gets a real PostgreSQL table with proper columns, indexes, and foreign keys. Not JSONB blobs.
3. **Zero-code entity creation** — Create an object via the metadata API → table created instantly → immediately queryable via GraphQL.
4. **Module system** — CRM, HRM, Project, etc. are just JSON manifests that seed metadata and create tables.
5. **SQL injection safety** — All dynamic DDL uses `pgx.Identifier.Sanitize()`.

## Request Flow

```
Client → POST /graphql
  → handler.go: extractOperation(query)
  → Phase 1: Check authRoutes map → auth_resolver.go
  → Phase 2: Check process operations → process_resolver.go
  → Phase 3: parseEntityOp(op, pluralMap, singularSet)
     → Load object metadata for workspace (plural→singular mapping)
     → Extract (action, objectName) from operation name
     → entity_resolver.go → EntityEngine
       → ConfigBuilder: field_metadata → ObjectConfig (cached)
       → GenericRepo: dynamic SQL from ObjectConfig
       → EventBus: publish entity event
         → AutomationEngine: evaluate matching rules
         → pg_notify: SSE delivery
```

## Engine Details

### Entity Engine

```
ConfigBuilder
  input:  workspaceID, objectName, metadataVersion
  output: ObjectConfig { TableName, Fields[], AllColumns[] }
  cache:  sync.Map keyed by "wsID:objectName:version"
  source: SELECT name, type FROM metadata.field_metadata WHERE object_metadata_id = ?

TableManager
  CreateTable(schema, tableName, fields)  → CREATE TABLE with auto columns (id, position, timestamps, search_vector)
  AddColumn(schema, tableName, field)     → ALTER TABLE ADD COLUMN
  DropColumn(schema, tableName, column)   → ALTER TABLE DROP COLUMN
  AddForeignKey(schema, src, col, tgt)    → ALTER TABLE ADD CONSTRAINT ... FOREIGN KEY

Engine
  FindMany / FindOne / Create / Update / Delete / Destroy / Restore
  delegates to GenericRepo with runtime-built ObjectConfig
  emits events after successful mutations
```

### Module System

```
manifest.json
  {
    name, version, description, icon,
    objects: [{ nameSingular, namePlural, fields: [{ name, type, ... }] }],
    relations: [{ sourceObject, sourceField, targetObject }]
  }

registry.Install(ctx, workspaceID, schema, manifest)
  1. For each object:
     a. INSERT metadata.object_metadata
     b. INSERT metadata.field_metadata (per field)
     c. tableManager.CreateTable (real DDL)
  2. For each relation:
     a. INSERT metadata.relation_metadata
     b. tableManager.AddForeignKey
  3. Create base tables (attachment, favorite, note_target, task_target)
  4. INSERT metadata.module_installation
  5. Bump workspace.metadata_version
```

### Event Bus

```
Bus.Publish(ctx, event)
  Phase 1: Run sync hooks (can return error to veto)
  Phase 2: Dispatch to async subscribers (goroutines)
  Phase 3: pg_notify('bpms_events', JSON payload)

Event types:
  entity.created / entity.updated / entity.deleted / entity.restored / entity.field_changed
  process.started / process.transitioned / process.completed
```

### Process Engine

```
Definition: {states: [State], transitions: [Transition]}
State: {name, label, isInitial, isFinal}
Transition: {fromState, toState, name, condition}

Start(workspaceID, defID, recordID)
  → Find initial state → create process_instance

Transition(instanceID, transitionName)
  → Load instance + definition
  → Find valid transition from current state
  → Record history → update instance → emit event
  → If target state is final → mark completed
```

### Automation Engine

```
RegisterWithBus(bus)
  → Subscribe to all entity.* events

onEvent(ctx, event)
  → Load matching rules: WHERE trigger_event = ? AND trigger_object = ?
  → For each rule:
    → EvaluateCondition(rule.condition, event.data)
    → If true: execute each action

Condition evaluator (simple, CEL later):
  { "field": "stage", "operator": "eq", "value": "Won" }
  { "and": [cond1, cond2] }
  { "or": [cond1, cond2] }

Built-in actions:
  UPDATE_FIELD  — update a field on the triggering record
  CREATE_RECORD — create a record in a target object
  SEND_WEBHOOK  — HTTP callback (placeholder)
```

### Schema Generator

```
GenerateSDL(workspaceID, version)
  → Load all active objects + their fields
  → For each object, generate:
    - Type definition (fields from metadata)
    - Edge + Connection types
    - FilterInput, OrderByInput
    - CreateInput, UpdateInput
    - Query extension: findMany{Plural}, findOne{Singular}
    - Mutation extension: create/update/delete/destroy/restore
  → Cache per "wsID:version"
```

## Database Design

### Key Tables

| Table | Purpose | Key Columns |
|-------|---------|-------------|
| `metadata.object_metadata` | Entity definitions | workspace_id, name_singular, name_plural, module_name |
| `metadata.field_metadata` | Field definitions | object_metadata_id, name, type, module_name |
| `metadata.relation_metadata` | Entity relationships | source/target object + field IDs |
| `metadata.process_definition` | State machine definitions | object_metadata_id, state_field |
| `metadata.process_instance` | Active process instances | record_id, current_state_id |
| `metadata.automation_rule` | When-X-do-Y rules | trigger_event, trigger_object, condition |
| `metadata.module_installation` | Installed modules | workspace_id, module_name, module_version |
| `metadata.view` | Saved views | object_metadata_id, type (table/kanban/calendar) |

### Auto Columns

Every entity table created by TableManager gets:

| Column | Type | Purpose |
|--------|------|---------|
| id | UUID PK | Primary key (gen_random_uuid) |
| position | FLOAT | Manual ordering |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |
| deleted_at | TIMESTAMPTZ | Soft delete (NULL = active) |
| search_vector | TSVECTOR | Full-text search |

### Indexes (auto-created)

- `idx_{table}_deleted` — partial index on deleted_at WHERE NULL (speeds up active record queries)
- `idx_{table}_search` — GIN index on search_vector
- `idx_{table}_created` — DESC index on created_at

## Key Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Entity storage | Real typed tables | Indexes, FKs, constraints, query performance |
| GraphQL | Runtime SDL generation | Fully dynamic, no restart needed for new entities |
| Config cache | sync.Map per ws:obj:version | Metadata changes are rare; no Redis needed |
| Condition evaluator | Simple field comparisons | Avoid dependency bloat; CEL can be added later |
| SQL safety | pgx.Identifier.Sanitize() | Prevent injection in all dynamic DDL |
| Event delivery | pg_notify + SSE | Simple, no external message broker needed |
| Multi-tenancy | Schema per workspace | Full isolation, standard PostgreSQL |

## Migration Strategy

Migrations are embedded via `go:embed` and tracked in `public.schema_migrations`:

| Migration | Purpose |
|-----------|---------|
| 001_core_schema.sql | Users, workspaces, memberships, tokens |
| 002_metadata_schema.sql | Object/field/relation/view metadata, permissions |
| 003_process_tables.sql | Process definitions, states, transitions, instances, history |
| 004_automation_tables.sql | Automation rules and actions |
| 005_module_tables.sql | Module installations + module_name columns |

Workspace-specific tables are NOT created by migrations. They are created dynamically by:
- **Module installer** (on signup: CRM module → 5 entity tables + base tables)
- **Metadata API** (createOneObject → new table, createOneField → new column)

## Frontend Architecture

### Stack

React 18 + Vite + Apollo Client + Tabler Icons. No CSS framework — single `index.css` with CSS custom properties.

### Theming System

All colors defined as CSS variables in `:root` (light) and `[data-theme="dark"]` (dark). The `useTheme()` hook toggles `document.documentElement.dataset.theme` and persists to localStorage.

```
Semantic variable categories:
  --bg-*             Backgrounds (page, card, sidebar, topbar, input)
  --text-*           Text colors (body, light, heading, sidebar)
  --primary-*        Primary actions (button, hover, light bg)
  --accent-*         Interactive elements (links, checkboxes, focus rings)
  --danger-*         Destructive actions
  --border-*         Borders and focus rings
  --{status}-bg/text Badge colors (success, warning, error, info, purple, neutral)
  --overlay          Modal/command palette backdrops
  --text-on-primary  White text on solid buttons
  --highlight-*      Inline add row
  --kanban-*         Kanban card accent colors
  --shadow-*         Box shadows
```

**Rule:** Never hardcode hex/rgb in inline styles or CSS. Always use `var(--name)`.

### i18n

Simple JSON dictionaries (`en.json`, `vi.json`) with a React context. `useLocale()` provides `t(key)` function. ~80 translatable keys. No external i18n library.

### Component Architecture

```
Layout.tsx (sidebar + topbar + breadcrumb)
  ├── CommandPalette.tsx (Cmd+K global search)
  ├── RecordListPage.tsx
  │     ├── FilterBar.tsx (filter/sort chips)
  │     ├── EditableCell.tsx (16 field types, single-click edit)
  │     ├── KanbanBoard.tsx (drag-drop pipeline board)
  │     └── SidePanel.tsx (record detail, Twenty-style)
  ├── DataModelPage.tsx → DataModelDetailPage.tsx
  │     ├── FieldTypePicker.tsx (visual type grid)
  │     └── RelationEditor.tsx (config + preview diagram)
  ├── WorkflowListPage.tsx → WorkflowEditorPage.tsx
  │     └── DuraDX: BuilderCanvas + NodePalette + PropertyPanel
  └── SettingsLayout.tsx (settings sidebar wrapper)
```

### Data Flow

```
React Component
  → useQuery(gql`{ ${plural} { edges { node } } }`, { client })
  → Apollo Client POST /graphql (Bearer token)
  → Go handler: parseEntityOp → EntityResolver → EntityEngine → GenericRepo → SQL
  → Response: { data: { ${singular}: { edges: [{ node: {...} }], totalCount } } }
```

Two Apollo clients:
- `client` → `/graphql` (entity CRUD, auth, process operations)
- `metaClient` → `/metadata` (object/field/view metadata CRUD)

### RecordListPage State Management

State resets via `useEffect` on `plural` param change to prevent leaking across object types (e.g., kanban viewMode from Opportunities shouldn't persist to Notes).

### DuraDX Workflow Builder Integration

- Source at `../duradx/packages/workflow-builder-react/`
- Vite aliases in `app/vite.config.ts` resolve peer deps from local node_modules
- Wrapped in `<ReactFlowProvider>` (required by DuraDX)
- Dark theme via `.dark` CSS class toggle on wrapper div
- Workflow persistence via localStorage (future: backend API)

## Email Module

The Email module is the first BPMS module to combine metadata-driven storage with a native Go ingest service. Neither pure approach was acceptable: pure-metadata couldn't parse MIME, stream attachments, or resolve thread chains; pure-native would bypass the dynamic schema, break cross-module relations (Person/Company/Opportunity), and duplicate the CRUD/permissions stack. The hybrid design keeps all email rows in normal metadata tables (so they are queryable via GraphQL, filterable by views, editable in the generic record UI, and linkable from any object) while delegating MIME parsing, deduplication, threading, and channel I/O to a dedicated package.

### Inbound Pipeline

```
channels-gateway webhook
  → POST /webhooks/channel-message
  → publish ChannelMessageReceived event
  → mail.Ingester (subscribes on startup)
    → parse MIME headers + body + attachments
    → dedupe by RFC 5322 Message-ID (UNIQUE constraint, 23505 caught via errors.As)
    → resolve thread via References header chain (fall back to new thread)
    → write email_thread / email_message / email_attachment rows
    → persist attachment bytes under /var/bpms/storage/email/<workspace>/<message>/
    → AutoLinkSender: CRM Person by exact email → Company by exact domain
    → publish email.received event
```

### Outbound Pipeline

```
composer draft (metadata CRUD writes email_message row, status=draft)
  → POST /mail/send { messageId }
  → mail.Sender loads draft
    → resolve channel_instance via email_account.channelInstanceId
    → channel.Service.SendMessage (routes through channels-gateway /internal/send)
    → update email_message.status = sent (or failed with error)
    → publish email.sent event
```

### Workflow Integration

- **Triggers** — five node types (`email.received`, `email.sent`, `email.bounced`, `email.threadStarted`, `email.fromVip`) registered via manifest and auto-loaded into `metadata.workflow_node_type` on install.
- **Actions** — four node types (`email.reply`, `email.replyAll`, `email.forward`, `email.sendTemplate`) mapped to `SendChannelAction` by the workflow executor, so no new executor code is needed.
- **Starter workflows** — three pre-built examples (Notify on VIP sender, Auto-acknowledge support inbox, Convert unknown sender to lead) shipped as draft `workflow_definition` rows by the standard starter-workflow hook.

### Chatbot Integration

No new AI tool. The chatbot learns the email object schema and draft-reply flow via system prompt additions. A frontend `useMailThreadContext` hook plus an AIChatPanel `sendMessage` wrapper prepends a one-line context hint (current thread ID and subject) to user messages sent while viewing `/mail/:folder/:threadId`, so prompts like "summarize this" or "draft a reply" resolve to the active thread using existing metadata-query and record-update tools.
