# Feature Specification: AI Chatbot Navigation

**Feature Branch**: `015-ai-chatbot-navigate`  
**Created**: 2026-04-04  
**Status**: Draft  
**Input**: User description: "Fix AI chatbot navigation - add navigate_ui tool so chatbot can navigate users to app pages when asked"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Navigate to Module Pages (Priority: P1)

A user opens the AI chatbot and types "go to CRM" or "navigate to settings". The chatbot recognizes the navigation intent, determines the correct page route, navigates the browser to that page, and confirms the navigation in the chat with a brief message like "Navigated to CRM."

**Why this priority**: This is the core feature — without it, the chatbot feels broken when users ask for basic navigation help. Module pages and top-level destinations are the most common navigation requests.

**Independent Test**: Can be fully tested by typing "go to CRM" in the chatbot and verifying the browser navigates to the CRM dashboard page and the chatbot confirms it.

**Acceptance Scenarios**:

1. **Given** the user is on any page, **When** they type "navigate to CRM" in the chatbot, **Then** the app navigates to the CRM module page and the chatbot confirms "Navigated to CRM."
2. **Given** the user is on any page, **When** they type "go to settings", **Then** the app navigates to the Settings page and the chatbot confirms.
3. **Given** the user types "take me to workflows", **When** the chatbot processes the request, **Then** the app navigates to the Workflows list page.
4. **Given** the user types "open dashboard", **When** processed, **Then** the app navigates to the main dashboard.

---

### User Story 2 - Navigate to Object List Pages (Priority: P1)

A user asks the chatbot to navigate to a specific object list, such as "show me the people list" or "go to opportunities". The chatbot maps the object name to the correct route and navigates there.

**Why this priority**: Users frequently want to jump to specific data tables. The chatbot must understand object names from installed modules to be truly useful.

**Independent Test**: Can be tested by typing "show me companies" and verifying navigation to the companies list page.

**Acceptance Scenarios**:

1. **Given** the CRM module is installed, **When** the user types "show me companies", **Then** the app navigates to the companies object list page.
2. **Given** multiple modules are installed, **When** the user types "go to employees", **Then** the app navigates to the employees object list page.
3. **Given** the user uses a singular name like "go to company", **When** the chatbot processes it, **Then** it correctly resolves to the plural form and navigates to the list page.

---

### User Story 3 - Handle Invalid Navigation Requests (Priority: P2)

A user asks to navigate to a page that doesn't exist (e.g., "go to analytics"). The chatbot responds helpfully, explaining the page doesn't exist and suggesting available destinations.

**Why this priority**: Graceful error handling prevents user frustration and helps users discover what pages are available.

**Independent Test**: Can be tested by typing "go to analytics" (nonexistent) and verifying the chatbot responds with available pages instead of navigating to a broken route.

**Acceptance Scenarios**:

1. **Given** the user types "go to analytics" (nonexistent page), **When** the chatbot processes it, **Then** the chatbot responds with a message indicating the page was not found and lists some available destinations.
2. **Given** the user types a misspelled page name like "go to oppertunities", **When** the chatbot processes it, **Then** the chatbot attempts to find the closest match and navigates there, or suggests alternatives.

---

### Edge Cases

- What happens when the user asks to navigate to the page they're already on? The chatbot should still confirm the navigation (no special handling needed).
- Navigation requests are case-insensitive — "CRM", "crm", "Crm" all resolve the same way.
- If the chatbot panel is closed after triggering navigation, the navigation still completes since it's handled by the frontend hook.
- Navigation does not cause the chat history to reset — the conversation continues after navigation.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST provide a navigation tool to the AI chatbot that accepts a target destination and returns a route path for the frontend to navigate to.
- **FR-002**: The navigation tool MUST support: module dashboard pages, object list pages, settings pages, main dashboard, workflows list, and task inbox.
- **FR-003**: When the AI chatbot calls the navigation tool, the frontend MUST automatically navigate the browser to the returned route without a page reload.
- **FR-004**: After successful navigation, the chatbot MUST display a confirmation message to the user indicating where they were navigated to.
- **FR-005**: The navigation tool MUST return an error for unrecognized destinations, allowing the AI to respond helpfully.
- **FR-006**: Navigation MUST be case-insensitive — the tool must handle any casing of destination names.
- **FR-007**: The tool MUST dynamically resolve object names from installed module metadata to build correct object list routes.
- **FR-008**: The AI system prompt MUST include navigation tool documentation so the AI model knows when and how to use the tool.

### Key Entities

- **Navigation Target**: A destination within the app, characterized by a human-readable name and the corresponding route path.
- **Navigation Result**: The outcome of a navigation request, containing the resolved route path, page label, and success/failure status.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can navigate to any installed module or object page by asking the chatbot in natural language, with navigation completing within 1 second of the response.
- **SC-002**: The chatbot correctly resolves navigation requests that reference valid pages using common names, including module names and object names.
- **SC-003**: Invalid navigation requests result in a helpful response listing available destinations rather than a silent failure or generic error.
- **SC-004**: Navigation works seamlessly within the existing chat flow — no page reload, no chat state loss, no disruption to the conversation.

## Assumptions

- The AI chatbot already has a working tool-use loop (backend calls Claude API, executes tools, streams results to frontend via SSE).
- The frontend uses client-side routing, and programmatic navigation is available in the component tree where the chatbot hook is used.
- Module and object metadata is available on the backend to dynamically build the list of valid navigation targets.
- The navigation tool runs on the backend (route resolution) with the frontend handling the actual browser navigation based on the tool result.
- Navigation does not require any additional authentication or permission checks beyond the user's existing session.
