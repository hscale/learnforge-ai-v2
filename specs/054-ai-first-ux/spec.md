# Feature Specification: AI-First UX Redesign

**Feature Branch**: `054-ai-first-ux`  
**Created**: 2026-04-08  
**Status**: Draft  
**Input**: Transform BPMS from traditional sidebar+content layout into AI-first interface where AI chatbot is the primary interaction surface. Target users are busy professionals in factories, government, and infrastructure who need fast, hands-free operation.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - AI Chat as Default Home Screen (Priority: P1)

A factory floor manager logs into ISO BPMS on their tablet. Instead of a metrics dashboard, they land on a full-screen AI chat interface with a greeting ("Good morning, Minh"), their pending task/approval counts as tappable cards, and suggested quick actions. They tap "5 Pending Approvals" and the AI immediately shows the list. They say "Approve the first three" and it's done in seconds.

**Why this priority**: This is the fundamental shift from traditional BPMS to AI-first. Without this, the platform remains a conventional sidebar-driven app. Every other feature builds on this foundation.

**Independent Test**: Can be tested by logging in and verifying the AI chat page loads as default, shows greeting with metrics cards, and processes a quick action card tap end-to-end.

**Acceptance Scenarios**:

1. **Given** a logged-in user on any device, **When** they navigate to the root URL or click the logo, **Then** they see the AI Chat home screen (not the old dashboard).
2. **Given** the AI Chat home screen with no messages, **When** the page loads, **Then** a time-aware greeting with the user's first name appears, along with metric cards showing pending tasks, approvals, and overdue item counts fetched from the dashboard API.
3. **Given** metric cards are displayed, **When** the user taps "Pending Approvals (3)", **Then** the text "Show my pending approvals" is sent to the AI and results appear inline.
4. **Given** the AI chat is active, **When** the user types or speaks a request, **Then** the chat occupies the main content area at a comfortable reading width (max 720px centered) -- not a narrow side panel.

---

### User Story 2 - Collapsed Sidebar Navigation (Priority: P1)

A government official uses the desktop version daily. The sidebar is collapsed to icon-only (56px) by default, giving maximum space to the AI chat. When they need to navigate to a specific module (e.g., Procurement), they hover over the sidebar and it expands to show full labels. Clicking the AI chat icon returns them home.

**Why this priority**: The collapsed sidebar is co-dependent with P1 -- the AI chat needs the screen real estate that a collapsed sidebar provides. Together they form the minimum viable AI-first experience.

**Independent Test**: Can be tested by verifying the sidebar renders at 56px with icons only, expands on hover to show labels, and collapses back when the cursor leaves.

**Acceptance Scenarios**:

1. **Given** a desktop viewport (>768px), **When** the layout renders, **Then** the sidebar displays at 56px width showing only icons for each navigation item.
2. **Given** the collapsed sidebar, **When** the user hovers over it, **Then** it expands to full width (240px) with smooth animation showing labels, and collapses back when the cursor leaves.
3. **Given** the sidebar (collapsed or expanded), **When** the user clicks the AI chat icon (first item), **Then** they navigate to the AI Chat home screen.
4. **Given** the expanded sidebar on hover, **When** the user clicks any module link, **Then** they navigate to that page and the sidebar collapses back.

---

### User Story 3 - Quick Action Cards on Empty Chat (Priority: P2)

A highway project manager opens the app on their phone during a site visit. The AI chat screen shows six quick action cards below the greeting: "My Pending Tasks (12)", "Pending Approvals (3)", "Create Record", "Today's Summary", "Overdue Items (2)", and "Recent Activity". They tap "Overdue Items" and get an instant list they can act on.

**Why this priority**: Quick action cards transform the empty chat state from a blank text box into an actionable dashboard. They bridge the gap for users who don't know what to type.

**Independent Test**: Can be tested by clearing the chat session and verifying six cards render with live counts from the dashboard metrics API, and that tapping each sends the correct message to the AI.

**Acceptance Scenarios**:

1. **Given** the AI Chat home with no messages, **When** the page loads, **Then** six quick action cards render in a responsive grid below the greeting.
2. **Given** cards are displayed, **When** dashboard metrics return pendingTasks=12, pendingApprovals=3, overdueItems=2, **Then** those counts appear as badges on the respective cards.
3. **Given** overdueItems > 0, **When** the Overdue Items card renders, **Then** it uses a danger/warning visual style.
4. **Given** cards are displayed, **When** the user taps "Pending Approvals (3)", **Then** the message "Show my pending approvals" is sent to the AI chat.
5. **Given** the user has sent at least one message, **When** the chat has messages, **Then** the quick action cards are hidden (only the chat thread is visible).

