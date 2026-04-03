# Feature Specification: BPMS Production Ready

**Feature Branch**: `006-bpms-production-ready`
**Created**: 2026-04-03
**Status**: Draft
**Input**: User description: "Fill remaining gaps to make a real production BPMS"

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Conditional Workflow Branching (Priority: P1)

A workspace admin designs a workflow with decision points: "If purchase amount > $5,000, route to VP approval; otherwise, manager approval." When a purchase request is created, the workflow evaluates the condition and follows the correct branch automatically.

**Why this priority**: Without branching, workflows are linear pipes — useless for real business logic. Every real-world process has decision points. This is the single biggest gap preventing actual BPM usage.

**Independent Test**: Create a workflow with a condition node ("amount > 5000") leading to two branches. Create two records: one with amount 3000 (manager path), one with amount 8000 (VP path). Verify each followed the correct branch.

**Acceptance Scenarios**:

1. **Given** an active workflow with a condition node evaluating `amount > 5000`, **When** a record is created with amount = 3000, **Then** the workflow follows the "false" branch (manager approval)
2. **Given** the same workflow, **When** a record is created with amount = 8000, **Then** the workflow follows the "true" branch (VP approval)
3. **Given** a condition node referencing a missing field, **When** the workflow evaluates it, **Then** the condition evaluates to false (safe default) and execution continues on the false branch
4. **Given** a workflow with nested conditions (condition followed by another condition), **When** triggered, **Then** each condition is evaluated independently and the correct nested path is followed
5. **Given** a condition using supported operators (equals, not-equals, greater-than, less-than, contains, is-null), **When** evaluated, **Then** each operator produces correct results

---

### User Story 2 — Workflow Execution Monitoring (Priority: P2)

A workspace admin navigates to a workflow definition and sees a tab showing all executions: running, completed, failed, paused. They click a failed execution and see which node failed, the error message, and a "Retry" button. They click a running execution and see a visual timeline showing which nodes have completed and which is currently active.

**Why this priority**: The execution engine exists but there is no visibility into what is happening. Admins cannot detect failures, diagnose problems, or retry stuck workflows. This makes the workflow engine unusable in practice.

**Independent Test**: Trigger a workflow, navigate to the workflow detail page, verify the execution appears with correct status. For a failed workflow, verify error details and retry button work.

**Acceptance Scenarios**:

1. **Given** a workflow with 3 completed and 1 failed execution, **When** the admin views the workflow detail page, **Then** they see an "Executions" tab showing all 4 executions with status badges
2. **Given** a failed execution, **When** the admin clicks it, **Then** they see: which node failed, the error message, the input data, and a "Retry" button
3. **Given** a running execution, **When** the admin views it, **Then** they see a node timeline showing completed nodes (green), current node (blue), and pending nodes (gray)
4. **Given** a paused execution (waiting for approval), **When** the admin views it, **Then** they see which human task is blocking and who the assignee is
5. **Given** a failed execution, **When** the admin clicks "Retry", **Then** the execution resumes from the failed node and the status updates to "running"

---

### User Story 3 — In-App Notifications (Priority: P3)

A user sees a notification bell icon in the topbar showing unread count. When they click it, they see a dropdown listing recent notifications: "New task assigned", "Approval requested", "Workflow completed", "SLA breach warning". Each notification links to the relevant record or task.

**Why this priority**: Without notifications, users must manually check the task list to discover new work. Notifications close the feedback loop so users learn about work the moment it arrives.

**Independent Test**: Trigger a workflow that creates a task assigned to the current user. Verify the notification bell shows "1". Click the bell, verify the notification text and link. Click the notification, verify it navigates to the task.

**Acceptance Scenarios**:

1. **Given** a workflow creates a task for the current user, **When** the task is created, **Then** a notification appears in the bell dropdown within 5 seconds
2. **Given** 3 unread notifications, **When** the user sees the topbar, **Then** the bell icon shows a badge with "3"
3. **Given** a notification linked to a record, **When** the user clicks it, **Then** they navigate to the record detail page and the notification is marked as read
4. **Given** 20 or more notifications, **When** the user opens the dropdown, **Then** they see the 10 most recent with a "View all" link to a full notifications page

---

### User Story 4 — Workspace Dashboard with Metrics (Priority: P4)

