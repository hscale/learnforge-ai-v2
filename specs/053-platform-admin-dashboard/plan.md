# Implementation Plan: Platform Super Admin Dashboard

**Branch**: `053-platform-admin-dashboard` | **Date**: 2026-04-07 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/053-platform-admin-dashboard/spec.md`

## Summary

Add a platform-level super admin dashboard at `/platform/*` routes enabling SaaS operators to manage all workspaces, users, and platform settings from a centralized admin area. The backend adds a new `is_platform_admin` column on `core."user"`, a `core.platform_setting` table, new REST endpoints under `/platform/api/*` protected by platform-admin middleware, and a new migration (023). The frontend adds a separate `PlatformLayout` with 4 pages (Dashboard, Workspaces, Users, Settings) guarded by a `PlatformRoute` component.

## Technical Context

**Language/Version**: Go 1.25 (backend), TypeScript + React 18 (frontend)
**Primary Dependencies**: Chi v5, pgx v5, JWT (golang-jwt/v5), Vite, raw fetch (no Apollo for platform API)
**Storage**: PostgreSQL 14+ — `core` schema for platform tables (user flag, platform_setting)
**Testing**: Backend e2e_test.py + manual browser verification (light/dark, EN/VI)
**Target Platform**: Web (SPA + Go API server on Linux ARM64)
**Project Type**: Web application (Go API + React SPA)
**Performance Goals**: Platform list pages load <2s with 100+ workspaces/users, API <200ms p95
**Constraints**: <500KB gzipped frontend bundle (lazy-load platform routes), no new npm dependencies
**Scale/Scope**: 4 new frontend pages, ~8 new API endpoints, 1 new migration, 1 new Go package

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Metadata-Driven Architecture | **N/A** | Platform admin manages core tables (users, workspaces), not metadata-driven entities. No new entity structs for the generic repo. |
| II. Security & Data Safety | **PASS** | New middleware enforces `is_platform_admin` on all platform endpoints. Parameterized queries for all DB access. JWT claims extended with `isPlatformAdmin`. |
| III. Code Quality | **PASS** | Minimal new code — reuses existing patterns (Chi router groups, pgx queries, CSS variables). No speculative abstractions. |
| IV. Testing Standards | **PASS** | New platform endpoints will have e2e tests. Frontend pages verified in both themes. |
| V. User Experience Consistency | **PASS** | Platform pages use same CSS variable system, dark/light themes, EN/VI i18n. Separate layout but consistent design language. |
| VI. Performance Requirements | **PASS** | Platform list queries use indexed columns (email, workspace name). Lazy-loaded routes keep main bundle small. |

No violations. No complexity tracking needed.

## Project Structure

### Documentation (this feature)

```text
specs/053-platform-admin-dashboard/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output (REST API contracts)
└── tasks.md             # Phase 2 output (from /speckit.tasks)
```

### Source Code (repository root)

```text
backend/
├── cmd/api/main.go                           # Wire platform handler + middleware
├── internal/
│   ├── migration/migrations/
│   │   └── 023_platform_admin.sql            # NEW: is_platform_admin column, platform_setting table
│   ├── platform/                             # NEW: platform admin package
│   │   ├── handler.go                        # REST handlers for /platform/api/*
│   │   ├── service.go                        # Business logic (stats, workspace mgmt, user mgmt, settings)
│   │   └── middleware.go                     # RequirePlatformAdmin middleware
│   ├── auth/token.go                         # Extend Claims with IsPlatformAdmin
│   └── core/
│       ├── models/models.go                  # Add IsPlatformAdmin to User struct
│       └── service/auth_service.go           # Include is_platform_admin in user queries + JWT

app/
├── src/
│   ├── App.tsx                               # Add /platform/* routes with lazy loading
│   ├── hooks/useAuth.tsx                     # Expose isPlatformAdmin from JWT
│   ├── pages/platform/                       # NEW: platform admin pages
│   │   ├── PlatformDashboardPage.tsx         # KPI cards
│   │   ├── PlatformWorkspacesPage.tsx        # Workspace list + detail + suspend/activate
│   │   ├── PlatformUsersPage.tsx             # User list + detail + disable/enable
│   │   └── PlatformSettingsPage.tsx          # Platform configuration
│   ├── components/
│   │   └── PlatformLayout.tsx                # NEW: platform admin layout (sidebar + topbar)
│   ├── i18n/
│   │   ├── en.json                           # Add ~40 platform admin translation keys
│   │   └── vi.json                           # Add ~40 platform admin translation keys
│   └── index.css                             # Platform-specific styles (minimal, reusing variables)
```

**Structure Decision**: Extends existing Go backend + React SPA structure. New `backend/internal/platform/` package keeps platform admin logic isolated. Frontend platform pages in `app/src/pages/platform/` with lazy loading to avoid bloating the main bundle.

## Complexity Tracking

No violations — no entries needed.
