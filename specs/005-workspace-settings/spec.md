# Feature Spec: Workspace Settings Overhaul

**Branch**: `005-workspace-settings` | **Date**: 2026-04-03

## Problem Statement

The BPMS Settings section has 6 pages but workspace management is extremely thin. The General page is read-only (shows workspace name and email). Profile page is read-only. Now that we have multi-workspace support and Google OAuth, users cannot:

- Edit their workspace name, logo, timezone, or currency
- Edit their own profile (name)
- Change their password or see connected accounts (Google)
- See/switch between workspaces from settings
- Create new workspaces
- Leave a workspace they don't own
- Control appearance preferences from a dedicated page

## Goals

Restructure the Settings section into a professional, production-ready workspace management experience with 3 tiers of pages.

## User Stories

### US-1: Workspace General Settings
As a workspace **admin**, I want to edit my workspace's name, logo, timezone, default currency, and date format so that the workspace reflects my organization.

**Acceptance Criteria:**
- Editable workspace name with save button
- Logo upload (image URL for now, file upload later)
- Timezone selector (common timezones dropdown)
- Currency selector (USD, EUR, VND, etc.)
- Date format selector (DD/MM/YYYY, MM/DD/YYYY, YYYY-MM-DD)
- Danger zone: delete workspace (with confirmation, only if owner)
- Only admins/super_admins can edit; viewers/editors see read-only

### US-2: Account & Security
As a **user**, I want to edit my profile, change my password, and see my connected accounts so that I can manage my identity.

**Acceptance Criteria:**
- Edit first name, last name with save
- Change password (current + new + confirm) — hidden for Google-only users
- Connected accounts section showing Google linked status
- "Link Google Account" button for password-only users (uses same GSI flow)
- Displays email (read-only)

### US-3: Workspaces List
As a **user**, I want to see all workspaces I belong to, switch between them, create new ones, and leave workspaces I don't own.

**Acceptance Criteria:**
- List all workspaces with name, role, member count
- Current workspace highlighted
- Switch workspace button (reuses existing switchWorkspace mutation)
- "Create Workspace" button → modal (name input)
- "Leave Workspace" button (disabled for owners, confirmation dialog)
- Shows workspace creation date

### US-4: Appearance Settings
As a **user**, I want to configure theme (light/dark/system), language, and UI density from a dedicated settings page.

**Acceptance Criteria:**
- Theme toggle: Light / Dark / System (auto-detect)
- Language selector: EN / VI
- These replace the current sidebar footer controls (sidebar footer removed or simplified)
- Preferences persist in localStorage

### US-5: Settings Navigation Restructure
As a **user**, I want the settings sidebar organized into logical groups so I can find what I need.

**Acceptance Criteria:**
- Sidebar sections: ACCOUNT, WORKSPACE, DEVELOPER
- ACCOUNT: Profile & Security, Appearance
- WORKSPACE: General, Members, Modules, Workspaces
- DEVELOPER: Data Model, APIs & Webhooks
- Default route: /settings/general (not data-model)

## Non-Goals
- File upload for logo (URL input only for now)
- Billing/subscription page
- SSO/SAML configuration
- Audit log
- API key generation (future)

## Technical Notes
- Backend: new mutations for updateWorkspace, updateProfile, changePassword, createWorkspace, leaveWorkspace
- Frontend: restructure SettingsLayout sidebar, new/updated pages
- All new strings need EN + VI translations
- All pages must work in light + dark theme
- CSS variables only, no hardcoded colors