A user navigates to the dashboard and sees a real overview: total active workflows, tasks pending, approvals waiting, overdue items, recent activity feed, and a pipeline summary for the primary module. Each metric is clickable and navigates to the relevant filtered view.

**Why this priority**: The current landing page shows only the user's personal work queue. A dashboard gives workspace-level visibility — management needs to see process health across the organization, not just individual tasks.

**Independent Test**: Login, navigate to the dashboard. Verify at least 3 metric cards render with real numbers. Click a metric card, verify it navigates to the correct filtered view.

**Acceptance Scenarios**:

1. **Given** a workspace with 5 active workflows and 12 pending tasks, **When** the user navigates to the dashboard, **Then** they see metric cards showing "5 Active Workflows" and "12 Pending Tasks"
2. **Given** a pipeline with opportunities in different stages, **When** viewing the dashboard, **Then** a pipeline summary shows count and total value per stage
3. **Given** the metric card "3 Overdue Items", **When** the user clicks it, **Then** they navigate to `/tasks?filter=overdue`
4. **Given** recent activity (record created, task completed, approval granted), **When** viewing the dashboard, **Then** a recent activity feed shows the last 10 events with timestamps and actor names

---

### User Story 5 — Role-Based Access Control (Priority: P5)

A workspace admin assigns roles to members. Each role has different permissions: Viewers can only read records, Members can create and edit their own, Managers can edit all records and approve workflows, Admins can manage settings and data model. The system enforces these permissions on every action.

**Why this priority**: Currently all authenticated users have full access to everything. This is unacceptable for production use — financial data, HR records, and approvals need access control.

**Independent Test**: Create two users with different roles (Viewer, Member). Login as Viewer, verify they cannot create or edit records. Login as Member, verify they can create but not delete.

**Acceptance Scenarios**:

1. **Given** a user with Viewer role, **When** they try to create a record, **Then** the system rejects the action with a permission error
2. **Given** a user with Member role, **When** they try to delete a record they did not create, **Then** the system rejects the action
3. **Given** a user with Manager role, **When** they view the task inbox, **Then** they see tasks across their workspace (not just their own)
4. **Given** a workspace admin, **When** they navigate to Settings and Members, **Then** they can change any member's role

---

### User Story 6 — Audit Trail (Priority: P6)

A compliance officer navigates to Settings and Audit Log and sees a chronological log of all significant actions: record created, updated, deleted; workflow started, completed, failed; approval granted, rejected; role changed. Each entry shows who, what, when, and the before/after values for data changes.

**Why this priority**: Accountability requires knowing who changed what and when. Without an audit trail, the system cannot be used in regulated industries or for processes that require compliance documentation.

**Independent Test**: Edit a record field, navigate to audit log, verify the change appears with correct before/after values and user attribution.

**Acceptance Scenarios**:

1. **Given** a user updates a record's "amount" from 5000 to 8000, **When** viewing the audit log, **Then** an entry shows: user name, timestamp, action description, field "amount" changed from 5000 to 8000
2. **Given** an approval is granted, **When** viewing the audit log, **Then** an entry shows: approver name, timestamp, action, and comment text
3. **Given** 1000 or more audit entries, **When** viewing the log, **Then** pagination works with filters by date range, user, and action type
4. **Given** a user without admin role, **When** they try to access the audit log, **Then** they are denied access

---

### Edge Cases

- What happens when a condition node references a field that does not exist on the record? System evaluates as false, logs a warning, and continues on the false branch.
- What happens when a workflow execution is stuck in "running" for over 24 hours? The SLA monitor detects it and marks it as timed out.
- What happens when a notification is created for a user who has been removed from the workspace? The notification is skipped and a warning is logged.
- What happens when the audit log grows very large? Pagination and date-range filtering prevent performance issues. Archival policy is a future concern.
- What happens when a user's role is changed while they have an active session? Permissions are checked on each API call, so the new role takes effect on the next request.
- What happens when two outgoing edges from a condition node both match? The system follows the first matching edge in definition order (deterministic behavior).

## Requirements *(mandatory)*

### Functional Requirements

