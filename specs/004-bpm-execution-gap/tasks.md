# Tasks: BPM Execution Gap

**Input**: Design documents from `/specs/004-bpm-execution-gap/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/graphql-api.md, quickstart.md

**Tests**: Not explicitly requested. No test tasks included.

**Organization**: Tasks grouped by user story. Priority order from spec: US-4 (Kanban) → US-1 (Execution) → US-2 (Inbox) → US-3 (Approval) → US-5 (Indicators) → US-6 (Navigation).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US4)
- Exact file paths included in descriptions

---

## Phase 1: Setup

**Purpose**: Install dependencies and create project scaffolding

- [x] T001 Install @dnd-kit dependencies: `npm install @dnd-kit/core @dnd-kit/sortable @dnd-kit/utilities` in `app/`
- [x] T002 Create workflow engine package directory at `backend/internal/engine/workflow/`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Database migration and core engine types that ALL user stories depend on

**WARNING**: No user story work can begin until this phase is complete

- [x] T003 Create migration `backend/internal/migration/migrations/008_workflow_execution.sql` with 4 tables: `workflow_execution`, `workflow_node_state`, `workflow_human_task`, `task_assignment` per data-model.md
- [x] T004 Implement workflow context types and template resolver in `backend/internal/engine/workflow/context.go` — define `ExecutionContext` struct with record data, variables map, and `ResolveTemplate(tmpl string) string` that substitutes `{{record.fieldName}}` patterns
- [x] T005 [P] Implement workflow DAG parser in `backend/internal/engine/workflow/dag.go` — parse DuraDX definition JSON (nodes array + edges array) into adjacency list, find start node (trigger type), topological sort for execution order, handle condition branching
- [x] T006 [P] Implement action registry in `backend/internal/engine/workflow/actions.go` — define `ActionHandler` interface (`Execute(ctx, input, wfCtx) (output, error)`), register built-in actions: `createRecord`, `updateRecord`, `deleteRecord`, `sendNotification` (stub), `createTask`, `addNote`, `assignOwner`; each action uses `GenericRepo` for DB operations
- [x] T007 Add i18n keys for inbox, approvals, process badges to `app/src/i18n/en.json` and `app/src/i18n/vi.json` — keys: `inbox`, `myTasks`, `pendingApprovals`, `overdue`, `approve`, `reject`, `requestInfo`, `approvalPending`, `approvalApproved`, `approvalRejected`, `taskCompleted`, `undoStageChange`, `dragToMove`

**Checkpoint**: Migration runs on startup, engine types compile, i18n keys available

---

## Phase 3: User Story 4 — Kanban Drag-Drop (Priority: P1) MVP

**Goal**: Users can drag cards between kanban columns to change record stage

**Independent Test**: Open CRM → Opportunities in kanban view → drag a deal card to a different stage column → verify the stage field updates → verify undo toast appears

### Implementation

- [x] T008 [US4] Refactor `app/src/components/KanbanBoard.tsx` to wrap with `DndContext` from @dnd-kit/core — make each column a `useDroppable` zone, each card a `useDraggable` item; add `DragOverlay` for ghost card during drag; fire `onStageChange(recordId, newStage, oldStage)` callback on `onDragEnd`
- [x] T009 [US4] Add stage change mutation and optimistic update in `app/src/pages/RecordListPage.tsx` — handle `onStageChange` from KanbanBoard: execute `update${Cap}(id, data: { stage: newStage })` mutation with optimistic cache update; on error, revert card position and show error toast
- [x] T010 [US4] Add undo toast component in `app/src/components/KanbanBoard.tsx` — show toast with "Stage changed. Undo?" link for 5 seconds after drag; undo fires reverse mutation; use CSS variables for toast styling (`--bg-card`, `--text`, `--primary`, `--border`); support dark mode

**Checkpoint**: Kanban drag-drop works for any object with a stage field. Fully functional and independently testable.

---

## Phase 4: User Story 1 — Workflow Execution Engine (Priority: P2)

**Goal**: Active workflows execute automatically when their trigger event fires

**Independent Test**: Create workflow "On opportunity created → create task" → activate → create an opportunity → verify a task record is auto-created in the CRM tasks table

### Implementation

- [x] T011 [US1] Implement workflow executor core in `backend/internal/engine/workflow/executor.go` — `Executor` struct with `pool`, `eventBus`, `actionRegistry`, `repo` fields; `Execute(ctx, definitionID, triggerEvent)` method: load definition, parse DAG, create `workflow_execution` row (status=running), iterate nodes in topological order, for each node: create `workflow_node_state` (pending→running), resolve config templates from context, dispatch to action registry, record output, update state (completed/failed); on human node: create `workflow_human_task`, set execution status=paused; on completion: set execution status=completed
- [x] T012 [US1] Implement trigger matcher in `backend/internal/engine/workflow/executor.go` — `RegisterWithBus(bus)` method: subscribe to `EntityCreated`, `EntityUpdated`, `EntityDeleted`, `EntityFieldChanged` events; on event: query `metadata.workflow_definition` WHERE `status='active'` AND `trigger_type` matches event type AND `trigger_config->>'objectName'` matches event object; for each matching definition: spawn goroutine calling `Execute()`
- [x] T013 [US1] Implement human task resume in `backend/internal/engine/workflow/executor.go` — `ResumeExecution(ctx, executionID)` method: load execution (must be status=paused), find current node from `current_node_id`, continue DAG traversal from next node after the human node; called when a human task is completed
- [x] T014 [US1] Implement workflow execution GraphQL resolvers in `backend/internal/graphql/execution_resolver.go` — queries: `workflowExecutions(definitionId, filter)`, `workflowExecution(id)` per contracts/graphql-api.md; mutations: `cancelWorkflowExecution(id)` sets status=cancelled, `retryWorkflowExecution(id)` resets failed node to pending and calls executor
- [x] T015 [US1] Wire workflow executor into application startup in `backend/cmd/api/main.go` — create `workflow.NewExecutor(pool, eventBus, actionRegistry, repo)`, call `executor.RegisterWithBus(eventBus)` after automation engine registration; pass executor to GraphQL handler
- [x] T016 [US1] Register execution resolvers in `backend/internal/graphql/handler.go` — add `executionResolver` field, route `workflowExecutions`, `workflowExecution`, `cancelWorkflowExecution`, `retryWorkflowExecution` queries/mutations to the new resolver
- [x] T017 [US1] Emit workflow SSE events in `backend/internal/engine/workflow/executor.go` — publish to event bus: `workflow.started` (on Execute start), `workflow.completed`/`workflow.failed` (on execution end), `approval.pending` (on human task creation); these flow through existing pg_notify → SSE pipeline

**Checkpoint**: Workflows with trigger→action chains execute end-to-end. Human nodes pause execution. Execution history queryable via GraphQL.

---

## Phase 5: User Story 2 — Task Inbox (Priority: P3)

**Goal**: Central inbox at `/inbox` showing all work assigned to current user across all modules

**Independent Test**: Complete a workflow that creates a human task → navigate to `/inbox` → see the task listed → verify title, module, type, priority, due date columns → filter by type → sort by due date

**Depends on**: US-1 (workflow execution creates human tasks that populate inbox)

### Implementation

- [x] T018 [US2] Implement inbox GraphQL resolvers in `backend/internal/graphql/execution_resolver.go` — `myTasks(filter, orderBy)` query: SELECT from `metadata.task_assignment` WHERE `assignee_id = current_user_id` AND `workspace_id = current_workspace_id`; support filter by `status`, `sourceType`, `moduleName`, `priority`, `dueAt`; support orderBy `dueAt`, `priority`, `createdAt`; return standard edges/node/totalCount shape per contracts; `myTasksCount` query: COUNT with GROUP BY source_type + COUNT where due_at < now()
- [x] T019 [US2] Implement `dismissTask` mutation in `backend/internal/graphql/execution_resolver.go` — update `task_assignment` SET `status='dismissed'`, `completed_at=now()` WHERE `id=$1` AND `assignee_id=current_user_id`
- [x] T020 [US2] Create task assignment on human task creation in `backend/internal/engine/workflow/executor.go` — when creating `workflow_human_task`, also INSERT into `task_assignment` with `source_type` = 'workflow_approval' or 'workflow_task', `source_id` = human_task.id, copy title/description/record_id/object_name; emit `task.created` event via bus
- [x] T021 [US2] Create `app/src/pages/InboxPage.tsx` — reuse RecordListPage patterns: table with columns (title, type badge, module, priority, due date, age, status); filter bar with type/module/priority dropdowns; sort by due/priority/created; click row navigates to `/object/${objectName}/${recordId}`; use `client` Apollo instance (not metaClient) for `myTasks` query; CSS variables for all colors; loading spinner and empty state ("No pending tasks")
- [x] T022 [US2] Add `/inbox` route in `app/src/App.tsx` — add `<Route path="/inbox" element={<ProtectedRoute><Layout><InboxPage /></Layout></ProtectedRoute>} />` after the workflows route

**Checkpoint**: Inbox page shows workflow-generated tasks. Filter, sort, and navigation work. Empty state displays correctly.

---

## Phase 6: User Story 3 — Approval Flow UI (Priority: P4)

**Goal**: Users can approve/reject records directly via banner and inline inbox actions

**Independent Test**: Create workflow with approval node → trigger it → open the record → see "Pending your approval" banner → click Approve with comment → verify workflow resumes and record updates

**Depends on**: US-1 (workflow creates human tasks), US-2 (inbox shows approval tasks)

### Implementation

- [x] T023 [US3] Implement `completeHumanTask` mutation in `backend/internal/graphql/execution_resolver.go` — validate task belongs to current user, validate action (approve/reject/complete/request_info), update `workflow_human_task` status + decision JSONB + completed_at; update corresponding `task_assignment` status=completed; if action is approve/complete: call `executor.ResumeExecution(executionID)`; if action is reject: set execution status=failed with "Rejected by user" message; if action is request_info: create new task_assignment for record creator; emit `approval.decided` event
- [x] T024 [US3] Implement `recordApprovals` query in `backend/internal/graphql/execution_resolver.go` — SELECT from `metadata.workflow_human_task` WHERE `record_id=$1` ORDER BY `created_at DESC`; returns all approval history for a record (pending + completed)
- [x] T025 [US3] Create `app/src/components/ApprovalBanner.tsx` — query `recordApprovals(recordId)` on mount; if any pending approval where `assignee_id = currentUser.id`: show yellow banner with title, description, Approve/Reject/Request Info buttons; Approve opens confirm dialog with optional comment; Reject opens dialog with required comment; fire `completeHumanTask` mutation; show approval history below banner (who approved/rejected, when, comment); use CSS variables: `--warning-bg/text` for pending, `--success-bg/text` for approved, `--error-bg/text` for rejected
- [x] T026 [US3] Integrate ApprovalBanner into `app/src/pages/RecordDetailPage.tsx` — add `<ApprovalBanner recordId={id} objectName={singular} />` above the record form; banner self-manages its data fetching and visibility
- [x] T027 [US3] Add inline approval actions to `app/src/pages/InboxPage.tsx` — for rows where `sourceType === 'workflow_approval'`: show Approve/Reject buttons in an actions column; fire `completeHumanTask` mutation inline; optimistically update row status; refetch inbox count

**Checkpoint**: Full approval cycle works: workflow creates approval → user sees banner → user approves → workflow resumes. Approval history visible on record.

---

## Phase 7: User Story 5 — Process State Indicators (Priority: P5)

**Goal**: Records show their workflow state (awaiting approval, in progress, overdue) across all views

**Independent Test**: Trigger a workflow on a record → check record list view shows "Awaiting Approval" badge → check record detail shows workflow step and SLA info → verify overdue records are highlighted red

**Depends on**: US-1 (execution state data exists)

### Implementation

- [x] T028 [US5] Create `app/src/components/ProcessBadge.tsx` — small badge component that shows workflow execution status: "In Progress" (blue), "Awaiting Approval" (yellow), "Completed" (green), "Failed" (red), "Overdue" (red pulsing); accepts `recordId` and `objectName` props; queries `recordApprovals` or a new lightweight query; uses CSS variables for badge colors (`--info-bg/text`, `--warning-bg/text`, `--success-bg/text`, `--error-bg/text`)
- [x] T029 [US5] Add process badge to record list in `app/src/pages/RecordListPage.tsx` — add a "Status" column (after name column) that renders `<ProcessBadge>` for each row; only show column when the object has active workflows (check via metadata query); highlight overdue rows with `--error-bg` background tint
- [x] T030 [US5] Add process context to `app/src/pages/RecordDetailPage.tsx` — below ApprovalBanner, show process info section: current workflow step name, time in current stage (calculated from node_state started_at), SLA due date (from human_task timeout_at), assignee name; only render when record has active workflow execution
- [x] T031 [US5] Implement SLA monitor in `backend/internal/engine/workflow/sla_monitor.go` — background goroutine with 60-second ticker; query `workflow_human_task` WHERE `status='pending'` AND `timeout_at < now()`; for each timed-out task: update status='timeout', create escalation `task_assignment` for `escalation_target_id` (or record creator if null), emit `task.created` event; start in `main.go` with `go slaMonitor.Start(ctx)`

**Checkpoint**: Process badges visible on list and detail views. SLA monitor escalates timed-out tasks. Overdue items highlighted.

---

## Phase 8: User Story 6 — Process-Centric Navigation (Priority: P6)

**Goal**: Sidebar shows "Inbox (5)", "My Approvals (3)", "Overdue (2)" with real-time badge counts

**Independent Test**: Have pending tasks in inbox → sidebar shows badge count → complete a task → badge count decrements in real-time (via SSE)

**Depends on**: US-2 (inbox query), US-5 (badge data)

### Implementation

- [x] T032 [US6] Create `app/src/hooks/useEventStream.ts` — hook that opens SSE connection to `/events` with Bearer token; parses JSON events; exposes `subscribe(eventType, callback)` API; auto-reconnects on disconnect; cleanup on unmount
- [x] T033 [US6] Create `app/src/hooks/useInboxCount.ts` — hook that queries `myTasksCount` via GraphQL; returns `{ total, approvals, tasks, overdue, loading }`; subscribes to `useEventStream` for `task.created` and `task.completed` events → refetches count on event
- [x] T034 [US6] Add Quick Access section to `app/src/components/Layout.tsx` — above module navigation, add collapsible "Quick Access" section with 3 items: "Inbox" with `useInboxCount().total` badge → navigates to `/inbox`; "My Approvals" with `approvals` badge → navigates to `/inbox?type=workflow_approval`; "Overdue" with `overdue` badge (red) → navigates to `/inbox?filter=overdue`; badge styling: small pill with count, uses `--primary` bg for normal, `--danger` bg for overdue; hide section when all counts are 0
- [x] T035 [US6] Handle URL filter params in `app/src/pages/InboxPage.tsx` — read `type` and `filter` from URL search params; pre-apply as initial filter state; `?type=workflow_approval` sets sourceType filter; `?filter=overdue` sets dueAt < now() filter

**Checkpoint**: Sidebar badges update in real-time. Quick access links open pre-filtered inbox. Full BPM navigation experience.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Final quality pass across all stories

- [x] T036 [P] Verify dark mode for all new components: KanbanBoard drag overlay, InboxPage, ApprovalBanner, ProcessBadge, sidebar badges — test in both themes
- [x] T037 [P] Verify i18n completeness — ensure all user-facing strings in new components use `t()` from `useLocale()` hook, no hardcoded English
- [x] T038 Frontend build gate: run `cd app && npx vite build` — must succeed with zero errors and zero TypeScript warnings
- [ ] T039 Run quickstart.md validation (requires running server — manual step): verify all 3 test scenarios (workflow execution, approval flow, kanban drag-drop) work end-to-end
- [x] T040 Seed data update: add sample workflow definitions to `backend/seed_data.py` — create 2 workflows: "New Opportunity Follow-Up" (recordCreated → createTask) and "Purchase Request Approval" (recordCreated → approval → updateRecord)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: Depends on Setup — BLOCKS all user stories
- **US-4 Kanban (Phase 3)**: Depends on Phase 2 only — **no backend dependency**, can start first
- **US-1 Execution (Phase 4)**: Depends on Phase 2 — foundational for US-2, US-3, US-5
- **US-2 Inbox (Phase 5)**: Depends on US-1 (workflow creates tasks that populate inbox)
- **US-3 Approval (Phase 6)**: Depends on US-1 + US-2 (workflow creates approvals, inbox shows them)
- **US-5 Indicators (Phase 7)**: Depends on US-1 (execution state data)
- **US-6 Navigation (Phase 8)**: Depends on US-2 + US-5 (inbox count + badge data)
- **Polish (Phase 9)**: Depends on all stories complete

### User Story Dependencies

```
Phase 2 (Foundation)
    ├── US-4 (Kanban) ──────────────────────────────────┐
    └── US-1 (Execution) ──┬── US-2 (Inbox) ──┐        │
                           │                   ├── US-6 (Navigation)
                           └── US-5 (Indicators)┘        │
                           └── US-3 (Approval) ──────────┘
                                                         │
                                                    Phase 9 (Polish)
