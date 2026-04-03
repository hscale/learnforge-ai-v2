# Lessons Learned: BPM Execution Gap (2026-04-03)

## What went well
- Parallel agent execution for backend + frontend was very effective — kanban DnD (frontend) built simultaneously with workflow executor (backend)
- speckit pipeline (spec → plan → tasks → implement) kept the scope clear and prevented feature creep
- Constitution check caught potential issues early (performance budgets, CSS variable enforcement)
- Existing event bus + automation engine patterns made the workflow executor straightforward to build

## What to improve
- @dnd-kit `useDraggable` listeners consume pointer events, breaking onClick on wrapped elements. Always use `PointerSensor` with `activationConstraint: { distance: 8 }` and a `didDrag` ref to distinguish clicks from drags
- Apollo Client v4 exports `useQuery`/`useMutation` from `@apollo/client/react`, NOT from `@apollo/client` directly — this caused a build failure that needed manual fixing
- Migration numbering: always check existing migrations before naming a new one (007 was already taken by invitation_table)
- Seed workflows require the `/metadata` endpoint (not `/graphql`) — different auth and response format

## Key decisions
- Built separate workflow executor rather than extending automation engine — automation is flat rules, workflows are DAGs with pause/resume
- Used `task_assignment` table (not virtual inbox) — enables efficient badge counts and cross-module queries
- @dnd-kit over react-beautiful-dnd — modern, tree-shakeable, hooks-based, actively maintained
- SSE over WebSocket — existing `/events` endpoint already works, no new infrastructure needed
