# Feature Spec: BPM Execution Gap — From CRUD to Real Process Management

**Branch**: `004-bpm-execution-gap` | **Date**: 2026-04-03

## Problem Statement

The BPMS has well-designed infrastructure (process engine, workflow builder, event bus, automation engine) but the actual user experience is **generic CRUD with BPM-sounding module names**. Workflows can be designed but never execute. The process engine exists but no module uses it. There is no task inbox, no approval UI, no SLA enforcement, no drag-drop kanban, and no process-aware navigation.

The system is ~25% BPM, ~75% generic data management. Users must manually navigate between object lists to find work — there's no "what should I do next?" experience.

## Goals

1. **Make workflows executable** — saved workflow definitions should actually run when their trigger fires
2. **Add process-aware UX** — task inbox, approval actions, SLA indicators, process state badges
3. **Enable kanban drag-drop** — move records between stages visually
4. **Add process-centric navigation** — "My Tasks", "Pending Approvals", "Overdue" in sidebar
5. **Differentiate module UX** — Helpdesk should feel different from Finance

## Non-Goals

- Full BPMN 2.0 compliance (we're building practical, not academic)
- Complex parallel workflow orchestration (keep it sequential + simple branching for now)
- External system integrations (email sending, webhook execution) — stub these
- Process mining / analytics dashboards (future phase)

## User Stories

### US-1: Workflow Execution Engine
**As a** workspace admin who designs workflows in the builder,
**I want** my workflows to actually execute when the trigger event fires,
**So that** automation happens without manual intervention.

**Acceptance Criteria:**
- When a workflow is "active" and its trigger fires (e.g., record created), the workflow starts executing
- Action nodes (createRecord, updateRecord, sendNotification) perform their configured action
- Condition nodes evaluate and branch correctly
- Human-in-the-loop nodes (approval, manualTask) pause execution and create a task
- Workflow execution history is recorded (started, completed, failed, paused)
- Failed nodes show error details; workflow can be retried from failed node

### US-2: Task Inbox
**As a** BPMS user,
**I want** a central "My Tasks" inbox showing all work assigned to me across all modules,
**So that** I can see what needs my attention without navigating each module separately.

**Acceptance Criteria:**
- Task inbox at `/inbox` route, accessible from sidebar (top-level, with badge count)
- Shows tasks from: workflow human nodes (approvals, manual tasks), assigned records, overdue items
- Each task shows: title, source module, type (approval/task/overdue), priority, due date, age
- Click navigates to the record with context ("Approve this purchase request")
- Quick actions inline: Approve, Reject, Reassign (for approval tasks)
- Filter by: type, module, priority, date range
- Sort by: due date, priority, created date

### US-3: Approval Flow UI
**As a** user who receives approval requests,
**I want** clear Approve/Reject/Request Info buttons on records pending my approval,
**So that** I can act on approvals without editing form fields.

**Acceptance Criteria:**
- Records with pending approval show a banner: "Pending your approval" with action buttons
- Approve/Reject buttons with required comment field
- "Request More Info" sends task back to requester
- Approval history visible on the record (who approved/rejected, when, comment)
- Approval chain support: sequential approvers (A approves, then B approves)

### US-4: Kanban Drag-Drop
**As a** user managing a pipeline (deals, tickets, tasks),
**I want** to drag cards between kanban columns to change their stage,
**So that** I can manage workflows visually without opening each record.

**Acceptance Criteria:**
- Cards are draggable between stage columns
- Drop updates the record's stage field via mutation
- Visual feedback during drag (ghost card, drop target highlight)
- Undo capability (toast with "Undo" link for 5 seconds)
- Optimistic update (card moves immediately, reverts on error)

### US-5: Process State Indicators
**As a** user viewing records,
**I want** to see process state (where this record is in its workflow, SLA status, assignee),
**So that** I understand the context without opening the workflow builder.

**Acceptance Criteria:**
- Record list shows process state badge (e.g., "Awaiting Approval", "In Progress", "Overdue")
- Record detail shows: current workflow step, SLA due date, time in current stage, assignee
- Overdue items highlighted in red across all views (list, kanban, detail)
- Sidebar navigation shows badge counts: "Pending Approvals (3)", "Overdue (2)"

### US-6: Process-Centric Navigation
**As a** BPMS user,
**I want** the sidebar to show process-oriented shortcuts alongside object navigation,
**So that** I can quickly access my work queue, not just data tables.

**Acceptance Criteria:**
- Sidebar top section: "Inbox (5)", "My Approvals (3)", "Overdue (2)"
- These are smart filters, not separate pages — they open RecordListPage with pre-applied filters
- Badge counts update in real-time via SSE events
- Collapsible "Quick Access" section above module navigation

## Technical Approach

### Backend
- **Workflow Executor**: New engine in `backend/internal/engine/workflow/` that interprets workflow JSON definitions
- **Task System**: New `task_assignment` table + API for creating/querying/completing tasks
- **SLA Monitor**: Background goroutine that checks due dates and creates escalation tasks
- Reuse existing event bus to trigger workflow execution on entity events

### Frontend
- **Inbox Page**: New route `/inbox` with TaskInbox component
- **ApprovalBanner**: Component that shows on RecordDetailPage when record has pending approval
- **Kanban DnD**: Add @dnd-kit or HTML5 drag to KanbanBoard
- **ProcessBadge**: Reusable component showing workflow state
- **Sidebar badges**: SSE-driven badge counts on navigation items

## Priority Order

1. US-4 (Kanban drag-drop) — quick win, high visual impact
2. US-1 (Workflow execution) — foundational, enables everything else
3. US-2 (Task inbox) — depends on US-1 for workflow-generated tasks
4. US-3 (Approval UI) — depends on US-1 and US-2
5. US-5 (Process indicators) — depends on US-1 for state data
6. US-6 (Process navigation) — depends on US-2 and US-5 for badge data

## Success Criteria

- A workflow with "on record created → create task → approval → update field" executes end-to-end
- User can see pending tasks in inbox without visiting each module
- Kanban drag-drop moves a deal through pipeline stages
- Approval can be completed via Approve/Reject buttons (not form editing)
- Overdue items are visually highlighted across all views
