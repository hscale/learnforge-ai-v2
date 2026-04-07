# Tasks: Platform Super Admin Dashboard

**Input**: Design documents from `/specs/053-platform-admin-dashboard/`
**Prerequisites**: plan.md, spec.md, data-model.md, contracts/platform-api.md, research.md, quickstart.md

**Tests**: Not explicitly requested — test tasks omitted. Manual browser verification per quickstart.md.

**Organization**: Tasks grouped by user story. US5 (Access Control) is foundational — placed in Phase 2 since all other stories depend on it.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Schema & Models)

**Purpose**: Database migration, model changes, and JWT extension that all stories depend on

- [x] T001 Create migration `backend/internal/migration/migrations/023_platform_admin.sql` — add `is_platform_admin BOOLEAN DEFAULT false` and `is_disabled BOOLEAN DEFAULT false` columns to `core."user"`, create `core.platform_setting` table with seed data (platform_name, signup_enabled, allowed_email_domains, default_modules), create partial index on `is_platform_admin`, set `is_platform_admin=true` for `hoanganhhung.vp@gmail.com`
- [x] T002 [P] Update `User` struct in `backend/internal/core/models/models.go` — add `IsPlatformAdmin bool` and `IsDisabled bool` fields with json/db tags
- [x] T003 [P] Extend JWT `Claims` struct in `backend/internal/auth/token.go` — add `IsPlatformAdmin bool` json:"isPlatformAdmin,omitempty" field

---

## Phase 2: Foundational (Access Control — US5) 🔒

**Purpose**: Backend middleware + auth changes + frontend route guard. BLOCKS all user story implementation.

**⚠️ CRITICAL**: No platform page can be accessed until this phase is complete.

**Goal (US5)**: Only users with `is_platform_admin=true` can access `/platform/*` routes. Backend returns 401/403 for unauthorized requests. Frontend redirects non-admins.

**Independent Test**: Log in as regular user → `/platform` redirects to dashboard. Log in as `hoanganhhung.vp@gmail.com` → `/platform` loads.

- [x] T004 Update `auth_service.go` user queries in `backend/internal/core/service/auth_service.go` — include `is_platform_admin` and `is_disabled` in SELECT for user lookups, check `is_disabled` during login (return error "Account disabled"), include `IsPlatformAdmin` in JWT access token generation
- [x] T005 Create `backend/internal/platform/middleware.go` — `RequirePlatformAdmin` Chi middleware that extracts JWT claims, checks `isPlatformAdmin`, returns 403 if false. Also check `tokenSvc.Middleware` is applied (401 if no token).
- [x] T006 Create `backend/internal/platform/handler.go` — empty handler struct with constructor, wire Chi router group at `/platform/api` in `backend/cmd/api/main.go` using `tokenSvc.Middleware` + `RequirePlatformAdmin` middleware
- [x] T007 Update `backend/cmd/api/main.go` — import platform package, create platform service+handler, mount `/platform/api` route group with both auth middleware and platform admin middleware
- [x] T008 Update `app/src/hooks/useAuth.tsx` — decode `isPlatformAdmin` from JWT token and expose it in auth context
- [x] T009 Create `PlatformRoute` guard component in `app/src/App.tsx` — check `isPlatformAdmin` from auth context, redirect to `/dashboard` if false
- [x] T010 Add lazy-loaded `/platform/*` routes in `app/src/App.tsx` — import platform pages via `React.lazy()`, wrap in `PlatformRoute` guard
- [x] T011 Create `app/src/components/PlatformLayout.tsx` — platform admin layout with sidebar (Dashboard, Workspaces, Users, Settings links), topbar with platform name + back-to-workspace link, theme toggle, locale toggle. Uses CSS variables from existing theme system.
- [x] T012 Add platform admin link to main sidebar in `app/src/components/Layout.tsx` — show "Platform Admin" link only when `isPlatformAdmin` is true (from auth context), links to `/platform`
- [x] T013 [P] Add platform admin i18n keys to `app/src/i18n/en.json` — ~40 keys for all platform pages (platform_admin, platform_dashboard, total_workspaces, total_users, active_users_24h, workspaces, users, platform_settings, suspend, activate, disable, enable, search_workspaces, search_users, member_count, module_count, storage_used, platform_name, signup_enabled, allowed_domains, default_modules, back_to_workspace, workspace_detail, user_detail, last_login, workspace_status, user_status, save_settings, no_workspaces, no_users, confirm_suspend, confirm_disable, etc.)
- [x] T014 [P] Add platform admin i18n keys to `app/src/i18n/vi.json` — Vietnamese translations matching all keys added to en.json
- [x] T015 [P] Add platform-specific CSS styles to `app/src/index.css` — `.platform-layout`, `.platform-sidebar`, `.platform-topbar`, `.platform-kpi-card`, `.platform-table`, `.platform-detail` classes using existing CSS variables (--bg, --bg-card, --bg-sidebar, --text, --border, --primary, etc.). Support both light and dark themes.

