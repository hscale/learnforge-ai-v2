# Implementation Plan: BPMS Production Ready

**Branch**: `006-bpms-production-ready` | **Date**: 2026-04-03 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/006-bpms-production-ready/spec.md`

## Summary

Close the remaining gaps between the current metadata-driven CRUD platform and a production-ready BPMS by implementing: (1) conditional workflow branching with decision nodes, (2) workflow execution monitoring UI, (3) in-app notification system, (4) workspace dashboard with metrics, (5) role-based access control enforcement, and (6) audit trail logging.

## Technical Context

**Language/Version**: Go 1.25 (backend), TypeScript + React 18 (frontend)
**Primary Dependencies**: Chi v5, pgx v5, Apollo Client, @dnd-kit, @xyflow/react
**Storage**: PostgreSQL 14+ with multi-tenant metadata schema — 3 new tables (notification, audit_entry, permission_rule)
**Testing**: `backend/e2e_test.py`, `npx vite build`, manual browser verification
**Target Platform**: Web (macOS/Linux server, all modern browsers)
**Project Type**: Web application (Go API + React SPA)
**Performance Goals**: <200ms p95 for dashboard queries, <5s notification delivery via SSE
**Constraints**: No external services (in-app notifications only), metadata-driven architecture, CSS variables only
**Scale/Scope**: 6 user stories, ~50 tasks, ~20 new/modified files

## Constitution Check

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Metadata-Driven Architecture | PASS | Condition evaluation uses metadata field types. RBAC uses metadata object configs. No hardcoded entities. |
| II. Security & Data Safety | PASS | RBAC enforces permissions on all mutations. Audit trail logs all changes. Parameterized queries only. |
| III. Code Quality | PASS | Follows existing engine patterns. New engines (notification, audit) match event bus subscriber pattern. |
| IV. Testing Standards | PASS | Each story independently testable. Build gate required. |
| V. User Experience Consistency | PASS | New pages (dashboard, execution monitor, notifications) follow existing patterns. CSS variables. i18n. |
| VI. Performance Requirements | PASS | Dashboard uses aggregate queries with indexes. Notification delivery via existing SSE. Audit writes are async. |

## Project Structure

### Source Code

```text
backend/
├── internal/
│   ├── engine/
│   │   └── workflow/
│   │       ├── executor.go          # MODIFIED: condition node branching
│   │       ├── condition.go         # NEW: condition evaluation for workflows
│   │       └── dag.go              # MODIFIED: condition node category
│   ├── graphql/
│   │   ├── execution_resolver.go   # MODIFIED: dashboard queries, notification queries
│   │   ├── handler.go              # MODIFIED: RBAC enforcement, audit hooks
│   │   └── audit_resolver.go       # NEW: audit log queries
│   ├── notification/
│   │   └── service.go              # NEW: notification CRUD + creation
│   ├── audit/
│   │   └── service.go              # NEW: audit logging
│   └── migration/
│       └── migrations/
│           └── 011_production_ready.sql  # NEW: notification, audit_entry tables

app/
├── src/
│   ├── pages/
│   │   ├── DashboardPage.tsx          # NEW: workspace dashboard
│   │   ├── WorkflowExecutionsPage.tsx # NEW: execution list + detail
│   │   └── AuditLogPage.tsx           # NEW: audit trail viewer
│   ├── components/
│   │   ├── NotificationBell.tsx       # NEW: topbar bell + dropdown
│   │   ├── ExecutionTimeline.tsx      # NEW: node execution timeline
│   │   └── MetricCard.tsx             # NEW: clickable dashboard card
│   └── hooks/
│       └── useNotifications.ts        # NEW: notification count + list
```
