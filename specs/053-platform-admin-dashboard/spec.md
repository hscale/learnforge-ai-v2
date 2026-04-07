# Feature Specification: Platform Super Admin Dashboard

**Feature Branch**: `053-platform-admin-dashboard`  
**Created**: 2026-04-07  
**Status**: Draft  
**Input**: User description: "Platform Super Admin Dashboard for SaaS BPMS — a platform-level admin area at /platform/* for managing all workspaces, users, and platform settings across the entire SaaS deployment."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Platform Admin Views Dashboard KPIs (Priority: P1)

As a platform administrator, I navigate to `/platform` and see an overview of the entire SaaS platform: total workspaces, total users, active users in the last 24 hours, total records across all workspaces, and storage consumption. This gives me an at-a-glance health check of the platform.

**Why this priority**: The dashboard is the entry point for platform admin and provides immediate situational awareness. Without it, the admin has no visibility into platform health.

**Independent Test**: Navigate to `/platform` as a platform admin and verify all KPI cards display correct, real-time data from the database.

**Acceptance Scenarios**:

1. **Given** a platform admin is logged in, **When** they navigate to `/platform`, **Then** they see KPI cards showing total workspaces, total users, active users (24h), total records, and storage used.
2. **Given** a new workspace was just created, **When** the admin refreshes the dashboard, **Then** the workspace count reflects the new total.
3. **Given** a regular (non-admin) user, **When** they try to access `/platform`, **Then** they are redirected to their workspace dashboard with no access.

---

### User Story 2 - Platform Admin Manages Workspaces (Priority: P1)

As a platform administrator, I go to `/platform/workspaces` and see a searchable, filterable list of all workspaces. I can click a workspace to see its details (owner, member count, installed modules, creation date, storage usage). I can suspend or reactivate a workspace.

**Why this priority**: Workspace management is core to operating a multi-tenant SaaS — the admin must be able to view, monitor, and control tenants.

**Independent Test**: Navigate to `/platform/workspaces`, search for a workspace by name, open its details, and toggle its status between active and suspended.

**Acceptance Scenarios**:

1. **Given** the platform has 10 workspaces, **When** the admin views `/platform/workspaces`, **Then** all 10 are listed with name, owner email, member count, status, and created date.
2. **Given** the admin searches for "demo", **When** the search executes, **Then** only workspaces matching "demo" in name or subdomain are shown.
3. **Given** a workspace is active, **When** the admin clicks "Suspend", **Then** the workspace status changes to suspended and its users cannot access it.
4. **Given** a workspace is suspended, **When** the admin clicks "Activate", **Then** the workspace becomes active again and users regain access.

---

### User Story 3 - Platform Admin Manages Users (Priority: P1)

As a platform administrator, I go to `/platform/users` and see all users across all workspaces. I can search by email or name, click a user to see which workspaces they belong to and their role in each, and disable or enable user accounts.

**Why this priority**: User management across tenants is essential for security, compliance, and support operations.

**Independent Test**: Navigate to `/platform/users`, search for a user by email, view their workspace memberships, and toggle their account enabled/disabled status.

**Acceptance Scenarios**:

1. **Given** the platform has 50 users, **When** the admin views `/platform/users`, **Then** a paginated list shows all users with email, name, workspace count, and status.
2. **Given** the admin searches for "demo@", **When** the search executes, **Then** only users matching that email pattern are shown.
3. **Given** a user detail view is open, **When** the admin views it, **Then** all workspaces the user belongs to are listed with their role in each.
4. **Given** the admin disables a user, **When** that user tries to log in, **Then** they are denied access with an appropriate message.

---

### User Story 4 - Platform Admin Configures Platform Settings (Priority: P2)

As a platform administrator, I go to `/platform/settings` and configure platform-wide settings: platform display name, default modules installed for new workspaces, whether public signup is enabled, and allowed email domains for registration.

**Why this priority**: Platform configuration controls the onboarding experience and security boundaries for the entire SaaS. Important but not needed for day-to-day monitoring.

**Independent Test**: Navigate to `/platform/settings`, change the platform name and toggle signup, verify changes persist on reload and affect new workspace creation.

**Acceptance Scenarios**:

1. **Given** the admin opens `/platform/settings`, **When** they change the platform name and save, **Then** the new name appears on the platform admin header.
2. **Given** signup is enabled, **When** the admin disables it and saves, **Then** the public signup page rejects new registrations.
3. **Given** allowed email domains is set to "company.com", **When** a user tries to sign up with "user@gmail.com", **Then** registration is rejected.
4. **Given** the admin selects default modules (e.g., CRM, HRM), **When** a new workspace is created, **Then** those modules are automatically installed.

---

### User Story 5 - Access Control Guards Platform Routes (Priority: P1)

Only designated platform administrators can access `/platform/*` routes. Regular workspace users and even workspace admins cannot access the platform admin area.

**Why this priority**: Without access control, any authenticated user could view or modify platform-wide data — a critical security requirement.

