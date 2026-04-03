# Research: Workspace Settings Overhaul

**Branch**: `005-workspace-settings` | **Date**: 2026-04-03 | **Spec**: `spec.md`

---

## 1. Workspace Logo Storage

**Decision**: URL text input field. No file upload infrastructure.

**Rationale**: The `core.workspace` table already has a `logo TEXT` column (see `001_core_schema.sql:28`). Storing a URL string requires zero new infrastructure -- no object storage, no upload endpoint, no image processing. A text input that accepts an image URL (e.g., a company logo hosted on their website or a CDN) is sufficient for the initial release. The logo can be rendered via a simple `<img src={logoUrl} />` with a fallback to the workspace initials.

**Alternatives considered**:
- **File upload to `/var/bpms/storage/`**: Rejected because it requires a new upload endpoint, file validation (type, size), serving static files via nginx, and storage cleanup. This is substantial scope for a settings page MVP. Can be added in a follow-up iteration.
- **Base64 data URI in the DB column**: Rejected because it bloats the database, breaks caching, and makes the workspace query heavier on every page load.

---

## 2. Timezone Handling

**Decision**: Store as IANA timezone string (e.g., `"America/New_York"`) in the `core.workspace` table. Frontend uses the `Intl` API for display. Dropdown of ~30 common timezones.

**Rationale**: IANA timezone names are the standard across Go (`time.LoadLocation("America/New_York")`), PostgreSQL (`SET timezone = 'America/New_York'`; `AT TIME ZONE`), and JavaScript (`Intl.DateTimeFormat(undefined, { timeZone: '...' })`). All three layers natively support them with no conversion needed. Storing the string in a new `timezone` column on `core.workspace` (default `'UTC'`) is a single `ALTER TABLE ADD COLUMN`.

The frontend dropdown should include ~30 common timezones grouped by region:
- Americas: `America/New_York`, `America/Chicago`, `America/Denver`, `America/Los_Angeles`, `America/Sao_Paulo`, `America/Mexico_City`
- Europe: `Europe/London`, `Europe/Paris`, `Europe/Berlin`, `Europe/Moscow`
- Asia: `Asia/Ho_Chi_Minh`, `Asia/Tokyo`, `Asia/Shanghai`, `Asia/Kolkata`, `Asia/Singapore`, `Asia/Dubai`, `Asia/Seoul`
- Pacific: `Pacific/Auckland`, `Pacific/Honolulu`, `Australia/Sydney`
- Africa: `Africa/Cairo`, `Africa/Lagos`
- UTC

Display format: `"(UTC+07:00) Ho Chi Minh City"` computed via `Intl.DateTimeFormat` to get the current offset dynamically (handles DST).

**Alternatives considered**:
- **UTC offset integer (e.g., +7)**: Rejected because it cannot represent DST transitions. `America/New_York` is UTC-5 in winter and UTC-4 in summer. An offset integer would be wrong half the year.
- **Full IANA list (~400 entries)**: Rejected for UX. Most entries are aliases or obscure. A curated list of ~30 covers 95% of users. Power users can request additions.
- **Browser-detected timezone as default**: Good idea for new workspace creation (use `Intl.DateTimeFormat().resolvedOptions().timeZone` as the default in the create workspace form), but should not override an explicitly set value.

---

## 3. Password Change Flow

**Decision**: Require current password + new password + confirmation. Backend verifies current password via bcrypt, then updates hash. Google-only users (where `password_hash IS NULL`) see "Set Password" instead of "Change Password" (no current password field).

**Rationale**: The existing `core."user"` table has `password_hash TEXT` (nullable, see `001_core_schema.sql:11`). The `AuthService` already uses `bcrypt.CompareHashAndPassword` for login verification (`auth_service.go:162`). The change password mutation follows the same pattern:

1. Frontend sends `{ currentPassword, newPassword }` (confirmation validated client-side)
2. Backend loads user by ID from JWT context
3. If `password_hash IS NOT NULL`: verify `currentPassword` via `bcrypt.CompareHashAndPassword`
4. If `password_hash IS NULL` (Google-only user): skip current password check, this is a "set password" operation
5. Hash `newPassword` via `bcrypt.GenerateFromPassword` (already used in `auth_service.go:40`)
6. `UPDATE core."user" SET password_hash = $1, updated_at = now() WHERE id = $2`

Password validation rules: minimum 8 characters, at least one letter and one number.

**Alternatives considered**:
- **Email verification link for password change**: Rejected as over-engineering for a settings page. The user is already authenticated via JWT. Requiring the current password is sufficient proof of identity.
- **Separate "set password" endpoint for Google users**: Rejected. A single `changePassword` mutation can handle both cases by checking `password_hash IS NULL` server-side. The frontend conditionally shows/hides the current password field.
- **Force re-authentication before password change**: Rejected. Requiring the current password already serves this purpose without added UX friction.

