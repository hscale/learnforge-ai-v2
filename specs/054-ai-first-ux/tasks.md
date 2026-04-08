# Tasks: AI-First UX Redesign

**Input**: Design documents from `/specs/054-ai-first-ux/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, quickstart.md

**Tests**: Not explicitly requested. No test tasks generated. Build verification via `npx vite build`.

**Organization**: Tasks grouped by user story for independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2)
- Paths are relative to repository root

---

## Phase 1: Setup

**Purpose**: i18n keys, shared types, and route scaffolding

- [x] T001 Add all new i18n translation keys to `app/src/i18n/en.json` (ai_home, ai_greeting_morning, ai_greeting_afternoon, ai_greeting_evening, ai_quick_action_tasks, ai_quick_action_approvals, ai_quick_action_create, ai_quick_action_summary, ai_quick_action_overdue, ai_quick_action_activity, ai_ask_ai, floating_chat_placeholder, mobile_nav_chat, mobile_nav_tasks, mobile_nav_search, mobile_nav_menu)
- [x] T002 [P] Add matching Vietnamese translations to `app/src/i18n/vi.json`
- [x] T003 [P] Add `/ai` route to `app/src/App.tsx` — import lazy AIHomePage, wrap in ProtectedRoute + Layout, change default redirect from `/dashboard` to `/ai`

**Checkpoint**: Routes compile, i18n keys exist. `npx vite build` passes.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Collapsed sidebar and Layout refactor that all user stories depend on

**CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Refactor sidebar in `app/src/components/Layout.tsx` — change default width from 240px to 56px collapsed state. Hide `.nav-label` spans (opacity:0, width:0). Show only icons. Add `sidebar-collapsed` CSS class.
- [x] T005 Add hover-expand behavior to sidebar in `app/src/components/Layout.tsx` — on mouseenter set sidebar to 240px with transition, show labels (opacity:1). On mouseleave collapse back to 56px. Use CSS transition (width 0.2s ease, opacity 0.15s).
- [x] T006 Add collapsed sidebar CSS to `app/src/index.css` — `.sidebar` default 56px width, `.sidebar:hover` 240px, `.nav-label` opacity/width transitions, `.sidebar-brand` text hidden in collapsed state, tooltip on collapsed icons.
- [x] T007 Add AI Chat as first sidebar nav item in `app/src/components/Layout.tsx` — insert NavLink to `/ai` before Dashboard with AI bot SVG icon (reuse existing bot icon from topbar). Show as active when on /ai route.

**Checkpoint**: Sidebar renders at 56px with icons, expands on hover to 240px with labels, AI Chat link works. Build passes.

---

## Phase 3: User Story 1 - AI Chat as Default Home Screen (Priority: P1) MVP

**Goal**: AI chat fills the main content area as the default landing page with time-aware greeting.

**Independent Test**: Login and verify landing on /ai with greeting showing user's name and time-appropriate message. Chat input centered at max 720px. Sending a message works end-to-end.

### Implementation for User Story 1

- [x] T008 [P] [US1] Create `app/src/components/AIGreeting.tsx` — time-aware greeting component. Compute morning/afternoon/evening from current hour. Display "Good morning, {firstName}" using t() for greeting keys and useAuth() for user name. Render as centered header with subtle styling.
- [x] T009 [US1] Create `app/src/pages/AIHomePage.tsx` — full-page AI chat. Import useAIChat hook, AIChatMessage, AIGreeting. Layout: centered container (max-width:720px, margin:0 auto). When messages empty: show AIGreeting. Chat messages list with same rendering as AIChatPanel (reuse AIChatMessage). Input area at bottom with textarea, send button, mic button. Include voice input (reuse useSpeechRecognition from AIChatPanel). Wire send/receive via useAIChat hook with onNavigate for navigate_ui tool.
- [x] T010 [US1] Add AI home page CSS to `app/src/index.css` — `.ai-home` container (max-width:720px, margin:0 auto, height:100%, display:flex, flex-direction:column), `.ai-home-messages` (flex:1, overflow-y:auto), `.ai-home-input` (flex-shrink:0, padding), `.ai-home-greeting` (text-align:center, padding-top). All using CSS variables.
- [x] T011 [US1] Remove old FAB button and topbar AI toggle from `app/src/components/Layout.tsx` when on /ai route — conditionally render the floating AI FAB and topbar AI button only when NOT on the /ai route (since AI is now the main page content).

**Checkpoint**: Login redirects to /ai. Greeting shows. Chat works full-width centered. Build passes. Light+dark themes verified.

---

## Phase 4: User Story 2 - Collapsed Sidebar Navigation (Priority: P1)

**Goal**: Sidebar collapsed by default with smooth hover-expand. AI Chat icon as home button.

**Independent Test**: Desktop viewport shows 56px sidebar. Hover expands to 240px. Click AI Chat icon navigates to /ai. Click module link navigates and collapses.

Note: Most implementation done in Phase 2 (foundational). This phase handles refinements.

### Implementation for User Story 2

- [x] T012 [P] [US2] Refine sidebar brand area in `app/src/components/Layout.tsx` — in collapsed state show only the logo icon (24x24 SVG), hide workspace name text. On hover show full brand with workspace name.
- [x] T013 [P] [US2] Add sidebar search button behavior in `app/src/components/Layout.tsx` — in collapsed state show only magnifying glass icon. On hover show full "Search" text + Cmd+K shortcut.
- [x] T014 [US2] Add sidebar badge visibility in collapsed state in `app/src/components/Layout.tsx` — ensure inbox count badges remain visible on collapsed sidebar icons (position:absolute on the icon, not on the label).
- [x] T015 [US2] Add collapsed sidebar CSS refinements to `app/src/index.css` — `.sidebar .sidebar-badge` absolute positioning for collapsed state, `.sidebar .sidebar-brand` collapsed layout, `.sidebar .sidebar-search` collapsed layout, `.sidebar .sidebar-section` text hidden in collapsed state, smooth transitions for all elements.

**Checkpoint**: Sidebar is fully functional in both collapsed and expanded states. All icons visible, badges positioned correctly. Build passes.

---

## Phase 5: User Story 3 - Quick Action Cards (Priority: P2)

**Goal**: Six tappable metric cards on empty chat state that send predefined messages to AI.

**Independent Test**: Clear chat session. Verify 6 cards render with live counts. Tap a card and verify message sent to AI.

### Implementation for User Story 3

- [x] T016 [P] [US3] Create `app/src/components/QuickActionCards.tsx` — component accepting metrics object and onAction callback. Define 6 cards: pending tasks (IconCheckbox), pending approvals (IconCircleCheck), create record (IconPlus or similar), today's summary (IconCalendar), overdue items (IconAlertTriangle, danger variant), recent activity (IconActivity). Each card renders: icon, label (t() key), count badge (if metric > 0), danger style if variant=danger and count > 0. Grid layout: 2 columns on mobile, 3 columns on desktop. On click: call onAction(card.message).
- [x] T017 [US3] Integrate QuickActionCards into `app/src/pages/AIHomePage.tsx` — fetch dashboardMetrics query on mount (reuse from DashboardPage). Pass metrics to QuickActionCards. Show cards only when messages array is empty. On card action: call sendMessage(text). Hide cards when messages.length > 0.
- [x] T018 [US3] Add QuickActionCards CSS to `app/src/index.css` — `.quick-action-grid` (display:grid, gap:12px, grid-template-columns: repeat(auto-fit, minmax(160px, 1fr))), `.quick-action-card` (padding:16px, border-radius:10px, border:1px solid var(--border), background:var(--bg-card), cursor:pointer, transition), `.quick-action-card:hover` (border-color:var(--primary), background:var(--primary-light)), `.quick-action-card--danger` (border-color:var(--danger)), `.quick-action-badge` (font-size:24px, font-weight:700).

**Checkpoint**: Empty chat shows 6 cards with live metrics. Tapping sends message. Cards hide after first message. Dark/light themes work.

---

## Phase 6: User Story 4 - Persistent Chat Access (Priority: P2)

**Goal**: Floating chat input bar at bottom of every non-chat page. Opens AI side panel on message send.

**Independent Test**: Navigate to /objects/companies. Verify floating bar at bottom. Type message, press Enter. AI panel slides in with response.

### Implementation for User Story 4

- [x] T019 [P] [US4] Create `app/src/components/FloatingChatBar.tsx` — fixed-position input bar (position:fixed, bottom:0, left:56px for collapsed sidebar, right:0, z-index:100). Contains: textarea (single row), send button, mic button. On send: call a callback prop (onSendMessage). On focus: subtle expand animation. Keyboard shortcut hint (Cmd+Shift+A).
- [x] T020 [US4] Integrate FloatingChatBar into `app/src/components/Layout.tsx` — render FloatingChatBar when current route is NOT /ai. On send message from floating bar: open AIChatPanel (set aiChatOpen=true) and send message via a shared mechanism (custom event 'bpms-ai-send' with message payload, or pass sendMessage from useAIChat).
- [x] T021 [US4] Wire FloatingChatBar to AIChatPanel in `app/src/components/Layout.tsx` — lift useAIChat hook to Layout level so both FloatingChatBar and AIChatPanel share the same chat session. Pass sendMessage to FloatingChatBar. When FloatingChatBar sends a message, auto-open AIChatPanel.
- [x] T022 [US4] Add FloatingChatBar CSS to `app/src/index.css` — `.floating-chat-bar` (position:fixed, bottom:0, left:56px, right:0, padding:8px 16px, background:var(--bg-card), border-top:1px solid var(--border), z-index:100, display:flex, align-items:center, gap:8px, box-shadow:var(--shadow)), responsive adjustments for sidebar hover state.

**Checkpoint**: Floating bar visible on non-AI pages. Sending opens panel. Chat session shared. Build passes.

---

## Phase 7: User Story 5 - Mobile-First AI Experience (Priority: P2)

**Goal**: Bottom navigation bar on mobile. Full-screen AI chat. Large touch targets. Prominent mic button.

**Independent Test**: Set viewport to 375px. Verify bottom nav with 4 items. AI chat fills screen. Mic button >= 44px. Menu opens overlay.

### Implementation for User Story 5

- [x] T023 [P] [US5] Create `app/src/components/MobileBottomNav.tsx` — fixed bottom bar (position:fixed, bottom:0, left:0, right:0, height:56px). Four items: AI Chat (bot icon, links to /ai), Tasks (inbox icon, links to /tasks with badge), Search (search icon, dispatches Cmd+K event), Menu (menu icon, toggles mobile menu overlay). Active item highlighted. All touch targets min 44x44px.
- [x] T024 [US5] Integrate MobileBottomNav into `app/src/components/Layout.tsx` — render MobileBottomNav only on mobile (<768px). Hide desktop sidebar, topbar, and floating chat bar on mobile. Add padding-bottom to content area to account for bottom nav height. Replace existing hamburger menu with Menu tab in bottom nav.
- [x] T025 [US5] Add mobile-specific AI home adjustments to `app/src/pages/AIHomePage.tsx` — on mobile: full-width chat (no max-width constraint), larger mic button (48px), larger send button, padding-bottom for bottom nav clearance.
- [x] T026 [US5] Add mobile CSS to `app/src/index.css` — `.mobile-bottom-nav` styles (height:56px, display:grid, grid-template-columns:repeat(4,1fr), background:var(--bg-sidebar), border-top:1px solid var(--border)), `.mobile-nav-item` (min-height:44px, min-width:44px), media query @media(max-width:768px) to show bottom nav + hide sidebar/topbar/floating bar, `.mobile-menu-overlay` (position:fixed, inset:0, background:var(--bg-card), z-index:200, overflow-y:auto).
- [x] T027 [US5] Update existing mobile media queries in `app/src/index.css` — remove or disable the old hamburger button and sidebar-mobile styles below 768px. Ensure no conflicts between old mobile sidebar and new bottom nav.

**Checkpoint**: Mobile viewport shows bottom nav, full-screen chat, large touch targets. Menu overlay works. No style conflicts.

---

## Phase 8: User Story 6 - Command Palette AI Fallback (Priority: P3)

**Goal**: "Ask AI" option appears in command palette when no commands match.

**Independent Test**: Press Cmd+K, type "show overdue invoices". Verify "Ask AI" option appears. Select it. Verify navigation to /ai and message sent.

### Implementation for User Story 6

- [x] T028 [US6] Add AI fallback to `app/src/components/CommandPalette.tsx` — when filtered results are empty (or as last item always), add an "Ask AI: {query}" option with AI bot icon. On select: navigate to /ai, dispatch custom event 'bpms-ai-send' with the query text, close palette.
- [x] T029 [US6] Handle incoming AI query in `app/src/pages/AIHomePage.tsx` — listen for 'bpms-ai-send' custom event. On receive: call sendMessage with event payload. Also check URL search params for ?q= on mount (alternative mechanism from command palette).

**Checkpoint**: Command palette shows AI fallback. Selecting it navigates and sends query. Build passes.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Final verification, dark theme parity, edge cases

- [x] T030 Verify dark theme for all new components — AIHomePage, QuickActionCards, FloatingChatBar, MobileBottomNav, collapsed sidebar. Check every new CSS class has proper dark mode values via CSS variables.
- [x] T031 [P] Verify onboarding redirect still works in `app/src/pages/AIHomePage.tsx` — ensure the onboarding check from DashboardPage is replicated (redirect to /onboarding if needsOnboarding is true).
- [x] T032 [P] Remove or update old dashboard redirect references — update any hardcoded `/dashboard` redirects in the codebase to `/ai` (check App.tsx, useAuth, workspace switch handler in Layout.tsx).
- [x] T033 Run `npx vite build` and verify zero errors, zero TypeScript warnings, bundle size <500KB gzipped.
- [x] T034 Manual browser verification per quickstart.md checklist — desktop (collapsed sidebar, AI home, floating bar, Cmd+K) and mobile (bottom nav, full-screen chat, voice, menu overlay) in both light and dark themes.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No dependencies — start immediately
- **Phase 2 (Foundational)**: Depends on Phase 1 — BLOCKS all user stories
- **Phase 3 (US1)**: Depends on Phase 2 — MVP, do first
- **Phase 4 (US2)**: Depends on Phase 2 — can parallel with US1 (different files)
- **Phase 5 (US3)**: Depends on Phase 3 (US1) — extends AIHomePage
- **Phase 6 (US4)**: Depends on Phase 2 — modifies Layout.tsx (sequence after US2)
- **Phase 7 (US5)**: Depends on Phase 2 — can parallel with US4 (different component)
- **Phase 8 (US6)**: Depends on Phase 3 (US1) — needs /ai route and AIHomePage event handling
- **Phase 9 (Polish)**: Depends on all phases complete

### User Story Dependencies

- **US1 (P1)**: Independent after foundational. Creates AIHomePage (core component).
- **US2 (P1)**: Independent after foundational. Refines Layout sidebar.
- **US3 (P2)**: Depends on US1 (adds cards to AIHomePage).
- **US4 (P2)**: Independent after foundational. Modifies Layout (sequence with US2 recommended).
- **US5 (P2)**: Independent after foundational. New component + Layout mobile changes.
- **US6 (P3)**: Depends on US1 (needs AIHomePage event handler).

### Parallel Opportunities

- T001 + T002 (i18n files) can run in parallel
- T008 (AIGreeting) can run in parallel with T009 preparation
- T012 + T013 (sidebar refinements) can run in parallel
- T016 (QuickActionCards) can start while T009 is in progress
- T019 (FloatingChatBar) + T023 (MobileBottomNav) can run in parallel
- T028 (CommandPalette) is fully independent of T023-T027

---

## Parallel Example: User Story 1

```bash
# Launch parallel tasks for User Story 1:
Task: "Create AIGreeting component in app/src/components/AIGreeting.tsx"
# Then sequentially:
Task: "Create AIHomePage in app/src/pages/AIHomePage.tsx (depends on AIGreeting)"
Task: "Add AI home page CSS to app/src/index.css"
Task: "Update Layout.tsx to hide FAB/topbar AI button on /ai route"
```

---

## Implementation Strategy

### MVP First (User Stories 1 + 2 Only)

1. Complete Phase 1: Setup (i18n keys + route)
2. Complete Phase 2: Foundational (collapsed sidebar)
3. Complete Phase 3: US1 - AI Chat Home (core experience)
4. Complete Phase 4: US2 - Sidebar refinements
5. **STOP and VALIDATE**: Login, land on AI chat, sidebar collapsed, chat works
6. Deploy/demo if ready — this IS the AI-first transformation

### Incremental Delivery

1. Setup + Foundational -> Foundation ready
2. US1 + US2 -> AI-first core (MVP!)
3. US3 -> Quick action cards (actionable empty state)
4. US4 -> Floating chat bar (persistent AI access)
5. US5 -> Mobile bottom nav (mobile-first experience)
6. US6 -> Command palette fallback (power users)
7. Polish -> Dark theme, edge cases, build verification

---

## Notes

- All 34 tasks, frontend-only (no backend changes)
- 6 new component files, 5 modified files, 2 i18n files
- No new npm dependencies required
- Every CSS addition uses CSS variables — no hardcoded colors
- Every user string uses t() i18n function
- Commit after each phase checkpoint
