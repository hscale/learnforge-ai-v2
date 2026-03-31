# Tasks: SaaS Settings — Modules, Members, Roles

## Phase 1: Setup

- [x] T001 Create migration `backend/internal/migration/007_invitation_table.sql` for `core.workspace_invitation` table
- [x] T002 [P] Add i18n keys for Modules/Members/Roles UI to `app/src/i18n/en.json` and `app/src/i18n/vi.json`

## Phase 2: Backend APIs

- [x] T003 [US1] Add `deactivateModule` and `reactivateModule` mutations to `backend/internal/graphql/metadata_handler.go` — toggle `is_active` on all objects with matching `module_name`
- [x] T004 [US1] Add `availableModules` query to metadata handler — returns list of all builtin modules with install status (available/installed/deactivated)
- [x] T005 [US2] Add member management mutations to `backend/internal/graphql/auth_resolver.go`: `inviteMember(email, role)`, `removeMember(memberId)`, `updateMemberRole(memberId, role)`, `listWorkspaceMembers`
- [x] T006 [US2] Add invitation auto-accept: in `GetAccessTokensFromLoginToken`, check if user's email has pending invitations and auto-add them to those workspaces
- [x] T007 [US3] Add permission middleware to `backend/internal/graphql/handler.go` — check role from JWT before mutations (Viewer=read-only, Editor=no delete, Admin/Owner=full)

## Phase 3: Frontend Pages

- [x] T008 [US1] Create `app/src/pages/SettingsModulesPage.tsx` — list all modules with status badges + Install/Deactivate/Reactivate buttons
- [x] T009 [US2] Create `app/src/pages/SettingsMembersPage.tsx` — members table + invite modal + role change dropdown + remove button (replace inline component in App.tsx)
- [x] T010 Update `app/src/App.tsx` — import new pages, update routes, role-aware settings nav (hide Members/Modules from non-admin)

## Phase 4: Polish

- [x] T011 [P] Verify: install module from Settings UI, confirm sidebar updates
- [x] T012 [P] Verify: deactivate module, confirm objects hidden
- [x] T013 [P] Verify: invite member, change role, remove member
- [x] T014 [P] Verify: viewer role cannot create/delete via API
- [x] T015 Run `npx vite build` — zero errors
