# Session Summary — BPMS Bug Fix Session

**Date:** 2026-04-05
**Who:** AIKU Viet + Claude Code
**Repo:** github.com/netadx1ai/isobpms

---

## What Was Done

Fixed 4 frontend bugs reported by user after daily usage.

### 1. Workflow Builder Crash — `colorHex` undefined
**Root cause:** DuraDX `flow-adapter.ts` and `PropertyPanel.tsx` looked up node types from `NODE_TYPE_REGISTRY` without guarding against unknown types (e.g. module-installed nodes not yet cached).
**Fix:** Added fallback defaults in `flow-adapter.ts` and `PropertyPanel.tsx` when registry lookup returns `undefined`. Affects: `../duradx/packages/workflow-builder-react/src/`.

### 2. Token Expiry — AI Chat and Raw Fetch Callers
**Root cause:** All raw `fetch()` callers used `getAuthToken()` directly. After 30 min the access token expired; no refresh flow existed outside of Apollo.
**Fix:** Implemented `getValidToken()` + `refreshAccessToken()` in `app/src/graphql/client.ts` using the existing `renewToken` GraphQL mutation. Updated all callers in `useAIChat.ts` and `workflow/api.ts` to use `getValidToken()` instead of `getAuthToken()`.

### 3. Sidebar Nav Duplicates + Missing Labels
**Root cause:** Module installer ran multiple times (non-idempotent nav inserts), creating 8 duplicate navigation items. Tasks and Notes modules had empty `label_key` values and wrong `display_order`.
**Fix:** SQL cleanup — DELETE duplicates keeping lowest ID, UPDATE `label_key` for Tasks/Notes rows, fix `display_order` sequence. Long-term fix: make nav item inserts use ON CONFLICT DO UPDATE.

### 4. Sidebar Spacing Collapse
**Root cause:** `flex-shrink: 1` (CSS default) caused `.nav-item` and `.sidebar-section` elements to compress from 36px to 16px inside the flex-column sidebar when content overflowed.
**Fix:** Added `flex-shrink: 0` to `.nav-item` and `.sidebar-section` in `app/src/index.css`.

---

## Files Changed

| File | Change |
|------|--------|
| `app/src/graphql/client.ts` | Added `getValidToken()` + `refreshAccessToken()` |
| `app/src/hooks/useAIChat.ts` | Use `getValidToken()` |
| `app/src/workflow/api.ts` | Use `getValidToken()` |
| `app/src/workflow/bpms-nodes.ts` | Defensive fallback for missing registry entries |
| `app/src/workflow/useWorkspaceObjects.ts` | Use `getValidToken()` |
| `app/src/index.css` | `flex-shrink: 0` on nav items |
| `../duradx/.../flow-adapter.ts` | Fallback when node type unknown |
| `../duradx/.../PropertyPanel.tsx` | Fallback when node type unknown |
| `metadata.navigation_item` (DB) | Cleaned duplicates, fixed label_keys, fixed ordering |

**Deploys:** 4 frontend builds + uploads to https://app.isobpms.com

---

## Lessons

- DuraDX node registry lookups must always guard against unknown types — modules add types at runtime.
- Raw `fetch()` callers need their own token-refresh path, not just Apollo middleware.
- Module installer nav inserts must be ON CONFLICT DO UPDATE (same as object/field metadata).
- CSS flex columns: always set `flex-shrink: 0` on fixed-height nav items inside overflow containers.

---

**Token Usage:** ~150K tokens estimated (multi-fix session with browser automation)
