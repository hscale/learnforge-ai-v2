# Lessons Learned — BPMS Modules (2026-03-31)

## Patterns to Repeat

1. **Parallel agent deployment**: 8 module manifests created simultaneously — massive time savings
2. **Seed data module-check pattern**: `check_module_installed()` before seeding prevents errors
3. **Cross-module graceful skip**: Query existing metadata before failing on missing targets
4. **Per-cell edit icon**: Eliminates click conflicts between edit and row selection
5. **camelToSnakeKey for i18n**: Maps metadata field names to translation keys automatically

## Mistakes to Avoid

1. **Field name `position` is reserved**: System adds a `position` column to all tables — never use it as a field name in manifests
2. **`singular.capitalize()` lowercases everything**: Use `s[0].upper() + s[1:]` for camelCase preservation
3. **`import * as Icons`**: Imports ALL 5000 icons (3.3MB bundle) — always import selectively
4. **DB not actually dropped**: `DROP DATABASE` fails silently when connections exist — must `pg_terminate_backend` first
5. **i18n key naming must match metadata**: `module_projects` ≠ `module_project` — always derive keys from the actual moduleName
6. **registry.Install() is not transactional**: Partial failures leave orphaned metadata — the duplicate check only looks at module_installation table

## Architecture Insights

1. The metadata-driven approach means 8 modules = 0 Go code per module (only JSON manifests)
2. Core Member entity is the highest-leverage change — fixes ~15+ raw UUIDs across ALL modules
3. Cross-module relations use the same graceful-skip pattern as customer links — one pattern, universal applicability
4. Dynamic sidebar from metadata eliminates the need to update frontend code when modules are installed
