# Tasks: Workspace Settings Overhaul

**Input**: Design documents from `/specs/005-workspace-settings/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/graphql-api.md, quickstart.md

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1–US5)
- Exact file paths included in all descriptions

---

## Phase 1: Setup

**Purpose**: Database migration and shared infrastructure

- [x] T001 Create migration file `backend/internal/migration/migrations/014_workspace_settings.sql` — ALTER core.workspace ADD timezone/default_currency/date_format, ALTER core.user ADD google_sub with partial unique index
- [x] T002 [P] Add `Timezone`, `DefaultCurrency`, `DateFormat` fields to Workspace struct and `GoogleSub` to User struct in `backend/internal/core/models/models.go`
- [x] T003 [P] Update `resolveCurrentWorkspace` in `backend/internal/graphql/auth_resolver.go` to return new workspace fields (timezone, defaultCurrency, dateFormat)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Backend mutations that multiple frontend pages depend on

- [x] T004 [P] Add `UpdateWorkspace` method to `backend/internal/core/service/auth_service.go` — partial update of display_name/logo/timezone/default_currency/date_format with validation (time.LoadLocation for timezone, 3-letter ISO for currency, allowed date formats)
- [x] T005 [P] Add `UpdateProfile` method to `backend/internal/core/service/auth_service.go` — update core.user first_name/last_name AND core.user_workspace name fields in transaction
- [x] T006 [P] Add `ChangePassword` method to `backend/internal/core/service/auth_service.go` — verify current password via bcrypt (skip if password_hash NULL), hash new password, min 8 chars
- [x] T007 [P] Add `LinkGoogleAccount` method to `backend/internal/core/service/auth_service.go` — verify Google ID token, check email matches, store google_sub
- [x] T008 [P] Add `CreateWorkspaceForUser` method to `backend/internal/core/service/auth_service.go` — create workspace + schema + install CRM + create member entity + return login token (extract shared logic from signup)
- [x] T009 [P] Add `LeaveWorkspace` method to `backend/internal/core/service/auth_service.go` — check not only admin, soft-delete user_workspace, update default_workspace_id if needed
- [x] T010 Register 6 new resolvers in `backend/internal/graphql/auth_resolver.go`: resolveUpdateWorkspace, resolveUpdateProfile, resolveChangePassword, resolveLinkGoogleAccount, resolveCreateWorkspace, resolveLeaveWorkspace
- [x] T011 Register 6 new operation names in `backend/internal/graphql/handler.go` authRoutes map and executeAuth switch: updateWorkspace, updateProfile, changePassword, linkGoogleAccount, createWorkspace, leaveWorkspace
- [x] T012 Verify backend compiles: `cd backend && go build ./cmd/api`

**Checkpoint**: All 6 mutations work via curl. Frontend phases can begin.

---

## Phase 3: User Story 5 — Settings Navigation Restructure (Priority: P1)

**Goal**: Reorganize SettingsLayout into 3 sections (ACCOUNT, WORKSPACE, DEVELOPER) with updated routes

**Independent Test**: Navigate to /settings — sidebar shows grouped sections, all links route correctly, default lands on /settings/general

### Implementation

- [x] T013 [US5] Restructure sidebar in `app/src/components/SettingsLayout.tsx` — 3 section headers (ACCOUNT, WORKSPACE, DEVELOPER) with items: Profile & Security, Appearance | General, Members, Modules, Workspaces | Data Model, APIs & Webhooks
- [x] T014 [US5] Update routes in `app/src/App.tsx` — change default /settings redirect to /settings/general, add routes: /settings/appearance, /settings/workspaces, rename /settings/profile to serve SettingsAccountPage
- [x] T015 [P] [US5] Add i18n keys in `app/src/i18n/en.json`: account_section, workspace_section, developer_section, profile_security, appearance, workspaces_title, workspace_general
- [x] T016 [P] [US5] Add i18n keys in `app/src/i18n/vi.json`: matching Vietnamese translations for all new keys
- [x] T017 [US5] Add settings section header styles in `app/src/index.css` — .settings-section-header (11px uppercase, letter-spacing, --text-light color)

**Checkpoint**: Settings sidebar shows 3 grouped sections, all routes work (pages may be placeholder)

---

## Phase 4: User Story 1 — Workspace General Settings (Priority: P1)

**Goal**: Admins can edit workspace name, logo URL, timezone, currency, date format. Danger zone: delete workspace.

**Independent Test**: Log in as admin → Settings > General → edit name/timezone/currency → save → reload → values persist. Non-admins see read-only.

### Implementation

- [x] T018 [US1] Create `app/src/pages/SettingsWorkspacePage.tsx` — form with editable fields: displayName, logo (URL input), timezone (dropdown of ~30 IANA zones), defaultCurrency (dropdown: USD/EUR/VND/GBP/JPY/etc), dateFormat (dropdown: YYYY-MM-DD/DD-MM-YYYY/MM-DD-YYYY). Save button calls updateWorkspace mutation. Loading/error states. Read-only mode for non-admins.
- [x] T019 [US1] Add danger zone section to SettingsWorkspacePage — delete workspace button with confirmation modal, only visible to workspace owner/super_admin
- [x] T020 [P] [US1] Add i18n keys for workspace settings in `app/src/i18n/en.json`: workspace_settings, workspace_name_field, logo_url, timezone_field, currency_field, date_format_field, delete_workspace_confirm, workspace_saved, workspace_deleted
- [x] T021 [P] [US1] Add matching Vietnamese translations in `app/src/i18n/vi.json`
- [x] T022 [US1] Add form styles in `app/src/index.css` — .settings-form, .settings-field, .settings-save-row, .settings-danger-zone (using CSS variables only)

**Checkpoint**: Workspace settings page fully functional for admins, read-only for others

---

## Phase 5: User Story 2 — Account & Security (Priority: P1)

**Goal**: Users can edit profile, change password, see/link Google account

**Independent Test**: Edit first/last name → save → topbar name updates. Change password → logout → login with new password. Link Google → connected accounts shows "Google - Connected".

### Implementation

- [x] T023 [US2] Create `app/src/pages/SettingsAccountPage.tsx` — three sections: (1) Profile: edit firstName/lastName with save, email read-only. (2) Password: currentPassword + newPassword + confirmPassword form, calls changePassword mutation. Hide current password field if user has no password (Google-only). (3) Connected Accounts: show Google linked status, "Link Google" button using GSI popup, calls linkGoogleAccount mutation.
- [x] T024 [P] [US2] Add i18n keys in `app/src/i18n/en.json`: change_password, current_password, new_password, confirm_password, password_changed, password_mismatch, connected_accounts, google_connected, link_google, set_password, profile_saved, min_8_chars
- [x] T025 [P] [US2] Add matching Vietnamese translations in `app/src/i18n/vi.json`
- [x] T026 [US2] Load GSI script in SettingsAccountPage for "Link Google" button (reuse pattern from LoginPage.tsx)

**Checkpoint**: Profile editing, password change, and Google linking all functional

---

## Phase 6: User Story 3 — Workspaces List (Priority: P2)

**Goal**: Users see all workspaces, switch between them, create new ones, leave non-owned workspaces

**Independent Test**: Settings > Workspaces → shows all workspaces with roles → click Switch → lands in other workspace → Create new workspace → new workspace appears → Leave workspace → workspace disappears from list

### Implementation

- [x] T027 [US3] Create `app/src/pages/SettingsWorkspacesPage.tsx` — list of workspaces (fetched via listUserWorkspaces), each row shows: name, role badge, created date, Switch/Leave buttons. Current workspace highlighted. "Create Workspace" button at top.
- [x] T028 [US3] Add create workspace modal to SettingsWorkspacesPage — text input for workspace name, submit calls createWorkspace mutation, exchanges returned loginToken for access tokens, redirects to /crm in new workspace
- [x] T029 [US3] Add leave workspace flow to SettingsWorkspacesPage — confirmation dialog, calls leaveWorkspace mutation, refreshes workspace list, switches to another workspace if leaving current
- [x] T030 [P] [US3] Add i18n keys in `app/src/i18n/en.json`: create_workspace, leave_workspace, confirm_leave_workspace, switch_workspace, current_workspace, workspace_created, workspace_left, cannot_leave_only_admin
- [x] T031 [P] [US3] Add matching Vietnamese translations in `app/src/i18n/vi.json`

**Checkpoint**: Full workspace management from settings page

---

## Phase 7: User Story 4 — Appearance Settings (Priority: P2)

**Goal**: Dedicated page for theme (light/dark/system) and language selection, replacing sidebar footer controls

**Independent Test**: Settings > Appearance → select System theme → OS dark mode toggles app theme → select Vietnamese → all labels switch to VI → reload → preferences persist

### Implementation

- [x] T032 [US4] Enhance `app/src/hooks/useTheme.tsx` — add 'system' as third preference option, use window.matchMedia('(prefers-color-scheme: dark)') with change listener, store preference ('light'|'dark'|'system') separately from effective theme
- [x] T033 [US4] Create `app/src/pages/SettingsAppearancePage.tsx` — theme section with 3 visual cards (Light/Dark/System with preview icons), language section with EN/VI selector cards. Uses useTheme and useLocale hooks.
- [x] T034 [US4] Simplify sidebar footer in `app/src/components/Layout.tsx` — remove theme toggle and locale select from footer (now in Appearance settings page), keep footer minimal or remove entirely
- [x] T035 [P] [US4] Add i18n keys in `app/src/i18n/en.json`: appearance_title, appearance_desc, theme_system, theme_auto_desc, language_title, language_desc
- [x] T036 [P] [US4] Add matching Vietnamese translations in `app/src/i18n/vi.json`

**Checkpoint**: Appearance page controls theme and language, sidebar footer simplified

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Verification, cleanup, and deployment

- [x] T037 Verify backend compiles: `cd backend && go build ./cmd/api`
- [x] T038 Verify frontend type-checks: `cd app && npx tsc --noEmit`
- [x] T039 Verify frontend builds: `cd app && VITE_API_URL=https://app-api.isobpms.com npx vite build`
- [x] T040 [P] Verify all pages render correctly in light theme
- [x] T041 [P] Verify all pages render correctly in dark theme
- [x] T042 Test workspace switcher dropdown in sidebar still works after SettingsLayout changes in `app/src/components/Layout.tsx`
- [x] T043 Deploy to production server (135.181.46.209) — backend binary + frontend build + verify healthz

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No dependencies — start immediately
- **Phase 2 (Foundational)**: Depends on Phase 1 (migration + model updates)
- **Phase 3 (US5 — Nav Restructure)**: Depends on Phase 1 only (no backend mutations needed)
- **Phase 4 (US1 — Workspace Settings)**: Depends on Phase 2 (updateWorkspace mutation)
- **Phase 5 (US2 — Account & Security)**: Depends on Phase 2 (updateProfile, changePassword, linkGoogleAccount mutations)
- **Phase 6 (US3 — Workspaces List)**: Depends on Phase 2 (createWorkspace, leaveWorkspace mutations)
- **Phase 7 (US4 — Appearance)**: No backend dependencies — can start after Phase 1
- **Phase 8 (Polish)**: Depends on all previous phases