**Conditional Workflows**
- **FR-001**: System MUST evaluate condition nodes during workflow execution using field comparisons (equals, not-equals, greater-than, less-than, greater-or-equal, less-or-equal, contains, is-null, is-not-null)
- **FR-002**: System MUST support branching from condition nodes with "true" and "false" outgoing edges
- **FR-003**: System MUST support chained conditions (the output of one condition leading to another)
- **FR-004**: System MUST treat missing or invalid field references as false and continue execution

**Execution Monitoring**
- **FR-005**: System MUST display a list of workflow executions for each workflow definition with status, trigger record, start time, and duration
- **FR-006**: System MUST show a node-level execution timeline for each workflow run
- **FR-007**: System MUST allow admins to retry a failed execution from the failed node
- **FR-008**: System MUST allow admins to cancel a running or paused execution

**Notifications**
- **FR-009**: System MUST create in-app notifications when a task is assigned, an approval is requested, a workflow completes, a workflow fails, or an SLA is breached
- **FR-010**: System MUST display a notification bell icon in the topbar with unread count
- **FR-011**: System MUST show a dropdown with the 10 most recent notifications, each linking to the relevant record
- **FR-012**: System MUST mark notifications as read when the user clicks them

**Dashboard**
- **FR-013**: System MUST display a workspace dashboard with active workflow count, pending task count, pending approval count, and overdue item count
- **FR-014**: System MUST show a recent activity feed with the last 10 workspace-level events
- **FR-015**: Each dashboard metric MUST be clickable, navigating to the corresponding filtered view

**RBAC**
- **FR-016**: System MUST enforce role-based permissions on all record mutations
- **FR-017**: System MUST support four roles: Admin, Manager, Member, Viewer
- **FR-018**: Viewers MUST NOT be able to create, update, or delete records
- **FR-019**: Members MUST be able to create records and update records they own
- **FR-020**: Managers MUST be able to update all records and act on workflow approvals
- **FR-021**: Admins MUST be able to manage workspace settings, data model, members, and roles

**Audit Trail**
- **FR-022**: System MUST log all record create, update, and delete operations with user attribution and timestamp
- **FR-023**: System MUST log field-level changes with before and after values
- **FR-024**: System MUST log workflow events including start, completion, failure, and approval decisions
- **FR-025**: System MUST provide an audit log page with pagination and filtering by date range, user, and action type
- **FR-026**: Audit log access MUST be restricted to the Admin role

### Key Entities

- **Notification**: An in-app notification — recipient, type (task_assigned, approval_requested, workflow_completed, workflow_failed, sla_breach), title, body, link target, read/unread status, created timestamp
- **Audit Entry**: A logged action — actor (user), action type (create, update, delete, approve, reject, workflow_start, workflow_complete), target entity type, target record identifier, field-level changes as before/after pairs, timestamp, workspace
- **Permission Rule**: Role-to-action mapping — role name, object type (or "all"), allowed actions (create, read, update, delete, approve)

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Workflows with condition nodes correctly route to the expected branch 100% of the time across all supported operators
- **SC-002**: Workspace admins can identify a failed workflow and initiate a retry within 30 seconds
- **SC-003**: Users receive in-app notifications within 5 seconds of the triggering event
- **SC-004**: Dashboard loads with real metric data in under 2 seconds
- **SC-005**: Unauthorized actions by restricted roles are blocked with a clear error message 100% of the time
- **SC-006**: Any record change can be traced to the responsible user via audit log within 10 seconds of searching

## Assumptions

- Existing SSE infrastructure (`/events` endpoint with pg_notify) will be reused for real-time notification delivery
- The DuraDX workflow builder already supports condition node types visually — only backend execution logic needs to be added
- Email and SMS notifications are out of scope — in-app notifications only
- Parallel workflow execution (fan-out/fan-in with join nodes) is out of scope — sequential execution with branching is sufficient
- Form builder and dynamic form layouts are out of scope — existing metadata-driven field rendering is sufficient
- Calendar and Gantt chart views are out of scope — task list with due dates is sufficient
- Audit log retention is unbounded for this version — archival and purging policies are a future concern
- The existing workspace member role field (admin, editor, viewer) will be extended to support the four-role model (Admin, Manager, Member, Viewer)
- Object-level permission overrides (e.g., "HR records visible only to HRM module users") are out of scope — permissions apply uniformly by role