**Checkpoint**: Platform admin route guard works end-to-end. Non-admins blocked. Admin sees empty PlatformLayout shell.

---

## Phase 3: User Story 1 — Platform Dashboard KPIs (Priority: P1) 🎯 MVP

**Goal**: Platform admin navigates to `/platform` and sees KPI cards with real platform stats.

**Independent Test**: Log in as platform admin → navigate to `/platform` → see cards with total workspaces, total users, active users (24h), total records, storage used, recent signups (7d).

### Implementation for User Story 1

- [x] T016 [US1] Implement `GetStats()` method in `backend/internal/platform/service.go` — query `core.workspace` count, `core."user"` count, active users (users with app_token created in last 24h), total records (sum pg_stat_user_tables rows across workspace schemas), storage (pg_database_size), recent signups (users created in last 7d). Return stats struct matching contract.
- [x] T017 [US1] Add `GET /platform/api/stats` handler in `backend/internal/platform/handler.go` — calls service.GetStats(), returns JSON per contract
- [x] T018 [US1] Create `app/src/pages/platform/PlatformDashboardPage.tsx` — fetch `/platform/api/stats` using `getValidToken()` from client.ts, display 6 KPI cards (total workspaces, total users, active users 24h, total records, storage used formatted as MB/GB, recent signups 7d). Use CSS variables, `t()` for all strings. Loading state while fetching, error state on failure.

**Checkpoint**: Platform dashboard shows live KPI data. Independently functional.

---

## Phase 4: User Story 2 — Workspace Management (Priority: P1)

**Goal**: Platform admin views all workspaces in a searchable list, clicks to see details, and can suspend/activate.

**Independent Test**: Navigate to `/platform/workspaces` → see workspace list → search by name → click workspace to see details → suspend it → verify status changes.

### Implementation for User Story 2

- [x] T019 [P] [US2] Implement `ListWorkspaces(page, limit, search, status)` method in `backend/internal/platform/service.go` — query core.workspace with JOIN to get owner email (via user_workspace role='owner'), member count (COUNT), module count (COUNT from metadata.module_installation). Paginated, searchable by display_name/subdomain. Filter by subscription_status.
- [x] T020 [P] [US2] Implement `GetWorkspace(id)` method in `backend/internal/platform/service.go` — single workspace with owner details, member count, installed module names, storage (pg_total_relation_size for workspace schema).
- [x] T021 [US2] Implement `UpdateWorkspaceStatus(id, status)` method in `backend/internal/platform/service.go` — update `subscription_status` on core.workspace. Validate status is "active" or "suspended".
- [x] T022 [US2] Add workspace REST handlers in `backend/internal/platform/handler.go` — `GET /platform/api/workspaces` (list), `GET /platform/api/workspaces/{id}` (detail), `PATCH /platform/api/workspaces/{id}/status` (suspend/activate). Wire routes in handler's RegisterRoutes method.
- [x] T023 [US2] Enforce suspended workspace access block in `backend/internal/core/service/auth_service.go` — when resolving workspace during token exchange, check `subscription_status`. If suspended, return error "Workspace is suspended".
- [x] T024 [US2] Create `app/src/pages/platform/PlatformWorkspacesPage.tsx` — workspace list table with columns (name, owner, members, modules, status badge, created date), search input with debounce, status filter dropdown, pagination controls. Click row to expand inline detail panel showing owner info, module list, storage. Suspend/Activate button with confirm dialog. Uses `getValidToken()`, CSS variables, `t()` for all strings. Loading + empty states.