**Independent Test**: Log in as a regular user and verify all `/platform/*` routes are inaccessible; log in as a platform admin and verify full access.

**Acceptance Scenarios**:

1. **Given** a user with `is_platform_admin=true`, **When** they navigate to `/platform`, **Then** the platform dashboard loads successfully.
2. **Given** a workspace admin (not platform admin), **When** they navigate to `/platform`, **Then** they are redirected away and see no platform admin UI elements.
3. **Given** an unauthenticated request to `/platform/api/*`, **When** the backend receives it, **Then** it returns 401 Unauthorized.
4. **Given** an authenticated non-platform-admin request to `/platform/api/*`, **When** the backend receives it, **Then** it returns 403 Forbidden.

---

### Edge Cases

- What happens when the only platform admin tries to remove their own admin status? The system must prevent removing the last platform admin.
- What happens when a suspended workspace's owner tries to create a new workspace? They should still be able to (suspension is per-workspace, not per-user).
- What happens when a disabled user is a workspace owner? The workspace should remain accessible to other members but the disabled user cannot log in.
- What happens when there are thousands of workspaces/users? The lists must be paginated and search must be responsive.
- What happens when the platform admin views a workspace with no members (edge case from data cleanup)? Display gracefully with zero counts.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST provide a platform admin flag (`is_platform_admin`) on user accounts, independent of workspace roles.
- **FR-002**: System MUST enforce platform admin access control on all `/platform/api/*` backend endpoints, returning 403 for non-admin users.
- **FR-003**: System MUST enforce platform admin route guards on all `/platform/*` frontend routes, redirecting non-admin users.
- **FR-004**: System MUST display a platform dashboard with real-time KPI cards: total workspaces, total users, active users (24h), total records, storage used.
- **FR-005**: System MUST provide a paginated, searchable workspace list showing name, owner, member count, status, modules, and creation date.
- **FR-006**: System MUST allow platform admins to suspend and reactivate workspaces.
- **FR-007**: System MUST prevent users of suspended workspaces from accessing workspace data (login succeeds but workspace is blocked).
- **FR-008**: System MUST provide a paginated, searchable user list showing email, name, workspace memberships, and account status.
- **FR-009**: System MUST allow platform admins to disable and enable user accounts.
- **FR-010**: System MUST prevent disabled users from authenticating.
- **FR-011**: System MUST provide platform settings for: platform name, signup enabled/disabled, allowed email domains, default modules for new workspaces.
- **FR-012**: System MUST persist platform settings and apply them to relevant flows (signup, workspace creation).
- **FR-013**: System MUST prevent removal of the last platform admin.
- **FR-014**: System MUST include the platform admin flag in the JWT claims so the frontend can conditionally show the platform admin navigation link.
- **FR-015**: Platform admin UI MUST use the same theming system (CSS variables, dark/light mode) and i18n (EN/VI) as the main application.

### Key Entities

- **Platform Admin Flag**: A boolean attribute on User indicating platform-level administrative access. Independent of workspace membership or role.
- **Platform Settings**: A singleton configuration record storing platform-wide preferences (platform name, signup toggle, allowed domains, default modules).
- **Workspace Status**: An attribute on Workspace indicating whether the workspace is active or suspended, enforced at login/access time.
- **User Account Status**: An attribute on User indicating whether the account is enabled or disabled, enforced at authentication time.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Platform admin can view all workspaces and users within 2 seconds of page load, even with 100+ workspaces.
- **SC-002**: Suspending/activating a workspace takes effect immediately — affected users see the change on their next request.
- **SC-003**: Disabling a user account immediately prevents new logins (existing sessions may persist until token expiry).
- **SC-004**: 100% of `/platform/*` routes and `/platform/api/*` endpoints are inaccessible to non-platform-admin users.
- **SC-005**: Platform admin can search across all users by email and get results within 1 second.
- **SC-006**: Platform settings changes (signup toggle, allowed domains) take effect without requiring a server restart.
- **SC-007**: All platform admin pages render correctly in both light and dark themes and in both EN and VI locales.

## Assumptions

- The existing JWT-based authentication system will be extended (not replaced) to include the platform admin flag.
- Platform admin is a global flag on the user, not tied to any workspace. A user can be both a platform admin and a regular workspace member.
- The first platform admin will be designated by manually setting the flag in the database (or via a CLI/migration). There is no self-service "become platform admin" flow.
- Workspace suspension blocks access to workspace data but does not delete any data. Reactivation fully restores access.
- User disabling blocks authentication but does not remove the user from any workspaces. Re-enabling restores full access.
- Platform settings are stored in the `core` schema (shared across all tenants), not in any workspace schema.
- The platform admin area uses a separate layout (sidebar with platform navigation) distinct from the workspace layout.
- Pagination defaults to 20 items per page with standard offset-based pagination.
- Storage usage is calculated from the database (table sizes) and file upload directory, displayed as an approximation.