---

### User Story 4 - Persistent Chat Access from Traditional Pages (Priority: P2)

A procurement officer navigates from the AI chat to a Purchase Orders list page to review details. They need to ask the AI about a vendor's history. Instead of navigating back to the chat home, they see a floating chat input bar at the bottom of the screen. They type their question there and the AI responds in a slide-out panel on the right, preserving their current page context.

**Why this priority**: Users must be able to access AI from anywhere, not just the home screen. Without persistent access, navigating away from the chat breaks the AI-first promise.

**Independent Test**: Can be tested by navigating to any traditional page and verifying the floating chat bar appears at the bottom, accepts input, and opens the AI panel with response -- all while the underlying page remains visible.

**Acceptance Scenarios**:

1. **Given** the user is on any page other than the AI Chat home, **When** the page renders, **Then** a floating chat input bar appears at the bottom of the screen.
2. **Given** the floating input bar, **When** the user types a message and presses Enter, **Then** an AI response panel slides in from the right and the message is processed.
3. **Given** the AI panel is open on a traditional page, **When** the user closes the panel, **Then** the floating input bar remains visible and the underlying page is undisturbed.
4. **Given** an active chat session, **When** the user navigates between pages, **Then** the chat history persists (same session).

---

### User Story 5 - Mobile-First AI Experience (Priority: P2)

A factory supervisor opens the app on their phone while wearing work gloves. The AI chat fills the entire screen with large touch targets. A prominent microphone button lets them speak their request hands-free. A bottom navigation bar provides quick access to: AI Chat (home), Tasks, Search, and Menu.

**Why this priority**: Many target users (factory, field) primarily use mobile devices in challenging conditions. The mobile experience must be purpose-built for these constraints, not just a responsive version of desktop.

**Independent Test**: Can be tested on a mobile viewport (375px) by verifying full-screen AI chat, bottom nav bar with 4 items, mic button at minimum 44px, and functional voice input.

**Acceptance Scenarios**:

1. **Given** a mobile viewport (<768px), **When** the layout renders, **Then** the desktop sidebar is hidden and a bottom navigation bar appears with 4 items: AI Chat, Tasks, Search, Menu.
2. **Given** mobile layout, **When** the AI Chat tab is active, **Then** the chat fills the full screen above the bottom nav bar.
3. **Given** mobile layout, **When** the user taps the microphone button, **Then** voice recognition activates with a prominent visual indicator, and all touch targets are at least 44x44px.
4. **Given** mobile layout, **When** the user taps "Menu" in the bottom nav, **Then** a full-screen overlay shows all sidebar navigation items.

---

### User Story 6 - Command Palette AI Fallback (Priority: P3)

A power user presses Cmd+K and types "show me all overdue invoices". The command palette finds no exact match in its action list. Instead of showing "No results", it offers "Ask AI: show me all overdue invoices" as the first suggestion. The user presses Enter, the command palette closes, and the query is sent to the AI chat.

**Why this priority**: This enhances the existing keyboard-first workflow without disrupting it. It's a low-effort integration that makes the command palette an AI entry point for power users.

**Independent Test**: Can be tested by opening Cmd+K, typing a natural language query that matches no commands, and verifying the AI fallback option appears and sends the query to the chat.

**Acceptance Scenarios**:

1. **Given** the command palette is open, **When** the user types text that matches no existing commands, **Then** an "Ask AI" option appears as the first/only result.
2. **Given** the "Ask AI" option is shown, **When** the user selects it (Enter or click), **Then** the command palette closes, the user is navigated to the AI Chat home (if not already there), and the query is sent as a chat message.
3. **Given** the command palette has both matching commands and the AI option, **When** results render, **Then** matched commands appear first and the AI option appears last as a fallback.

---

### Edge Cases

