# Lessons Learned: BPMS Production Ready (2026-04-03)

## What went well
- 4 parallel agents completed 6 user stories simultaneously — total ~8 min wall time for ~30 min of sequential work
- speckit pipeline (specify → plan → tasks → implement) kept scope clean across 31 tasks
- Existing event bus subscriber pattern made notification + audit services straightforward

## What to improve
- Multiple agents editing `execution_resolver.go` simultaneously caused file contention — agents had to re-read and retry edits. For files touched by multiple stories, assign to ONE agent or serialize
- Migration numbering collided: agents created 011, 012, 013 independently. Should pre-allocate migration numbers before parallel agents start
- Production deployment crashed due to: (1) pgcrypto extension not installed, (2) manually-created tables owned by postgres not bpms user. Always run migrations through the app, not manually via psql
- `gen_random_bytes()` requires pgcrypto extension on PostgreSQL — add `CREATE EXTENSION IF NOT EXISTS pgcrypto` to the first migration

## Key decisions
- RBAC v1 is simplified: viewer=read-only, member=no-delete, manager/admin=full. No owner-check on updates yet (future)
- Audit entries are fire-and-forget (async via event bus subscriber) — audit failures don't block mutations
- Notifications are in-app only — email/SMS out of scope
- Dashboard metrics are per-user (tasks, approvals) + workspace-level (workflows, executions)
- Condition branching skips untaken branch nodes via BFS descendant calculation