**Checkpoint**: Workspace management fully functional. Can list, search, view details, suspend/activate.

---

## Phase 5: User Story 3 — User Management (Priority: P1)

**Goal**: Platform admin views all users, searches by email/name, views workspace memberships, and can disable/enable accounts.

**Independent Test**: Navigate to `/platform/users` → see user list → search by email → click user to see workspace memberships → disable user → verify they cannot log in.

### Implementation for User Story 3

- [x] T025 [P] [US3] Implement `ListUsers(page, limit, search, status)` method in `backend/internal/platform/service.go` — query core."user" with workspace count subquery, last login (most recent app_token created_at). Paginated, searchable by email/first_name/last_name. Filter by is_disabled.
- [x] T026 [P] [US3] Implement `GetUser(id)` method in `backend/internal/platform/service.go` — single user with list of workspace memberships (workspace name, role, joined date from user_workspace).
- [x] T027 [US3] Implement `UpdateUserStatus(id, isDisabled)` method in `backend/internal/platform/service.go` — update `is_disabled` on core."user". Guard: cannot disable the last platform admin.
- [x] T028 [US3] Implement `UpdateUserAdmin(id, isPlatformAdmin)` method in `backend/internal/platform/service.go` — update `is_platform_admin` on core."user". Guard: cannot remove the last platform admin (count where is_platform_admin=true > 1 or error).
- [x] T029 [US3] Add user REST handlers in `backend/internal/platform/handler.go` — `GET /platform/api/users` (list), `GET /platform/api/users/{id}` (detail), `PATCH /platform/api/users/{id}/status` (disable/enable), `PATCH /platform/api/users/{id}/admin` (toggle admin). Wire routes.
- [x] T030 [US3] Create `app/src/pages/platform/PlatformUsersPage.tsx` — user list table with columns (email, name, workspaces count, admin badge, status badge, created date), search input with debounce, status filter dropdown, pagination. Click row to expand inline detail showing workspace memberships (name, role, joined). Disable/Enable button + Promote/Demote admin button with confirm dialogs. Uses `getValidToken()`, CSS variables, `t()` for all strings. Loading + empty states.

**Checkpoint**: User management fully functional. Can list, search, view details, disable/enable, toggle admin.

---

## Phase 6: User Story 4 — Platform Settings (Priority: P2)

**Goal**: Platform admin configures platform-wide settings (name, signup toggle, allowed domains, default modules).

**Independent Test**: Navigate to `/platform/settings` → change platform name → toggle signup → add allowed domain → select default modules → save → reload → verify persisted.

### Implementation for User Story 4

- [x] T031 [P] [US4] Implement `GetSettings()` method in `backend/internal/platform/service.go` — query all rows from core.platform_setting, assemble into response object (platformName, signupEnabled, allowedEmailDomains, defaultModules).
- [x] T032 [P] [US4] Implement `UpdateSettings(partial)` method in `backend/internal/platform/service.go` — UPSERT each provided setting key into core.platform_setting. Validate: defaultModules against known module names from definition store, allowedEmailDomains are valid domain strings.
- [x] T033 [US4] Add settings REST handlers in `backend/internal/platform/handler.go` — `GET /platform/api/settings` and `PATCH /platform/api/settings`. Wire routes.
- [x] T034 [US4] Integrate platform settings into signup flow in `backend/internal/core/service/auth_service.go` — before creating user in SignUp, check `signup_enabled` setting (return error if disabled), check `allowed_email_domains` setting (return error if email domain not in whitelist, skip if whitelist is empty).
- [x] T035 [US4] Integrate default modules into workspace creation in `backend/internal/core/service/auth_service.go` — after creating workspace in SignUp, read `default_modules` setting and install each via registry.Install().
- [x] T036 [US4] Create `app/src/pages/platform/PlatformSettingsPage.tsx` — form with: text input for platform name, toggle switch for signup enabled, tag input for allowed email domains (add/remove domain chips), multi-select checkboxes for default modules (fetched from a known list). Save button calls PATCH, success toast. Uses `getValidToken()`, CSS variables, `t()` for all strings.

**Checkpoint**: Platform settings fully functional. Changes persist and affect signup/workspace creation flows.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Final touches across all stories

