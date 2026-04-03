# Implementation Plan: Workspace Settings Overhaul

**Branch**: `005-workspace-settings` | **Date**: 2026-04-03 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/005-workspace-settings/spec.md`

## Summary

Restructure the BPMS Settings section from 6 flat pages into a grouped, production-ready workspace management experience. Adds editable workspace settings (name, logo, timezone, currency), account & security management (profile editing, password change, Google account linking), multi-workspace management (list, create, switch, leave), and a dedicated appearance page. Backend adds 6 new GraphQL mutations + 1 migration. Frontend restructures SettingsLayout into 3 sections (Account, Workspace, Developer) with 4 new/rewritten pages.

## Technical Context

**Language/Version**: Go 1.25 (backend), TypeScript + React 18 (frontend)
**Primary Dependencies**: Chi v5, pgx v5, Apollo Client, Vite, Google Identity Services (GSI)
**Storage**: PostgreSQL 14+ with multi-tenant workspace schemas (`core` schema for settings)
**Testing**: `go build` + `npx tsc --noEmit` + `npx vite build` + manual browser verification
**Target Platform**: Web (desktop + mobile responsive)
**Project Type**: Web application (Go API + React SPA)
**Performance Goals**: All settings mutations <200ms p95; settings pages render <1s
**Constraints**: All styles in index.css with CSS variables; i18n EN/VI; dark+light theme parity
**Scale/Scope**: 8 settings pages (4 new/rewritten, 4 existing), 6 new backend mutations, 1 migration

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Metadata-Driven Architecture | PASS | Settings are core platform entities, not metadata-driven objects. Workspace/user tables are in `core` schema, not `metadata`. No violation. |
| II. Security & Data Safety | PASS | Password change uses bcrypt verify+hash. All mutations require JWT auth. Role checks for admin-only operations. No PII in logs. |
| III. Code Quality | PASS | Minimal changes — extends existing patterns (auth_service.go resolvers). No speculative abstractions. |
| IV. Testing Standards | PASS | Backend compiles, frontend type-checks + builds, manual browser verification in light+dark themes. |
| V. User Experience Consistency | PASS | All new pages use CSS variables, semantic colors, loading/empty states, i18n keys in EN+VI. |
| VI. Performance Requirements | PASS | Settings mutations are simple DB updates (<200ms). No new complex queries. No bundle size impact (pages are lightweight forms). |

## Project Structure

### Documentation (this feature)

```text
specs/005-workspace-settings/
├── plan.md              # This file
├── spec.md              # Feature specification
├── research.md          # Phase 0: research decisions
├── data-model.md        # Phase 1: schema changes
├── quickstart.md        # Phase 1: developer guide
├── contracts/
│   └── graphql-api.md   # Phase 1: API contracts
└── tasks.md             # Phase 2: implementation tasks (via /speckit.tasks)
```

### Source Code (repository root)

```text
backend/
├── internal/
│   ├── core/service/auth_service.go      # +6 new methods (updateWorkspace, updateProfile, changePassword, linkGoogle, createWorkspace, leaveWorkspace)
│   ├── graphql/
│   │   ├── auth_resolver.go              # +6 new resolvers
│   │   └── handler.go                    # +6 route registrations
│   └── migration/migrations/
│       └── 009_workspace_settings.sql    # ALTER workspace + user tables

app/
├── src/
│   ├── components/
│   │   └── SettingsLayout.tsx            # Restructured: 3 sections (Account, Workspace, Developer)
│   ├── pages/
│   │   ├── SettingsWorkspacePage.tsx      # NEW: edit workspace name/logo/timezone/currency/dateFormat + danger zone
│   │   ├── SettingsAccountPage.tsx        # NEW: edit profile + change password + connected accounts
│   │   ├── SettingsWorkspacesPage.tsx     # NEW: list workspaces, create, switch, leave
│   │   └── SettingsAppearancePage.tsx     # NEW: theme (light/dark/system) + language
│   ├── hooks/
│   │   └── useTheme.tsx                  # Enhanced: add 'system' option
│   ├── i18n/
│   │   ├── en.json                       # +30 new keys
│   │   └── vi.json                       # +30 new keys
│   ├── index.css                         # +settings form styles
│   └── App.tsx                           # Updated routes
```

**Structure Decision**: Extends existing structure. No new directories. New pages follow the existing `pages/Settings*.tsx` pattern. Backend mutations follow the existing auth resolver pattern (method on AuthService, resolver in auth_resolver.go, route in handler.go).

## Complexity Tracking

No constitution violations. No complexity justifications needed.