- What happens when the AI backend is unavailable? Quick action cards still show metric counts (fetched from dashboard API), and the chat input displays a connection error message with retry option.
- What happens when the user has no pending tasks or approvals? Cards show "0" counts with muted styling, and suggested prompts shift to creation actions ("Create a new task", "Start a workflow").
- What happens on extremely narrow screens (<320px)? Quick action cards stack to single column, bottom nav icons shrink but remain above 44px minimum.
- What happens when the user rapidly navigates between pages? Chat session persists via session storage; the floating input bar re-renders without losing draft text.
- What happens when voice recognition is unsupported (e.g., Firefox on Linux)? The microphone button is hidden; text input remains fully functional.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST render the AI Chat interface as the default authenticated landing page (replacing the dashboard redirect).
- **FR-002**: System MUST display the AI chat in the main content area at a comfortable reading width (max 720px centered) -- not as a narrow side panel.
- **FR-003**: System MUST show a time-aware greeting with the user's first name when the chat has no messages (e.g., "Good morning, Minh").
- **FR-004**: System MUST display six quick action cards on the empty chat state, each showing live metric counts from the dashboard API.
- **FR-005**: System MUST send a predefined message to the AI when a quick action card is tapped.
- **FR-006**: System MUST hide quick action cards once the user has sent at least one message in the current session.
- **FR-007**: System MUST render the sidebar collapsed to icon-only width (56px) by default on desktop viewports.
- **FR-008**: System MUST expand the sidebar to full width (240px) on hover with a smooth transition, and collapse on mouse-leave.
- **FR-009**: System MUST place an AI Chat icon as the first sidebar item that navigates to the AI Chat home.
- **FR-010**: System MUST display a floating chat input bar at the bottom of every non-chat page for persistent AI access.
- **FR-011**: System MUST open the existing AI side panel when a message is sent from the floating input bar.
- **FR-012**: System MUST preserve the chat session (conversation history) across page navigations within the same browser session.
- **FR-013**: System MUST render a bottom navigation bar on mobile viewports (<768px) with four items: AI Chat, Tasks, Search, Menu.
- **FR-014**: System MUST hide the desktop sidebar and topbar on mobile, replacing them with the bottom nav bar.
- **FR-015**: System MUST ensure all interactive elements on mobile are at least 44x44px touch targets.
- **FR-016**: System MUST show a prominently placed microphone button on mobile for voice input.
- **FR-017**: System MUST add an "Ask AI" fallback option to the command palette when no commands match the user's input.
- **FR-018**: System MUST use the i18n system (t() function) for all user-facing strings introduced by this feature.
- **FR-019**: System MUST use existing CSS variables for all colors and styling -- no hardcoded hex values.
- **FR-020**: System MUST preserve all existing navigation routes and page functionality (sidebar items remain accessible).

### Key Entities

- **Quick Action Card**: Represents a tappable shortcut on the empty chat screen. Attributes: label (i18n key), metric count (from dashboard API), icon (SVG), message (text sent to AI on tap), style variant (default/danger).
- **Chat Session**: Existing conversation state managed by useAIChat hook. Persisted in session storage and server-side. Survives page navigation.
- **Floating Chat Bar**: A persistent input element on non-chat pages. Attributes: input text (draft preserved across renders), expanded state (collapsed bar vs. open panel).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users land on the AI Chat screen within 1 second of login -- zero extra clicks required to start interacting with AI.
- **SC-002**: A new user can complete their first meaningful action (view tasks, approve an item, create a record) within 30 seconds of landing, using only the quick action cards or voice input.
- **SC-003**: The AI chat interface is accessible from any page in the application in under 2 seconds (via floating bar, keyboard shortcut, or sidebar icon).
- **SC-004**: On mobile devices, all interactive elements meet the 44px minimum touch target size, and voice input activates in under 1 second.
- **SC-005**: The sidebar in collapsed state occupies no more than 56px of horizontal space, reclaiming at least 184px for the main content area compared to the current 240px sidebar.
- **SC-006**: Quick action cards display accurate, real-time metric counts that match the dashboard API within the same page load.
- **SC-007**: Chat session history persists across at least 10 consecutive page navigations without data loss.
- **SC-008**: 90% of common BPMS tasks (view records, approve items, create entries, check status) can be initiated from the AI chat without navigating to traditional pages.

## Assumptions

- Users have an existing account and have completed onboarding (module installation). The AI chat home replaces the dashboard, not the onboarding flow.
- The existing AI backend (/ai/chat endpoint) and all 17 AI tools remain unchanged. This feature only modifies the frontend presentation layer.
- The existing useAIChat hook, AIChatPanel, and AIChatMessage components are reused and extended -- not rewritten.
- The dashboard metrics API (dashboardMetrics GraphQL query) is the data source for quick action card counts.
- Voice input/output features (SpeechRecognition, TTS) continue to use existing implementations.
- No new backend endpoints or database changes are required. All changes are frontend-only.
- The existing command palette (CommandPalette.tsx) is extended with the AI fallback, not replaced.
- Dark/light theme support is maintained through existing CSS variable system.
- The existing mobile sidebar (hamburger menu) is replaced by the new bottom navigation bar on mobile viewports.