### User Story Independence

- **US5 (Nav)**: Independent — only changes SettingsLayout.tsx and routes
- **US1 (Workspace)**: Independent — only touches SettingsWorkspacePage.tsx
- **US2 (Account)**: Independent — only touches SettingsAccountPage.tsx
- **US3 (Workspaces)**: Independent — only touches SettingsWorkspacesPage.tsx
- **US4 (Appearance)**: Independent — only touches SettingsAppearancePage.tsx + useTheme.tsx

### Parallel Opportunities

After Phase 2 completes, **all 4 user story phases (3–7) can run in parallel** since each creates different files:
- US5: SettingsLayout.tsx, App.tsx routes
- US1: SettingsWorkspacePage.tsx
- US2: SettingsAccountPage.tsx
- US3: SettingsWorkspacesPage.tsx
- US4: SettingsAppearancePage.tsx, useTheme.tsx

---

## Parallel Example: Foundational Phase

```bash
# All 6 backend service methods can be written in parallel (different methods, same file):
Task: "Add UpdateWorkspace method to auth_service.go"
Task: "Add UpdateProfile method to auth_service.go"
Task: "Add ChangePassword method to auth_service.go"
Task: "Add LinkGoogleAccount method to auth_service.go"
Task: "Add CreateWorkspaceForUser method to auth_service.go"
Task: "Add LeaveWorkspace method to auth_service.go"

# Then resolvers + handler registration (depends on service methods):
Task: "Register 6 resolvers in auth_resolver.go"
Task: "Register 6 operations in handler.go"
```

---

## Implementation Strategy

### MVP First (US5 + US1)

1. Phase 1: Setup (migration + models)
2. Phase 2: Foundational (backend mutations)
3. Phase 3: US5 — Nav restructure (sidebar grouping)
4. Phase 4: US1 — Workspace general settings (edit name/timezone/currency)
5. **STOP and VALIDATE**: Test settings flow end-to-end
6. Deploy

### Incremental Delivery

1. Setup + Foundational → Backend ready
2. US5 (Nav) → Settings sidebar reorganized → Deploy
3. US1 (Workspace) → Editable workspace settings → Deploy
4. US2 (Account) → Profile + password + Google linking → Deploy
5. US3 (Workspaces) → Multi-workspace management → Deploy
6. US4 (Appearance) → Theme/language settings page → Deploy
7. Polish → Final verification → Deploy

---

## Notes

- All frontend pages use raw `fetch` to `/graphql` (not Apollo metaClient) since these are auth resolvers
- All colors must use CSS variables — no hardcoded hex
- All user-facing strings need EN + VI translations
- Test in both light and dark themes before marking any frontend task complete
- Migration 009 auto-runs on API startup — no manual DB step needed
