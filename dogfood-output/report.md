# Dogfood Report: BPMS

| Field | Value |
|-------|-------|
| **Date** | 2026-03-31 |
| **App URL** | http://localhost:3001 |
| **Session** | bpms-dogfood |
| **Scope** | Settings pages, sidebar navigation, inline editing, overall UI/UX |

## Summary

| Severity | Count |
|----------|-------|
| Critical | 1 |
| High | 3 |
| Medium | 4 |
| Low | 2 |
| **Total** | **10** |

## Issues

### ISSUE-001: Modules page shows all modules as "Available" even when installed

| Field | Value |
|-------|-------|
| **Severity** | critical |
| **Category** | functional |
| **URL** | http://localhost:3001/settings/modules |
| **Repro Video** | N/A |

**Description**

The Settings > Modules page shows all 9 modules (CRM, HRM, Project, etc.) with status "Available" and "Install" buttons, even though ALL modules are installed and their objects are visible in the sidebar. The `availableModules` API query is not correctly detecting installed modules.

**Impact**: Clicking "Install" on an already-installed module will fail with "module already installed" error. Users cannot deactivate or manage modules.

![Modules page](screenshots/03-settings-modules.png)

---

### ISSUE-002: Dashboard says "CRM Dashboard" but shows ALL 47 objects from all modules

| Field | Value |
|-------|-------|
| **Severity** | high |
| **Category** | ux |
| **URL** | http://localhost:3001/crm |
| **Repro Video** | N/A |

**Description**

The main dashboard page title says "CRM Dashboard" and shows "47 object types available" — but it displays objects from ALL installed modules (HRM, Finance, Project, etc.), not just CRM. This is misleading. Either rename to "Dashboard" or filter to show only CRM objects.

![Dashboard](screenshots/01-dashboard.png)

---

### ISSUE-003: Dashboard object cards use generic database icon instead of module-specific icons

| Field | Value |
|-------|-------|
| **Severity** | medium |
| **Category** | visual |
| **URL** | http://localhost:3001/crm |
| **Repro Video** | N/A |

**Description**

Every object card on the dashboard shows the same generic database/table icon (gray cylinder). The manifests define specific Tabler icons per object (e.g., IconUser for Employee, IconTicket for Ticket), but the dashboard doesn't render them. Cards should show the metadata icon for visual distinction.

![Dashboard icons](screenshots/01-dashboard.png)

---

### ISSUE-004: Sidebar has no visual separator between module sections

| Field | Value |
|-------|-------|
| **Severity** | medium |
| **Category** | ux |
| **URL** | http://localhost:3001 |
| **Repro Video** | N/A |

**Description**

With 9 module sections and 42+ items, the sidebar is very long. While module section headers exist (CRM, HRM, PROJECTS, etc.), there's no visual separator (border/line) between sections, making it hard to distinguish where one module ends and another begins when scrolling.

![Sidebar](screenshots/07-employees-list.png)

---

### ISSUE-005: Breadcrumb shows "ings" (truncated "Settings") on Settings pages

| Field | Value |
|-------|-------|
| **Severity** | medium |
| **Category** | visual |
| **URL** | http://localhost:3001/settings/* |
| **Repro Video** | N/A |

**Description**

The breadcrumb at the top of Settings pages shows "ings" instead of "Settings" — the text is clipped by the content area. This happens because the breadcrumb segment is too close to the sidebar edge.

![Breadcrumb clipped](screenshots/02-settings-data-model.png)

---

### ISSUE-006: Employee "Company" and "Created By" columns show raw UUIDs

| Field | Value |
|-------|-------|
| **Severity** | high |
| **Category** | ux |
| **URL** | http://localhost:3001/objects/employees |
| **Repro Video** | N/A |

**Description**

The Employees list page shows "Company" and "Created By" columns with truncated UUID values (e.g., "1579eaae...", "ef9b1f1...") instead of human-readable names. These are RELATION fields that should display the linked record's name. The metadata engine returns raw UUIDs for relation fields instead of resolving them.

![UUID columns](screenshots/07-employees-list.png)

---

### ISSUE-007: Column headers not translated — show English "First Name", "Last Name" when locale is EN

| Field | Value |
|-------|-------|
| **Severity** | low |
| **Category** | content |
| **URL** | http://localhost:3001/objects/employees |
| **Repro Video** | N/A |

**Description**

Column headers like "First Name", "Last Name", "Primary Email" are generated from field name metadata via `snakeToLabel()`. While the translation helper `translateField()` was added, some compound field names (e.g., `nameFirstName` → `name_first_name`) don't have matching i18n keys because the prefix stripping logic in `snakeToLabel` removes "name" prefix, producing "First Name" — but the i18n key would be `name_first_name` which doesn't exist.

This is a low-priority cosmetic issue since the English labels are readable, but Vietnamese translation will fall back to English for these fields.

---

### ISSUE-008: Profile page fields look like inputs but are read-only — no visual distinction

| Field | Value |
|-------|-------|
| **Severity** | low |
| **Category** | ux |
| **URL** | http://localhost:3001/settings/profile |
| **Repro Video** | N/A |

**Description**

The Profile page shows First Name, Last Name, and Email in boxes that look like input fields (with borders) but are actually read-only display values. Users may try to click and type in them. Either add a "read-only" visual cue (gray background, no border) or make them editable.

![Profile page](screenshots/05-settings-profile.png)

---

### ISSUE-009: APIs page breadcrumb shows "Apis" instead of "APIs & Webhooks"

| Field | Value |
|-------|-------|
| **Severity** | medium |
| **Category** | content |
| **URL** | http://localhost:3001/settings/apis |
| **Repro Video** | N/A |

**Description**

The breadcrumb at the top shows "Apis" (auto-capitalized from route path) instead of the proper "APIs & Webhooks" label. The breadcrumb builder converts the URL path segment to Title Case, but "apis" → "Apis" is wrong.

![APIs breadcrumb](screenshots/06-settings-apis.png)

---

### ISSUE-010: Members page "Joined" column shows dash instead of actual date

| Field | Value |
|-------|-------|
| **Severity** | high |
| **Category** | functional |
| **URL** | http://localhost:3001/settings/members |
| **Repro Video** | N/A |

**Description**

The Members table "Joined" column shows a dash "—" for the workspace owner. The `listWorkspaceMembers` API likely doesn't return the `created_at` field, or the frontend isn't mapping it. Every member should show their join date.

![Members joined date](screenshots/04-settings-members.png)

---
