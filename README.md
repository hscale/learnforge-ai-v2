# BPMS - Business Process Management System

A metadata-driven business process management platform. Entities, processes, automations, and views are all defined as metadata and interpreted at runtime — zero code changes to add new object types.

## Quick Start

```bash
# Required environment variables
export DATABASE_URL="postgres://user:pass@localhost:5432/bpms"
export JWT_SECRET="your-secret-key"

# Build and run
cd backend
go build -o bpms ./cmd/api
./bpms
```

The API starts on port `8080` (override with `PORT` env var).

## Architecture

```
API Layer         POST /graphql, POST /metadata, GET /events (SSE)
                  Dynamic GraphQL — schema generated from metadata
──────────────────────────────────────────────────────────────────
Module Layer      CRM │ HRM │ Project │ Custom...
                  JSON manifests → metadata inserts → real DB tables
──────────────────────────────────────────────────────────────────
Core Engines      Entity    │ Process   │ Event  │ Automation │ View
                  Engine      Engine      Bus      Engine       Engine
──────────────────────────────────────────────────────────────────
Infrastructure    PostgreSQL (multi-tenant schemas per workspace)
```

### Core Concepts

- **Entity Engine** — Metadata-driven CRUD. No hardcoded structs. Field definitions in `metadata.field_metadata` drive `ObjectConfig` at runtime, cached per `workspace:object:version`.
- **Module System** — Modules (CRM, HRM, etc.) are JSON manifests. `registry.Install()` inserts metadata + creates real typed DB tables + FK constraints.
- **Process Engine** — State machine execution. Define states and transitions in metadata. Start/Transition/Cancel/GetHistory APIs.
- **Automation Engine** — Event-driven rules. Subscribe to entity events, evaluate conditions, execute actions (UpdateField, CreateRecord, SendWebhook).
- **Event Bus** — Sync hooks (can veto) + async subscribers + `pg_notify` for SSE delivery.
- **View Engine** — Saved views with field ordering, visibility, filters, and sorts from `metadata.view` tables.
- **Schema Generator** — Generates GraphQL SDL from entity metadata per workspace. Cached per metadata version.

### Multi-Tenancy

Each workspace gets its own PostgreSQL schema (`workspace_<id>`). Entity tables live in the workspace schema. Metadata lives in the shared `metadata` schema, scoped by `workspace_id`.

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/graphql` | Optional | GraphQL endpoint (auth ops are public, entity ops require JWT) |
| GET | `/graphql` | No | GraphQL Playground UI |
| GET | `/graphql/schema` | JWT | Dynamic GraphQL SDL for the workspace |
| POST | `/metadata` | JWT | Object/field/view metadata CRUD |
| GET | `/events` | JWT | SSE realtime event stream |
| GET | `/healthz` | No | Health check |
| GET | `/api` | No | API info |

## GraphQL Operations

### Auth (public)

```graphql
mutation { signUp(input: { email: "...", password: "...", firstName: "..." }) { loginToken { token } } }
mutation { getLoginTokenFromCredentials(email: "...", password: "...") { loginToken { token } } }
mutation { getAccessTokensFromLoginToken(loginToken: "...") { tokens { accessToken { token } } } }
mutation { renewToken(appToken: "...") { tokens { accessToken { token } } } }
query { currentUser { id email firstName } }
query { currentWorkspace { id displayName } }
query { clientConfig { authProviders { password } } }
```

### Entity CRUD (dynamic, requires JWT)

Operations are resolved dynamically from metadata. For any entity (person, company, invoice, etc.):

```graphql
query { findManyPeople(filter: { city: { eq: "NYC" } }, first: 10) { edges { node { id nameFirstName } } } }
query { findOnePerson(filter: { id: { eq: "..." } }) { id nameFirstName companyId } }
mutation { createPerson(data: { nameFirstName: "Jane", nameLastName: "Doe" }) { id } }
mutation { updatePerson(id: "...", data: { city: "SF" }) { id city } }
mutation { deletePerson(id: "...") { id } }
mutation { restorePerson(id: "...") { id } }
mutation { destroyPerson(id: "...") { id } }
```

### Process (requires JWT)

```graphql
mutation { startProcess(workspaceId: "...", processDefinitionId: "...", recordId: "...") { id currentStateName } }
mutation { transitionProcess(instanceId: "...", transitionName: "advance") { id currentStateName } }
query { processInstance(id: "...") { id currentStateName startedAt completedAt } }
query { processHistory(instanceId: "...") { fromState toState transitionedAt } }
```

### Metadata (/metadata endpoint)

```graphql
query { objects { edges { node { id nameSingular fields { edges { node { name type } } } } } } }
mutation { createOneObject(input: { nameSingular: "invoice", namePlural: "invoices", labelSingular: "Invoice", labelPlural: "Invoices" }) { id } }
mutation { createOneField(input: { objectMetadataId: "...", name: "amount", label: "Amount", type: "CURRENCY" }) { id } }
mutation { createOneView(input: { objectMetadataId: "...", name: "All Invoices", type: "table" }) { id } }
```

Creating an object via `/metadata` automatically creates a real DB table. Creating a field adds a column. The entity is immediately queryable at `/graphql`.

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | — | PostgreSQL connection string |
| `JWT_SECRET` | Yes | — | Secret for JWT signing |
| `PORT` | No | `8080` | HTTP server port |
| `DB_MAX_CONNS` | No | `25` | Max database connections |
| `DB_MIN_CONNS` | No | `5` | Min database connections |
| `JWT_ACCESS_TOKEN_EXPIRY_MIN` | No | `30` | Access token expiry (minutes) |
| `JWT_REFRESH_TOKEN_EXPIRY_DAYS` | No | `90` | Refresh token expiry (days) |
| `JWT_LOGIN_TOKEN_EXPIRY_MIN` | No | `10` | Login token expiry (minutes) |

## Field Types

| Metadata Type | PostgreSQL Type | GraphQL Type |
|---------------|-----------------|--------------|
| TEXT | TEXT | String |
| NUMBER | FLOAT8 | Float |
| BOOLEAN | BOOLEAN | Boolean |
| DATE_TIME | TIMESTAMPTZ | DateTime |
| UUID | UUID | UUID |
| RELATION | UUID + FK | UUID |
| CURRENCY | NUMERIC(15,2) | BigFloat |
| JSON | JSONB | JSON |
| EMAIL | TEXT | String |
| PHONE | TEXT | String |
| LINK | TEXT | String |
| SELECT | TEXT | String |
| MULTI_SELECT | JSONB | JSON |
| INTEGER | INT | Int |
| RATING | FLOAT8 | Float |
| PERCENT | FLOAT8 | Float |

## Database Schema

```
public
  schema_migrations          — migration tracking

