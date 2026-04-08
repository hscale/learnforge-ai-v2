# Research: AI-First UX Redesign

**Branch**: `054-ai-first-ux` | **Date**: 2026-04-08

## R1: Collapsed Sidebar Pattern

**Decision**: CSS-only collapsed sidebar using width transition + overflow:hidden, with hover-expand via `:hover` pseudo-class on the sidebar container.

**Rationale**: No JavaScript timers or state management needed. CSS transitions are hardware-accelerated and provide smooth 56px <-> 240px animation. The `.nav-label` spans are hidden via `opacity:0` in collapsed state and `opacity:1` on hover, avoiding layout jumps. This pattern is used by VS Code, GitHub, and Linear.

**Alternatives considered**:
- JavaScript-driven state with useState: Rejected — adds re-render overhead and complexity for a purely visual change.
- CSS `display:none` for labels: Rejected — causes layout jump. Opacity + width transition is smoother.
- Pin/unpin toggle: Deferred to future — users can toggle sidebar expanded state as a follow-up if needed.

## R2: AI Chat as Full Page vs. Side Panel

**Decision**: Create a new `AIHomePage.tsx` that renders the chat interface in the main content area (max-width: 720px, centered). The existing `AIChatPanel` side panel is preserved for use on other pages. The AIHomePage reuses `useAIChat` hook and `AIChatMessage` component directly.

**Rationale**: Rewriting AIChatPanel to support both modes would create dual-responsibility complexity. A dedicated page component is simpler, testable independently, and follows the existing page pattern (like DashboardPage, RecordListPage).

**Alternatives considered**:
- Modifying AIChatPanel with a `mode` prop ("full" vs "panel"): Rejected — violates single responsibility. The panel is optimized for 380px width; full-page needs different layout.
- Embedding AIChatPanel in a wrapper: Rejected — the panel has its own header, close button, and animation that don't apply in full-page mode.

## R3: Floating Chat Bar Pattern

**Decision**: A fixed-position input bar at the bottom of the viewport (position:fixed, bottom:0, left:sidebar-width, right:0, z-index:100). Clicking/typing opens the existing AIChatPanel as a side panel overlay. The floating bar is rendered in Layout.tsx, hidden on the /ai route and on mobile.

**Rationale**: Fixed positioning keeps the bar visible during scroll without affecting page content flow. Reusing AIChatPanel for responses means zero duplication of chat rendering logic.

**Alternatives considered**:
- Inline chat within each page: Rejected — too invasive, would require modifying every page component.
- Bottom sheet (mobile-style): Rejected on desktop — bottom sheet is a mobile pattern. The floating bar is desktop-specific.

## R4: Mobile Bottom Navigation

**Decision**: A new `MobileBottomNav.tsx` component rendered in Layout.tsx, visible only below 768px. Four items: AI Chat (/ai), Tasks (/tasks), Search (triggers Cmd+K palette), Menu (opens full-screen overlay with sidebar navigation). The existing mobile hamburger menu and sidebar-mobile are replaced.

**Rationale**: Bottom nav is the established mobile pattern for primary navigation (iOS tab bar, Material bottom nav). Four items is the optimal count for thumb reach on one hand. The "Menu" item provides escape hatch to all sidebar items without cluttering the primary nav.

**Alternatives considered**:
- Keep hamburger + add floating chat button: Rejected — two floating elements compete for attention. Bottom nav consolidates navigation.
- 5-item bottom nav (adding Dashboard): Rejected — 4 is optimal for thumb reach; Dashboard is accessible via Menu or AI chat.

## R5: Quick Action Cards Data Source

**Decision**: Reuse the existing `dashboardMetrics` GraphQL query from DashboardPage. The AIHomePage fetches metrics on mount, populates card counts, and passes them to `QuickActionCards` component. Cards are defined as a static array with i18n keys and AI prompt messages.

**Rationale**: The dashboard API already returns all needed counts (pendingTasks, pendingApprovals, overdueItems, activeWorkflows, runningExecutions, failedExecutions). No new backend endpoint needed.

**Alternatives considered**:
- Separate lightweight API for card counts: Rejected — existing API already returns exactly what's needed in a single query.
- Real-time SSE for counts: Deferred — initial load is sufficient; real-time updates are a future enhancement.

## R6: Command Palette AI Fallback

**Decision**: Add an "Ask AI" item to the CommandPalette results when no commands match the search query. The item appears last (or as the only result). Selecting it navigates to /ai and sends the query text as a chat message via a URL search param or custom event.

**Rationale**: Minimal modification to existing CommandPalette component. The AI fallback is additive — it doesn't change existing command matching logic.

**Alternatives considered**:
- Replace CommandPalette with AI-first search: Rejected — breaks existing power-user workflows. The palette should remain command-first with AI as fallback.
- Send query without navigating: Rejected — the user should see the full AI conversation, not just a toast or notification.

## R7: Chat Session Persistence Across Navigation

**Decision**: The existing `useAIChat` hook already persists session ID in `sessionStorage` and loads the most recent conversation on mount. This is sufficient for cross-navigation persistence. No changes needed to the hook.

**Rationale**: sessionStorage survives page navigation within the same tab. The hook's `initRef` pattern ensures the most recent conversation loads exactly once per mount.

**Alternatives considered**:
- Lift chat state to a global context (React Context): Rejected — would prevent component unmount/remount cleanup and create memory leaks. The current pattern of re-fetching from server on mount is more robust.

## All NEEDS CLARIFICATION: Resolved

No unknowns remain. All technical decisions use existing infrastructure.