- [x] T037 [P] Verify all platform pages in dark mode — check every page for correct colors, readability, contrast using CSS variables
- [x] T038 [P] Verify all platform pages in Vietnamese locale — check all strings are translated, no hardcoded English
- [x] T039 Build validation — run `cd app && npx vite build` and confirm zero errors, check bundle size stays under 500KB gzipped
- [x] T040 Run quickstart.md manual testing checklist — walk through all 12 verification items

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No dependencies — start immediately
- **Phase 2 (Foundational/US5)**: Depends on Phase 1 — BLOCKS all user stories
- **Phase 3 (US1 Dashboard)**: Depends on Phase 2
- **Phase 4 (US2 Workspaces)**: Depends on Phase 2 — can run in parallel with Phase 3
- **Phase 5 (US3 Users)**: Depends on Phase 2 — can run in parallel with Phases 3-4
- **Phase 6 (US4 Settings)**: Depends on Phase 2 — can run in parallel with Phases 3-5
- **Phase 7 (Polish)**: Depends on all previous phases

### User Story Dependencies

- **US5 (Access Control)**: Foundational — must be first (Phase 2)
- **US1 (Dashboard)**: Independent after Phase 2
- **US2 (Workspaces)**: Independent after Phase 2, but T023 modifies auth_service.go (coordinate with T004)
- **US3 (Users)**: Independent after Phase 2
- **US4 (Settings)**: Independent after Phase 2, but T034-T035 modify auth_service.go (coordinate with T004, T023)

### Within Each User Story

- Service methods before handlers
- Handlers before frontend pages
- Auth integration before frontend (for US2 workspace suspension, US4 settings enforcement)

### Parallel Opportunities

- T002, T003 (model + JWT changes) can run in parallel
- T013, T014, T015 (i18n + CSS) can run in parallel with backend work
- T019, T020 (workspace service methods) can run in parallel
- T025, T026 (user service methods) can run in parallel
- T031, T032 (settings service methods) can run in parallel
- US1, US2, US3, US4 can all run in parallel after Phase 2 (with coordination on auth_service.go)

---

## Parallel Example: Phase 2 Foundational

```
# These can run in parallel (different files):
T013: Add EN i18n keys in app/src/i18n/en.json
T014: Add VI i18n keys in app/src/i18n/vi.json
T015: Add platform CSS styles in app/src/index.css

# These must be sequential (same files / dependencies):
T004 → T005 → T006 → T007 (backend auth → middleware → handler → wiring)
T008 → T009 → T010 → T011 → T012 (frontend auth → guard → routes → layout → sidebar link)
```

---

## Implementation Strategy

### MVP First (Phase 1 + 2 + 3 = Dashboard Only)

1. Complete Phase 1: Schema + model changes
2. Complete Phase 2: Access control (US5) end-to-end
3. Complete Phase 3: Dashboard KPIs (US1)
4. **STOP and VALIDATE**: Platform admin can log in, see `/platform` with live stats, non-admins blocked
5. Deploy if ready — immediate value as a monitoring dashboard

### Incremental Delivery

1. Phase 1+2 → Access control works, empty platform shell
2. Add Phase 3 (US1) → Dashboard with KPIs → Deploy (MVP!)
3. Add Phase 4 (US2) → Workspace management → Deploy
4. Add Phase 5 (US3) → User management → Deploy
5. Add Phase 6 (US4) → Platform settings → Deploy
6. Phase 7 → Final polish → Deploy

### Sequential Single-Developer Path

T001 → T002+T003 → T004 → T005 → T006 → T007 → T008 → T009 → T010 → T011 → T012 → T013+T014+T015 → T016 → T017 → T018 → T019+T020 → T021 → T022 → T023 → T024 → T025+T026 → T027 → T028 → T029 → T030 → T031+T032 → T033 → T034 → T035 → T036 → T037+T038 → T039 → T040

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- All frontend pages use `getValidToken()` from `app/src/graphql/client.ts` for auth (not Apollo)
- All strings must use `t()` from `useLocale()` — no hardcoded English
- All colors must use CSS variables — no hardcoded hex values
- Platform pages are lazy-loaded to keep main bundle size under 500KB gzipped
- Super admin account: `hoanganhhung.vp@gmail.com`