core
  user                       — authenticated users
  workspace                  — multi-tenant workspaces
  user_workspace             — workspace memberships
  app_token                  — stored tokens

metadata
  object_metadata            — entity definitions
  field_metadata             — field definitions
  relation_metadata          — entity relationships
  index_metadata             — database indexes
  view / view_field / view_filter / view_sort
  process_definition / process_state / process_transition / transition_action
  process_instance / process_history
  automation_rule / automation_action
  module_installation        — installed modules

workspace_<id>
  <entity tables>            — created dynamically by module installer or metadata API
  attachment / favorite / note_target / task_target
```

## Project Structure

```
backend/
  cmd/api/main.go                          Entry point
  internal/
    auth/token.go                          JWT service
    config/                                Environment config
    core/
      models/models.go                     All domain types
      repository/generic.go                Dynamic CRUD (any entity)
      service/auth_service.go              Auth + signup + module install
    engine/
      entity/
        config_builder.go                  Metadata → ObjectConfig (cached)
        table_manager.go                   DDL: CREATE/ALTER/DROP tables
        engine.go                          CRUD dispatcher + events
        relation_resolver.go               Nested entity resolution
      event/
        bus.go                             Sync hooks + async + pg_notify
        types.go                           Event type definitions
      process/
        definition.go                      Process/State/Transition types
        engine.go                          State machine execution
      automation/
        engine.go                          Rule evaluation
        actions.go                         Built-in action executors
        condition.go                       Field comparison evaluator
      view/
        engine.go                          View resolution + CRUD
    graphql/
      handler.go                           Two-phase routing (auth + dynamic entity)
      auth_resolver.go                     Auth resolvers
      entity_resolver.go                   Generic entity resolvers
      process_resolver.go                  Process API resolvers
      schema_generator.go                  Dynamic SDL from metadata
      metadata_handler.go                  /metadata endpoint (object/field/view CRUD)
      middleware/workspace.go              Workspace schema resolution
      scalars/                             GraphQL scalar types
      schema/                              Static .graphqls files
    metadata/service.go                    Object/field CRUD + DDL triggers
    migration/
      migrator.go                          Migration runner
      migrations/                          SQL migration files
    module/
      manifest.go                          Module manifest types
      loader.go                            Embedded JSON loader
      registry.go                          Module installer
      modules/crm/manifest.json            CRM module definition
    realtime/handler.go                    SSE via pg_notify
```
