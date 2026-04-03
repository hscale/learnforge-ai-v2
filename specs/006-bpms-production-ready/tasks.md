# Tasks: BPMS Production Ready

**Organization**: 6 user stories in priority order. Each independently implementable and testable.

---

## Phase 1: Setup

- [x] T001 Create migration `backend/internal/migration/migrations/011_production_ready.sql` with 2 new tables: `metadata.notification`, `metadata.audit_entry`
- [x] T002 Add i18n keys for notifications, dashboard, audit, RBAC to `app/src/i18n/en.json` and `vi.json`

---

## Phase 2: US-1 — Conditional Workflow Branching (P1)

- [x] T003 [US1] Add condition node category to `backend/internal/engine/workflow/dag.go` — extend `nodeCategory()` to recognize `condition` type, add condition-specific edge handling (true/false branches via edge labels or sourceHandle)
- [x] T004 [US1] Create `backend/internal/engine/workflow/condition.go` — condition evaluator for workflows using field comparisons: eq, neq, gt, lt, gte, lte, contains, is_null, is_not_null; reads field value from ExecutionContext.Record
- [x] T005 [US1] Modify `backend/internal/engine/workflow/executor.go` — in `executeNodes()`, when node type is `condition`: evaluate condition using the new evaluator, determine which branch to follow (true/false edge), skip nodes on the other branch, continue execution on the chosen branch

---

## Phase 3: US-2 — Workflow Execution Monitoring (P2)

- [x] T006 [US2] Create `app/src/components/ExecutionTimeline.tsx` — visual node timeline showing completed (green), running (blue pulsing), failed (red), pending (gray), skipped (strikethrough) nodes in execution order
- [x] T007 [US2] Create `app/src/pages/WorkflowExecutionsPage.tsx` — table of executions for a workflow definition with status badge, trigger record, start time, duration; click opens detail with ExecutionTimeline + node states + retry/cancel buttons
- [x] T008 [US2] Add "Executions" tab to `app/src/pages/WorkflowEditorPage.tsx` — add tab alongside existing builder that shows WorkflowExecutionsPage content for the current workflow
- [x] T009 [US2] Add route `/workflows/:workflowId/executions` and `/workflows/:workflowId/executions/:executionId` in `app/src/App.tsx`

---

## Phase 4: US-3 — In-App Notifications (P3)

- [x] T010 [US3] Create `backend/internal/notification/service.go` — NotificationService with Create, List, MarkRead, CountUnread methods; stores in `metadata.notification` table
- [x] T011 [US3] Wire notification creation into workflow executor — when creating task_assignment or human_task, also create a notification for the assignee; when workflow completes/fails, notify the creator
- [x] T012 [US3] Add notification GraphQL resolvers to `backend/internal/graphql/execution_resolver.go` — queries: `myNotifications(limit)`, `notificationCount`; mutations: `markNotificationRead(id)`, `markAllNotificationsRead`
- [x] T013 [US3] Create `app/src/hooks/useNotifications.ts` — hook that queries notification count, subscribes to SSE for real-time updates
- [x] T014 [US3] Create `app/src/components/NotificationBell.tsx` — bell icon in topbar with unread badge; click opens dropdown with last 10 notifications; each links to relevant record; mark as read on click
- [x] T015 [US3] Integrate NotificationBell into `app/src/components/Layout.tsx` topbar — add between search and user menu

---

## Phase 5: US-4 — Workspace Dashboard (P4)

- [x] T016 [US4] Add dashboard GraphQL resolvers to `backend/internal/graphql/execution_resolver.go` — `dashboardMetrics` query returns: activeWorkflowCount, pendingTaskCount, pendingApprovalCount, overdueCount, recentActivity (last 10 events)
- [x] T017 [US4] Create `app/src/components/MetricCard.tsx` — clickable card with icon, label, count, and navigation link; uses CSS variables
- [x] T018 [US4] Create `app/src/pages/DashboardPage.tsx` — grid of MetricCards + recent activity feed; fetch via `dashboardMetrics` query
- [x] T019 [US4] Add `/dashboard` route in `app/src/App.tsx` and add Dashboard link to sidebar in `Layout.tsx`

---

## Phase 6: US-5 — Role-Based Access Control (P5)

- [x] T020 [US5] Define permission matrix in `backend/internal/graphql/handler.go` — map roles (admin, manager, member, viewer) to allowed actions (create, update, delete) per entity type; enforce in `execute()` before dispatching mutations
- [x] T021 [US5] Add owner-check for Member role in `backend/internal/graphql/handler.go` — for Member role, only allow update/delete on records where created_by matches current user ID
- [x] T022 [US5] Add frontend permission awareness — disable create/edit/delete buttons when user role is Viewer; show permission error toast on rejected mutations

---

## Phase 7: US-6 — Audit Trail (P6)

- [x] T023 [US6] Create `backend/internal/audit/service.go` — AuditService with LogAction method; subscribes to event bus (EntityCreated, EntityUpdated, EntityDeleted) and workflow events; stores in `metadata.audit_entry` with before/after JSONB
- [x] T024 [US6] Wire audit service into `backend/cmd/api/main.go` — create service, register with event bus
- [x] T025 [US6] Add audit log GraphQL resolver in `backend/internal/graphql/execution_resolver.go` — `auditLog(filter, limit, offset)` query with pagination, date range, user, action type filters; restricted to admin role
- [x] T026 [US6] Create `app/src/pages/AuditLogPage.tsx` — table with timestamp, user, action, target, changes columns; pagination; filter bar for date range, user, action type
- [x] T027 [US6] Add `/settings/audit-log` route in `app/src/App.tsx` — nested under settings, admin-only

---

## Phase 8: Polish

- [x] T028 [P] Verify dark mode for all new components
- [x] T029 [P] Verify i18n completeness for all new strings
- [x] T030 Frontend build gate: `cd app && npx vite build` — zero errors
- [x] T031 Backend build gate: `cd backend && go build ./...` — zero errors

---

## Dependencies

```
Phase 1 (Setup) → all stories
US-1 (Conditions) → independent
US-2 (Executions) → independent (uses existing API)
US-3 (Notifications) → depends on US-1 (condition nodes generate events)
US-4 (Dashboard) → depends on US-3 (notification count in metrics)
US-5 (RBAC) → independent
US-6 (Audit) → independent (subscribes to same events)
```

## Parallel Opportunities

- US-1 (backend) + US-2 (frontend) — different files, no dependencies
- US-5 (RBAC backend) + US-6 (Audit backend) — different files
- T006 + T010 — frontend component + backend service
- T028 + T029 — independent verification
