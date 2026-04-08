# Implementation Plan: AI-First UX Redesign

**Branch**: `054-ai-first-ux` | **Date**: 2026-04-08 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/054-ai-first-ux/spec.md`

## Summary

Transform the BPMS frontend from a traditional sidebar+content layout into an AI-first interface. The AI chat becomes the default landing page (full-width, centered at 720px max), the sidebar collapses to icon-only (56px) by default with hover-expand, quick action cards replace the empty chat state, a floating chat bar provides persistent AI access from any page, mobile gets a bottom nav bar with full-screen chat, and the command palette gains an AI fallback. All changes are frontend-only — no backend or database modifications.

## Technical Context

**Language/Version**: TypeScript 5.x (React 18, Vite)
**Primary Dependencies**: React 18, React Router, Apollo Client, @tabler/icons-react, existing useAIChat hook
**Storage**: N/A (frontend-only; session storage for chat state, dashboard metrics via GraphQL)
**Testing**: `npx vite build` (zero errors), manual browser verification (light + dark), mobile viewport testing
**Target Platform**: Web (desktop + mobile browsers, PWA-capable)
**Project Type**: Web application (frontend SPA)
**Performance Goals**: <2s time to interactive, <500KB gzipped JS bundle, <100ms UI feedback
**Constraints**: No new npm dependencies, all styles via CSS variables in index.css, all strings via t() i18n
**Scale/Scope**: ~10 files modified/created, ~6 new components, ~2000 lines of code

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Metadata-Driven Architecture | PASS | No entity/schema changes. Feature is presentation-only. |
| II. Security & Data Safety | PASS | No new API calls beyond existing dashboard metrics query. Auth token handling uses existing getValidToken(). |
| III. Code Quality | PASS | Reuses existing components (AIChatPanel, useAIChat, AIChatMessage). New components follow existing patterns. No speculative abstractions. |
| IV. Testing Standards | PASS | Vite build gate. Manual verification in light/dark themes. Mobile viewport testing. |
| V. User Experience Consistency | PASS | All CSS via variables. Dark mode parity. i18n for all strings (en.json + vi.json). Loading + empty states for quick action cards. |
| VI. Performance Requirements | WATCH | Adding new components to Layout could affect bundle size. Mitigated by: no new dependencies, lazy-loading the AI home page, and reusing existing chat components. |

## Project Structure

### Documentation (this feature)

```text
specs/054-ai-first-ux/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
└── tasks.md             # Phase 2 output (via /speckit.tasks)
```

### Source Code (repository root)

```text
app/src/
├── pages/
│   └── AIHomePage.tsx           # NEW: AI chat as main content page
├── components/
│   ├── Layout.tsx               # MODIFIED: collapsed sidebar, floating chat bar, mobile bottom nav
│   ├── AIChatPanel.tsx          # MODIFIED: support full-page mode (not just side panel)
│   ├── AIChatMessage.tsx        # UNCHANGED
│   ├── QuickActionCards.tsx     # NEW: metric cards grid for empty chat state
│   ├── FloatingChatBar.tsx      # NEW: persistent chat input on non-chat pages
│   ├── MobileBottomNav.tsx      # NEW: bottom navigation for mobile
│   ├── CommandPalette.tsx       # MODIFIED: add AI fallback option
│   └── AIGreeting.tsx           # NEW: time-aware greeting with user name
├── hooks/
│   └── useAIChat.ts             # UNCHANGED (reused as-is)
├── App.tsx                      # MODIFIED: new /ai route, default redirect to /ai
├── index.css                    # MODIFIED: collapsed sidebar styles, floating bar, bottom nav, AI home
└── i18n/
    ├── en.json                  # MODIFIED: new translation keys
    └── vi.json                  # MODIFIED: new translation keys
```

**Structure Decision**: Frontend-only changes within the existing `app/src/` directory. No new directories created. 6 new component files, 5 modified files, 2 i18n files updated.

## Complexity Tracking

No constitution violations. All changes follow existing patterns.
