# Lessons Learned: Mobile Responsive Fix (#85)

**Date:** 2026-04-08
**Issue:** #85
**Scope:** Mobile responsive fixes for /platform and /settings pages

---

## 1. CSS cascade order matters

**Problem:** Base rules defined AFTER media query overrides win due to CSS cascade (later = higher priority at equal specificity). The `.settings-mobile-nav { display: none }` base rule at line ~2660 overrode `display: block` from media queries at lines ~1978/2138, making the mobile nav permanently hidden.

**Fix:** Ensure media query overrides come AFTER base rules in the stylesheet. Base/default styles first, then `@media` blocks that override them.

**Rule:** When adding new CSS classes, always check where the base rule sits relative to existing media queries. If the base rule lands below the media query, the override will silently fail with no error.

---

## 2. overflow:auto clips position:absolute children

**Problem:** The settings mobile dropdown used `position: absolute` inside a `.content` parent with `overflow-y: auto`, which clipped the dropdown off-screen. The dropdown was technically rendering but invisible because the scroll container ate it.

**Fix:** Use `position: fixed` for fullscreen overlay menus on mobile, not `position: absolute`. Fixed positioning escapes all overflow containers.

**Rule:** Never rely on `position: absolute` for overlays/dropdowns inside scrollable containers. Use `position: fixed` with explicit top/left/width/height for mobile overlay patterns.

---

## 3. flex-direction: column needed on mobile

**Problem:** `.settings-layout` was `display: flex` (row direction by default). Without `flex-direction: column` in the mobile media query, the nav button and content stayed side-by-side instead of stacking vertically.

**Fix:** Add `flex-direction: column` to the mobile media query for any layout container that should stack on small screens.

**Rule:** Always audit flex containers in mobile breakpoints. The default `flex-direction: row` rarely works on narrow screens.

---

## 4. Tables need horizontal scroll wrappers

**Problem:** Platform admin tables (workspaces, users) and settings tables (members) overflow on mobile without a scroll wrapper, causing the entire page to scroll horizontally.

**Fix:** Wrap tables in `<div style="overflow-x: auto">` and set `min-width` on the `<table>` element to prevent column collapse.

**Rule:** Every data table in the app must have a horizontal scroll wrapper. No exceptions on mobile.

---

## 5. Platform admin sidebar needs slide-out drawer pattern

**Problem:** The 240px fixed sidebar in the platform admin layout doesn't fit on mobile. It either overlaps content or pushes it off-screen.

**Fix:** Converted to a hamburger button + slide-out drawer with a semi-transparent overlay backdrop. Drawer slides in from the left, overlay catches taps to close.

**Rule:** Fixed sidebars wider than ~60px must convert to a drawer pattern on mobile. Use hamburger toggle, slide animation, and overlay backdrop.

---

## 6. Settings sidebar needs dropdown pattern

**Problem:** The settings sidebar has 14 nav items across multiple section headers. Horizontal flex-wrap was unusable on mobile — items wrapped into multiple rows with no visual grouping.

**Fix:** Replaced with a dropdown button showing the current page name + a fullscreen overlay menu with grouped sections. Tapping an item navigates and closes the menu.

**Rule:** When a sidebar has many grouped nav items, a dropdown/overlay menu is better than flex-wrap on mobile. Preserve section headers in the overlay for scannability.
