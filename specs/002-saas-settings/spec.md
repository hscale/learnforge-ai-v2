# Feature Specification: SaaS Settings — Modules, Members, Roles

**Feature Branch**: `002-saas-settings`
**Created**: 2026-03-31
**Status**: Draft
**Input**: "SaaS multi-tenancy: settings modules management, member invite/role management"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Module Management in Settings (Priority: P1)

A workspace admin navigates to Settings > Modules and sees a list of all available modules (HRM, Project, Finance, etc.) with their installation status. They can install a module with one click, see it immediately appear in the sidebar, and deactivate modules they don't need.

**Why this priority**: Without a UI for module management, admins must use API calls to install modules. This is the #1 blocker for self-service onboarding.

**Independent Test**: Navigate to Settings > Modules, install HRM module, verify it appears in sidebar. Deactivate it, verify objects disappear from sidebar.

**Acceptance Scenarios**:

1. **Given** a workspace with only CRM installed, **When** the admin opens Settings > Modules, **Then** they see CRM as "Installed" and 7 other modules as "Available" with install buttons.
2. **Given** the Modules page is open, **When** the admin clicks "Install" on HRM, **Then** HRM installs within 5 seconds, status changes to "Installed", and HRM objects appear in the sidebar without page reload.
3. **Given** HRM is installed, **When** the admin clicks "Deactivate" on HRM, **Then** HRM objects disappear from the sidebar but data is preserved (can be reactivated later).
4. **Given** a module has dependencies (e.g., Finance needs CRM for Invoice→Company), **When** the admin views Finance, **Then** it shows "Requires: CRM" and the install button is enabled only if CRM is installed.

---

### User Story 2 - Member Management in Settings (Priority: P2)

A workspace admin navigates to Settings > Members and sees the current team. They can invite new members by email, change member roles, and remove members from the workspace.

**Why this priority**: A SaaS product that can't invite team members is unusable for any team larger than one person. This enables collaborative use.

**Independent Test**: Invite a member by email, verify they appear in the members list with "Pending" status. Change a member's role, verify it updates.

**Acceptance Scenarios**:

1. **Given** the admin opens Settings > Members, **When** they see the members list, **Then** each member shows name, email, role, status, and join date.
2. **Given** the members page, **When** the admin clicks "Invite Member" and enters an email + role, **Then** an invitation record is created and the invitee appears with status "PENDING".
3. **Given** a pending invitation, **When** the invitee signs up with that email, **Then** they are automatically added to the workspace with the assigned role, and their status changes to "ACTIVE".
4. **Given** an active member, **When** the admin changes their role from "member" to "admin", **Then** the role updates immediately and the member's next API request reflects the new role.
5. **Given** an active member (not the owner), **When** the admin clicks "Remove", **Then** the member is removed from the workspace and can no longer access it.

---

### User Story 3 - Role-Based Access Control (Priority: P3)

The workspace supports four roles with different permission levels: Owner, Admin, Editor, Viewer. Permissions are enforced on every API request, not just displayed in the UI.

**Why this priority**: Without role enforcement, any workspace member can delete any record. This is a security requirement for any SaaS product.

**Independent Test**: Create a member with "viewer" role, attempt to create a record via API, verify it's rejected with a permission error.

**Acceptance Scenarios**:

1. **Given** the system defines 4 roles (Owner/Admin/Editor/Viewer), **When** a Viewer tries to create a record, **Then** the API returns a "permission denied" error.
2. **Given** an Editor role, **When** they try to delete a record, **Then** the API rejects it (Editors can create and update but not delete).
3. **Given** an Admin role, **When** they try to remove the Owner, **Then** the API rejects it (Owner cannot be removed).
4. **Given** Settings pages, **When** a Viewer navigates to Settings, **Then** they can only see Profile — no access to Data Model, Members, or Modules.

---

### Edge Cases

- What happens when the last admin tries to leave the workspace? MUST be rejected — every workspace needs at least one admin/owner.
- What happens if an invited email already has an account? They should be auto-added to the workspace on next login.
- What happens if a module is deactivated while records exist? Data MUST be preserved — deactivation hides objects from UI/API but doesn't drop tables.
- Can a deactivated module be reactivated? Yes, all data should reappear.
- What happens if you try to deactivate CRM while Finance (Invoice→Company) depends on it? Show a warning listing dependent modules.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Settings > Modules page MUST show all available modules with install status (Available/Installed/Deactivated).
- **FR-002**: Admin MUST be able to install any available module with a single click via the `/metadata` installModule API.
- **FR-003**: Admin MUST be able to deactivate an installed module. Deactivation sets `is_active=false` on all module objects in metadata — hides from sidebar/API but preserves data.
- **FR-004**: Admin MUST be able to reactivate a deactivated module, restoring all objects to active state.
- **FR-005**: Module dependencies MUST be shown (e.g., Finance requires CRM for cross-module relations). Installation of a module with unmet dependencies MUST show a warning.
- **FR-006**: Settings > Members page MUST show all workspace members with name, email, role, status, and join date.
- **FR-007**: Admin MUST be able to invite a new member by email with a selected role. The invitation creates a record in `core.workspace_invitation`.
- **FR-008**: When an invited user signs up or logs in with the invited email, they MUST be automatically added to the workspace with the assigned role.
- **FR-009**: Admin MUST be able to change any member's role (except downgrading the Owner).
- **FR-010**: Admin MUST be able to remove a member from the workspace (except the Owner). Removal sets `deleted_at` on the `user_workspace` record.
- **FR-011**: The system MUST support 4 roles: Owner (workspace creator, cannot be removed), Admin (full access except owner actions), Editor (CRUD on records, no settings access), Viewer (read-only).
- **FR-012**: Permission enforcement MUST happen on every GraphQL mutation. Viewers cannot create/update/delete. Editors cannot delete. Only Admin/Owner can access Settings mutations.
- **FR-013**: The Owner role MUST be unique per workspace — only one user can be Owner.

### Key Entities

- **WorkspaceInvitation**: A pending invitation to join a workspace. Attributes: email, role, workspace, invitedBy, status (PENDING/ACCEPTED/EXPIRED), token (unique), expiresAt.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Module install/deactivate/reactivate actions complete in under 3 seconds with immediate sidebar update.
- **SC-002**: All 8 modules manageable from the Settings > Modules page without API calls or restarts.
- **SC-003**: Members can be invited, role-changed, and removed entirely from the Settings > Members page.
- **SC-004**: A Viewer role member cannot create, update, or delete any record via the API.
- **SC-005**: Deactivating a module preserves all data — reactivation restores it fully.

## Assumptions

- The existing `metadata.object_metadata.is_active` field controls whether objects appear in the sidebar and are queryable.
- The existing `core.user_workspace` table supports the role system with a TEXT column.
- Module deactivation doesn't require dropping tables — just setting `is_active=false` on metadata objects.
- The invitation flow uses email matching (not invitation links with tokens) for simplicity in v1.
- Permission enforcement is at the GraphQL handler level, not database level.
