# Lessons Learned: AI-First UX Redesign (054-ai-first-ux)

Date: 2026-04-08

---

## 1. CSS-only collapsed sidebar works well

Using CSS `:hover` on the sidebar container with width transition (56px to 240px) and opacity transitions on labels is simpler than JavaScript state management. No re-renders, hardware-accelerated, smooth. Key pattern:

```css
.sidebar-collapsed { width: 56px }
.sidebar-collapsed:hover { width: 240px }
.nav-label { opacity: 0; width: 0 }
:hover .nav-label { opacity: 1; width: auto }
```

## 2. Mobile fixed bottom nav needs content padding

When using `position: fixed` for a bottom navigation bar, the content area MUST account for the nav height. The `.content-ai-home` initially had `padding-bottom: 0` which caused the AI chat input to be hidden behind the 56px bottom nav. Fix: set `padding-bottom: 56px` on mobile content.

## 3. Custom events for cross-component communication

The `bpms-ai-send` CustomEvent pattern works well for decoupled communication between FloatingChatBar and AIChatPanel, and CommandPalette and AIHomePage. Avoids lifting state or prop drilling across unrelated component trees.

## 4. Reuse existing hooks, create new pages

Instead of modifying AIChatPanel to support both side-panel and full-page modes, creating a dedicated AIHomePage that reuses useAIChat hook and AIChatMessage component was cleaner. Single responsibility preserved.

## 5. Speckit flow is efficient for large features

The specify-plan-tasks-implement pipeline produced 34 well-scoped tasks across 9 phases. Total implementation took 22 files, ~2000 lines, with zero TypeScript errors on first build. The key benefit: having all i18n keys, routes, and component names defined upfront prevented rework.

## 6. All redirects must be audited

Changing the default landing page from /dashboard to /ai required updating 6 separate redirect locations (App.tsx GuestRoute, PlatformRoute, default route, OnboardingPage skip/finish, Layout workspace switch, PlatformLayout back button). Use grep for all hardcoded route strings before claiming the redirect is complete.