---

## 4. Google Account Linking

**Decision**: Reuse the existing Google Sign-In (GSI) flow. When a password-only user clicks "Link Google Account", trigger the same GSI popup. Backend receives the ID token, verifies it with Google, checks that the email matches the logged-in user, and stores the `google_sub` (Google subject ID) in the user table.

**Rationale**: The `GoogleLogin` function in `auth_service.go:339-407` already verifies Google ID tokens and extracts email/name. For linking, the flow is nearly identical:

1. Frontend triggers GSI popup (same as login page)
2. Frontend sends `{ idToken }` to a new `linkGoogleAccount` mutation
3. Backend verifies token via `https://oauth2.googleapis.com/tokeninfo` (same as existing flow)
4. Backend checks `googleUser.Email == currentUser.Email` (must match)
5. Backend stores google_sub: `UPDATE core."user" SET google_sub = $1 WHERE id = $2`

Requires a new `google_sub TEXT` column on `core."user"` (nullable). Once linked, the Connected Accounts section shows "Google - Connected" with an "Unlink" option (only if `password_hash IS NOT NULL`, so the user always has at least one auth method).

**Alternatives considered**:
- **Full OAuth2 authorization code flow**: Rejected. GSI (Google Identity Services) is already integrated in the frontend and provides an ID token directly. No need for a server-side OAuth flow with client secret, authorization codes, and token exchange.
- **Allow linking to a different email**: Rejected for security. If a user with `alice@company.com` links a Google account for `bob@gmail.com`, it creates confusion about identity. Email must match.
- **No unlinking support**: Rejected. Users should be able to unlink Google as long as they have a password set. This is a simple `UPDATE core."user" SET google_sub = NULL`.

---

## 5. Leave Workspace

**Decision**: Soft-delete the `user_workspace` row (set `deleted_at`). Block if the user is the only admin. Require ownership transfer before the last admin can leave.

**Rationale**: The `core.user_workspace` table already has a `deleted_at TIMESTAMPTZ` column (`001_core_schema.sql:52`). Soft-delete preserves audit history and allows potential rejoin. The leave flow:

1. Frontend sends `leaveWorkspace` mutation with `workspaceId`
2. Backend checks: count admins in workspace where `deleted_at IS NULL`
3. If user is the only admin (role = `'admin'` or `'super_admin'`): return error "Transfer ownership before leaving"
4. `UPDATE core.user_workspace SET deleted_at = now() WHERE user_id = $1 AND workspace_id = $2`
5. If this was the user's `default_workspace_id`, set it to another workspace they belong to (or NULL)
6. Return updated workspace list

The frontend shows a confirmation dialog: "Are you sure you want to leave {workspace name}? You will lose access to all data in this workspace."

**Alternatives considered**:
- **Hard delete the row**: Rejected. Soft delete is consistent with the existing pattern (both `user` and `workspace` tables have `deleted_at`). It also allows re-invitation without losing the historical record.
- **Auto-transfer to next admin**: Rejected. Ownership transfer is a deliberate action. Auto-transferring could give admin rights to someone unexpected. Better to require explicit transfer.
- **Allow last admin to leave (workspace becomes orphaned)**: Rejected. An orphaned workspace with no admin is a data management nightmare. Block the action and require transfer first.

---

## 6. Create Workspace

**Decision**: Reuse the existing signup workspace creation logic but skip user creation. The flow creates a new workspace, PostgreSQL schema, installs the CRM module, and adds the current user as a member.

**Rationale**: The signup flow in `auth_service.go` (specifically `googleSignUp` at line 407 and the regular `Signup`) already does: create workspace row, create DB schema, install default module, create user_workspace membership. For "create workspace", the only difference is the user already exists. The flow:

1. Frontend shows a modal with workspace name input
2. `createWorkspace` mutation receives `{ displayName }`
3. Backend generates schema name: `workspace_<uuid>`
4. `INSERT INTO core.workspace (display_name, database_schema) VALUES ($1, $2)`
5. `migrator.CreateWorkspaceSchema(schemaName)` (already exists, `migrator.go:91`)
6. `registry.Install("crm", workspaceID)` (installs default module)
7. `INSERT INTO core.user_workspace (user_id, workspace_id, role) VALUES ($1, $2, 'super_admin')`
8. Optionally set as `default_workspace_id` if it is the user's first additional workspace
9. Return the new workspace with a token scoped to it

The backend should extract the shared workspace-creation logic into a helper function callable from both signup and the new mutation.

