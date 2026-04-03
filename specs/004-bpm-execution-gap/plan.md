# Implementation Plan: BPM Execution Gap

**Branch**: `004-bpm-execution-gap` | **Date**: 2026-04-03 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/004-bpm-execution-gap/spec.md`

## Summary

Transform BPMS from a metadata-driven CRUD platform into a real process management system by: (1) building a workflow execution engine that interprets DuraDX workflow definitions and runs them when triggers fire, (2) adding a unified task inbox with approval UI, (3) enabling kanban drag-drop, and (4) adding process-aware navigation with real-time badge counts via SSE.

## Technical Context

**Language/Version**: Go 1.25 (backend), TypeScript + React 18 (frontend)
**Primary Dependencies**: Chi v5, pgx v5, Apollo Client, @dnd-kit/core (new), @xyflow/react (existing)
**Storage**: PostgreSQL 14+ with multi-tenant `metadata` schema — 4 new tables
**Testing**: `backend/e2e_test.py` (backend), `npx vite build` (frontend), manual browser verification
**Target Platform**: Web (macOS/Linux server, all modern browsers)
**Project Type**: Web application (Go API + React SPA)
**Performance Goals**: <200ms p95 for inbox queries, <100ms for task count badge, optimistic UI for kanban drag
**Constraints**: No external job queue (use Go goroutines), no WebSocket (use existing SSE), metadata-driven only (no hardcoded entities)
**Scale/Scope**: ~100 concurrent users, ~1000 workflow executions/day, 4 new DB tables, ~15 new/modified files

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Metadata-Driven Architecture | PASS | Workflow execution reads definitions from metadata. No hardcoded entities. Task inbox uses generic `task_assignment` table. |
| II. Security & Data Safety | PASS | All new queries use pgx parameterized queries. GraphQL mutations validate via JWT. No inline interpolation. |
| III. Code Quality | PASS | New engine follows existing patterns (event bus subscriber, pgx queries). No speculative abstractions — build exactly what's needed. |
| IV. Testing Standards | PASS | E2E test for workflow execution flow. Frontend build gate. Manual browser verification in both themes. |
| V. User Experience Consistency | PASS | Inbox page reuses RecordListPage patterns (table, filter, sort). Approval banner uses CSS variables. Dark mode support. i18n keys for all strings. |
| VI. Performance Requirements | PASS | Inbox query indexed on (workspace_id, assignee_id, status). Badge count is single aggregate query. Kanban drag uses optimistic updates. |

**Post-Phase 1 Re-check**: All gates still pass. New tables have proper indexes. No sequential scans on large tables. Frontend bundle increase from @dnd-kit is ~15KB gzipped (well within 500KB budget).

## Project Structure

### Documentation (this feature)

```text
specs/004-bpm-execution-gap/
├── plan.md              # This file
├── spec.md              # Feature specification
├── research.md          # Phase 0: technical decisions
├── data-model.md        # Phase 1: 4 new tables + indexes
├── quickstart.md        # Phase 1: dev setup + verification
├── contracts/
│   └── graphql-api.md   # Phase 1: queries, mutations, SSE events
└── tasks.md             # Phase 2: implementation tasks (via /speckit.tasks)
```

### Source Code (repository root)

```text
backend/
├── internal/
│   ├── engine/
│   │   └── workflow/           # NEW: workflow execution engine
│   │       ├── executor.go     # DAG interpreter, node dispatch
│   │       ├── actions.go      # Action registry (createRecord, updateRecord, etc.)
│   │       ├── context.go      # Workflow context (variables, template resolution)
│   │       ├── sla_monitor.go  # Background timeout checker
│   │       └── executor_test.go
│   ├── graphql/
│   │   ├── execution_resolver.go  # NEW: workflow execution + inbox queries/mutations
│   │   └── handler.go             # MODIFIED: register new resolvers
│   └── migration/
│       └── migrations/
│           └── 007_workflow_execution.sql  # NEW: 4 tables
├── cmd/api/
│   └── main.go                 # MODIFIED: wire workflow executor + SLA monitor

app/
├── src/
│   ├── pages/
│   │   ├── InboxPage.tsx           # NEW: task inbox
│   │   └── RecordDetailPage.tsx    # MODIFIED: approval banner
│   ├── components/
│   │   ├── KanbanBoard.tsx         # MODIFIED: drag-drop support
│   │   ├── ApprovalBanner.tsx      # NEW: approve/reject UI
│   │   ├── Layout.tsx              # MODIFIED: inbox badge in sidebar
│   │   └── ProcessBadge.tsx        # NEW: workflow state indicator
│   ├── hooks/
│   │   ├── useEventStream.ts       # NEW: SSE listener
│   │   └── useInboxCount.ts        # NEW: badge count
│   └── App.tsx                     # MODIFIED: /inbox route
├── package.json                    # MODIFIED: add @dnd-kit
```

**Structure Decision**: Extends existing Go backend + React frontend structure. New workflow engine follows the same pattern as existing engines (`engine/event/`, `engine/process/`, `engine/automation/`). Frontend follows existing page/component/hook patterns.

## Complexity Tracking

> No constitution violations. All patterns follow existing conventions.

| Decision | Why | Simpler Alternative Rejected Because |
|----------|-----|-------------------------------------|
| Separate workflow executor (not extending automation engine) | Automation is flat rules; workflows are DAGs with pause/resume | Extending automation would conflate two different execution models |
| task_assignment table (not virtual inbox) | Need efficient badge counts and cross-module queries | Virtual inbox requires N+1 queries per module, can't sort/filter across sources |
| @dnd-kit (not HTML5 native drag) | Need animated transitions, mobile support, accessibility | HTML5 drag API has poor mobile support and no animation primitives |