```

### Within Each User Story

- Backend before frontend (resolvers before pages)
- Core logic before GraphQL wiring
- GraphQL before UI components
- Components before integration into existing pages

### Parallel Opportunities

- T005 + T006 (DAG parser + action registry) — different files
- T007 (i18n) runs parallel with all backend foundational work
- T008 (kanban) is entirely frontend — can run parallel with T011-T017 (execution engine backend)
- T028 + T031 (ProcessBadge + SLA monitor) — frontend + backend, different files
- T032 + T033 (SSE hook + inbox count hook) — different files
- T036 + T037 (dark mode + i18n verification) — independent checks

---

## Parallel Example: Phase 2 Foundation

```
# These can run simultaneously:
Agent 1: T005 — DAG parser in backend/internal/engine/workflow/dag.go
Agent 2: T006 — Action registry in backend/internal/engine/workflow/actions.go
Agent 3: T007 — i18n keys in app/src/i18n/en.json + vi.json
```

## Parallel Example: Phase 3 + Phase 4 Start

```
# Kanban is frontend-only, execution is backend-only — run in parallel:
Agent 1: T008-T010 — Kanban drag-drop (frontend)
Agent 2: T011-T013 — Workflow executor core (backend)
```

---

## Implementation Strategy

### MVP First (US-4 Kanban Only)

1. Complete Phase 1: Setup (T001-T002)
2. Complete Phase 2: Foundation (T003-T007)
3. Complete Phase 3: Kanban Drag-Drop (T008-T010)
4. **STOP and VALIDATE**: Drag deals between pipeline stages
5. Deploy — immediate visual improvement, no backend complexity

### Core BPM (US-4 + US-1 + US-2)

1. MVP above, plus:
2. Complete Phase 4: Workflow Execution (T011-T017)
3. Complete Phase 5: Task Inbox (T018-T022)
4. **STOP and VALIDATE**: Workflows auto-execute, inbox shows tasks
5. Deploy — system is now genuinely process-driven

### Full BPM Experience (All Stories)

1. Core above, plus:
2. Complete Phase 6: Approval UI (T023-T027)
3. Complete Phase 7: Process Indicators (T028-T031)
4. Complete Phase 8: Process Navigation (T032-T035)
5. Complete Phase 9: Polish (T036-T040)
6. **FULL VALIDATION**: Run all quickstart.md scenarios

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story
- Each user story is independently testable at its checkpoint
- Commit after each task or logical group
- All new CSS must use CSS variables — no hardcoded hex/rgb
- All new strings must have i18n keys in both en.json and vi.json
- All queries must use pgx parameterized queries — no string interpolation