**Alternatives considered**:
- **Wizard with module selection**: Rejected for now. Always install CRM as default (matches current behavior). Users can install additional modules from the Modules settings page after creation.
- **Workspace templates (blank, CRM, Project, etc.)**: Rejected as premature. Module system already supports install/uninstall. A template system adds complexity without clear user demand yet.
- **Subdomain per workspace**: The `subdomain` column exists but is not used. Not implementing subdomain routing in this iteration. Keep it NULL for now.

---

## 7. System Theme Detection

**Decision**: Use `window.matchMedia('(prefers-color-scheme: dark)')` with an event listener. Store user preference as `'light' | 'dark' | 'system'` in localStorage. When set to `'system'`, derive the effective theme from the media query.

**Rationale**: The existing `useTheme` hook stores `'light'` or `'dark'` in localStorage and toggles the `[data-theme]` attribute on `<html>`. Adding `'system'` as a third option requires:

1. Store the **preference** (`'light' | 'dark' | 'system'`) separately from the **effective theme** (`'light' | 'dark'`)
2. When preference is `'system'`:
   - Read `window.matchMedia('(prefers-color-scheme: dark)').matches` to get current OS setting
   - Add `change` event listener to react when the user toggles OS dark mode
   - Apply the derived theme to `[data-theme]`
3. Appearance page shows three visual cards (Light, Dark, System) instead of the current toggle

The `matchMedia` API is supported in all modern browsers (Chrome 9+, Firefox 6+, Safari 5.1+). The `prefers-color-scheme` media query is supported since Chrome 76, Firefox 67, Safari 12.1 -- well within our browser support range.

**Alternatives considered**:
- **Server-side theme preference**: Rejected. Theme is a client-side concern that must apply instantly on page load. localStorage is read synchronously before first paint, avoiding a flash of wrong theme. Server roundtrip would cause FOUC (flash of unstyled content).
- **CSS-only approach (`@media (prefers-color-scheme: dark)`)**: Rejected because the app uses `[data-theme]` attribute-based theming with CSS custom properties. Mixing both approaches would create conflicts. The JS-based detection that sets `[data-theme]` is cleaner and consistent with the existing architecture.
- **Store preference in database**: Rejected for the same FOUC reason. Could sync to DB as a non-blocking write for cross-device consistency in a future iteration.

---

## 8. Settings Sidebar Restructure

**Decision**: Three sections with uppercase headers: ACCOUNT (Profile & Security, Appearance), WORKSPACE (General, Members, Modules, Workspaces), DEVELOPER (Data Model, APIs & Webhooks).

**Rationale**: The current sidebar (`SettingsLayout.tsx`) is a flat list of 6 items with no grouping: Profile, General, Data Model, Members, Modules, APIs. This mixes personal settings (Profile), workspace settings (General, Members), and developer tools (Data Model, APIs). The restructured sidebar:

```
ACCOUNT
  Profile & Security     /settings/profile
  Appearance             /settings/appearance

WORKSPACE
  General                /settings/general
  Members                /settings/members
  Modules                /settings/modules
  Workspaces             /settings/workspaces

DEVELOPER
  Data Model             /settings/data-model
  APIs & Webhooks        /settings/apis
```

This groups 8 items into 3 logical sections. The section headers are styled like the current "SETTINGS" header (11px, uppercase, letter-spacing, `--text-light` color). The default route changes from `/settings/data-model` to `/settings/general` (the most commonly needed page).

"Profile & Security" combines the current Profile page with the new password change and connected accounts features. This avoids a separate "Security" page that would have only 2 sections.

**Alternatives considered**:
- **Four sections (adding BILLING)**: Rejected. No billing features exist or are planned for this iteration. Empty sections look unfinished.
- **Separate Profile and Security pages**: Rejected. Security would contain only password change and connected accounts -- too thin for its own page. Combining them into "Profile & Security" gives a cohesive account management experience.
- **Tab-based navigation instead of sidebar**: Rejected. Sidebar is the established pattern (used by Twenty, Notion, Linear). Tabs would require a different layout component and break visual consistency with the rest of the app.
- **Collapsible sections**: Rejected as unnecessary for 8 items. Collapsible sections add interaction complexity without benefit when the list fits on screen without scrolling.

---

## Schema Changes Summary

Based on the decisions above, the following changes to `core.workspace` are needed:

```sql
ALTER TABLE core.workspace ADD COLUMN timezone TEXT NOT NULL DEFAULT 'UTC';
ALTER TABLE core.workspace ADD COLUMN default_currency TEXT NOT NULL DEFAULT 'USD';
ALTER TABLE core.workspace ADD COLUMN date_format TEXT NOT NULL DEFAULT 'YYYY-MM-DD';
```

And for Google account linking:

```sql
ALTER TABLE core."user" ADD COLUMN google_sub TEXT;
CREATE INDEX idx_user_google_sub ON core."user"(google_sub);
```

These go into a new migration file `009_workspace_settings.sql`.
