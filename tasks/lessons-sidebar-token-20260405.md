# Lessons Learned — Sidebar, Token Refresh, Module Duplicates (2026-04-05)

## 1. flex-shrink in scrollable containers
In a flex column with `overflow: auto`, child elements shrink by default (`flex-shrink: 1`) instead of letting the container scroll. Always add `flex-shrink: 0` to items that must maintain their size. This caused sidebar nav items to collapse from 36px to 16px — looked correct initially but broke after metadata loaded (more items = more shrinkage).

## 2. Token refresh must be centralized
Having `getAuthToken()` helpers scattered across 4 files (api.ts, bpms-nodes.ts, useWorkspaceObjects.ts, useAIChat.ts) each reading raw localStorage is fragile. Centralize to one `getValidToken()` that handles expiry check + refresh. The backend already had `renewToken` mutation but the frontend never used it.

## 3. Module installer creates duplicate nav items
Running module install multiple times without UPSERT creates duplicate navigation items. A nav dedup SQL pass deleted 8 duplicates (2x dashboard, 2x CRM with children, 2x workflows, 2x settings, empty inbox). Always use ON CONFLICT DO UPDATE in nav item inserts.

## 4. DuraDX registry lookup needs a fallback
`NODE_TYPE_REGISTRY[type]` returns undefined for unregistered types. AI chatbot can create workflows with node types not yet loaded. Always provide a fallback object with default `colorHex` and `icon` to prevent rendering crashes.

## 5. Browser cache masks CSS changes
User reported "spacing not changed" because the browser cached the old CSS bundle. New Vite builds get new content hashes but stale open tabs hold old bundles. Always tell the user to hard-refresh (Cmd+Shift+R) after a frontend deploy.

## 6. Multi-workspace SQL cleanup requires workspace_id filter
When running manual SQL to clean up metadata tables (navigation_item, object_metadata, etc.), always filter by `workspace_id`. The BPMS metadata schema is workspace-scoped — rows with the same `key` can exist in multiple workspaces. Deleting by key alone (`DELETE WHERE key = 'crm'`) removes rows from ALL workspaces, potentially destroying data in the correct workspace while leaving duplicates in the wrong one. Always run `SELECT DISTINCT workspace_id FROM metadata.navigation_item` first to identify which workspace you're targeting.
