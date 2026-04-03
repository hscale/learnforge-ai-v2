# Research: BPM Execution Gap

**Date**: 2026-04-03 | **Branch**: `004-bpm-execution-gap`

## R1: Workflow Execution Architecture

**Decision**: Build a new workflow executor engine (`backend/internal/engine/workflow/`) that subscribes to the event bus, interprets DuraDX JSON definitions (nodes + edges DAG), and executes action nodes sequentially.

**Rationale**: 
- The automation engine is too simple (flat rules, no graph traversal, no pause/resume)
- The process engine is a state machine, not a DAG executor — reuse it for state tracking within the executor
- DuraDX definitions store nodes (with `id`, `type`, `data`) and edges (with `source`, `target`) — this is a traversable DAG

**Alternatives Considered**:
- Extend automation engine → rejected: automation is event→rule→action, not DAG traversal
- Use external workflow engine (Temporal, Cadence) → rejected: overkill, adds operational complexity, Go-native is simpler
- Execute on frontend → rejected: unreliable, no server-side guarantees

**Key Technical Decisions**:
- Store execution state in `metadata.workflow_execution` + `metadata.workflow_node_state`
- Each node execution is recorded for audit and retry
- Human-in-the-loop nodes (approval, manualTask) create `workflow_human_task` records and pause execution
- Workflow context (variables, record data) flows through nodes as JSONB
- Template variable substitution: `{{record.fieldName}}` resolved at each node from context

---

## R2: Task/Inbox System

**Decision**: Create a `task_assignment` table that aggregates work items from multiple sources: workflow human tasks, assigned records, overdue items.

**Rationale**:
- Users need a single inbox across all modules — can't query each object separately
- Workflow approvals, manual tasks, and record assignments are different source types but same UX
- Badge counts need a single efficient query

**Alternatives Considered**:
- Virtual inbox (query each object with filters) → rejected: N+1 queries, can't badge count efficiently
- Reuse CRM task object → rejected: task object is a business entity, inbox is a system concept

**Key Technical Decisions**:
- `task_assignment` has `source_type` (workflow_approval, workflow_task, record_assignment, sla_breach)
- `assignee_id` FK to workspace member
- `status`: pending, completed, dismissed
- GraphQL query: `myTasks(filter, orderBy)` returns unified task list
- SSE events for real-time badge updates

---

## R3: Kanban Drag-Drop

**Decision**: Use `@dnd-kit/core` + `@dnd-kit/sortable` for kanban card drag between columns.

**Rationale**:
- Already using `@xyflow/react` (React Flow) which is hooks-based — consistent with @dnd-kit approach
- @dnd-kit is tree-shakeable, modern, actively maintained
- Existing HTML5 drag in column reorder can coexist

**Alternatives Considered**:
- react-beautiful-dnd → rejected: maintenance mode, not actively developed
- Native HTML5 Drag API → rejected: poor mobile support, no animated transitions
- react-dnd → rejected: heavier, more boilerplate

**Key Technical Decisions**:
- DndContext wraps KanbanBoard, DragOverlay for ghost card
- onDragEnd fires mutation: `update${Cap}(id, data: { stage: newStage })`
- Optimistic update: move card immediately, revert on error
- Toast with undo link (5s timeout)

---

## R4: Approval Flow

**Decision**: Approval is a workflow node type that creates a `workflow_human_task` and pauses execution. Frontend shows approval banner on record detail + quick actions in inbox.

**Rationale**:
- Approvals are workflow-driven, not standalone — an approval only exists because a workflow created it
- Sequential approval chains: one node per approver, connected in series
- Keeps approval logic in the workflow definition, not hardcoded

**Alternatives Considered**:
- Standalone approval system (separate from workflows) → rejected: duplicates workflow concepts
- Inline form field for approval status → rejected: not a proper approval UX

**Key Technical Decisions**:
- `workflow_human_task` stores: execution_id, node_id, assignee_id, status, decision, timeout_at
- Approval banner component checks for pending human tasks on the current record
- Approve/Reject mutation completes the human task → resumes workflow execution
- Comment field required on rejection

---

## R5: SLA Monitoring

**Decision**: Background goroutine that periodically checks `workflow_human_task` timeouts and record due dates, creating escalation task assignments.

**Rationale**:
- Simplest approach that works — no external job queue needed
- Go's goroutine + ticker is reliable for periodic checks
- Escalation creates new task_assignment entries, reusing the inbox system

**Alternatives Considered**:
- PostgreSQL LISTEN/NOTIFY for timeout → rejected: not designed for scheduled checks
- External cron job → rejected: adds operational complexity
- Client-side timer → rejected: unreliable

**Key Technical Decisions**:
- Check interval: every 60 seconds
- On timeout: create escalation task_assignment, update human_task status to 'timeout'
- Overdue detection: query records where due_date < now() and status not in (completed, cancelled)
- Escalation target: configurable per workflow node (default: record creator)

---

## R6: Frontend Realtime

**Decision**: Add SSE listener hook (`useEventStream`) that subscribes to `/events` endpoint and triggers Apollo cache updates.

**Rationale**:
- `/events` SSE endpoint already exists in backend (pg_notify based)
- Event bus already publishes entity events
- Just need to: (1) add workflow events to the bus, (2) subscribe in frontend

**Alternatives Considered**:
- WebSocket → rejected: more complex, SSE already implemented
- Polling → rejected: wastes resources, delayed updates
- Apollo subscriptions (WebSocket) → rejected: requires graphql-ws server setup

**Key Technical Decisions**:
- Events: `task.created`, `task.completed`, `approval.pending`, `workflow.started`, `workflow.completed`
- Frontend hook refetches relevant Apollo queries on event
- Badge count via dedicated lightweight query, refetched on SSE event
