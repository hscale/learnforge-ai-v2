# Lessons Learned — BPMS Initial Build (2026-03-30)

## Architecture
- **Metadata-first pays off**: Zero hardcoded entity structs means any object can be created at runtime via API. The GenericRepo + ConfigBuilder pattern works.
- **Real typed tables > JSONB blobs**: Using `table_manager.CreateTable()` with proper column types gives indexes, FKs, constraints. Worth the DDL complexity.
- **pgx.Identifier.Sanitize()**: Critical for dynamic DDL. Never interpolate user input into SQL.

## Backend Bugs Found
- **UUID serialization**: pgx scans UUIDs as `[16]byte` which JSON serializes as byte array. Fix: convert to `uuid.UUID(v).String()` in scanRows.
- **Nil map panic**: `CreateOne` with nil data map causes panic. Always guard: `if data == nil { return error }`.
- **FK constraint on relations**: Module installer used random UUID for `target_field_metadata_id`. Fix: insert system "id" field metadata for each object, reference that.
- **recordUUID helper**: After UUID→string fix, `record["id"].(uuid.UUID)` panics. Need `recordUUID()` that handles both types.

## Frontend Patterns
- **GraphQL variables only**: The Go handler reads `req.Variables`, not inline query args. Frontend MUST use `$variable` syntax with matching key names in `variables: {}`.
- **Response wraps in singular**: `data.company.edges[].node` not `data.companies`. Easy to get wrong.
- **Field names mismatch**: Metadata stores camelCase (`nameFirstName`), DB returns snake_case (`name_first_name`). ConfigBuilder must map both directions.
- **CSS custom properties for theming**: Put ALL colors in `:root` vars. Never use hardcoded hex in inline styles — they break dark mode.
- **Type-aware cells work great**: EditableCell rendering per field type (SELECT→tags, BOOLEAN→checkbox, CURRENCY→$, DATE→picker, LINK→clickable) is a big UX win.

## Twenty CRM Reference
- **Side panel > separate page**: Record detail as a right panel alongside the table is much better UX than navigating away.
- **Light theme is modern**: Dark navy sidebar is dated. Light gray (#fafafa) sidebar with subtle borders matches current design trends.
- **Settings needs its own layout**: A sidebar with Profile/General/DataModel/Members sections, not just nested routes.
- **Relations are first-class**: Show relations separately from fields, with type badges (Has many / Belongs to one).

## DuraDX Integration
- **Vite alias trick**: DuraDX source lives outside app/ node_modules. Must alias `react`, `zustand`, `@xyflow/react` to resolve from our node_modules.
- **ReactFlowProvider required**: BuilderCanvas needs to be wrapped in `<ReactFlowProvider>`.
- **`.dark` class**: DuraDX has built-in dark theme via `.dark` CSS class. Just toggle it when our theme changes.

## Process
- **Start with API tests**: The Python E2E test script (30 tests) caught all backend bugs before building the frontend.
- **Build lightweight, iterate**: The custom 12-file React app was faster to build and iterate than trying to adapt Twenty's 4773-file codebase.
- **Agent-browser for visual QA**: Using agent-browser screenshots at each step caught UX issues immediately.
