# Lessons Learned — Sidebar UX Overhaul (2026-04-04)

1. **Migration files must be listed in migrator.go**: Creating a migration SQL file is not enough — it must be added to the `files` array in `migrator.go` or it never runs.

2. **sidebar-section CSS applies text-transform uppercase to all children**: Don't wrap nav items inside a sidebar-section div — it's meant for section headers only.

3. **ON CONFLICT DO NOTHING prevents data repair**: Nav items with empty label_key/route from buggy installs never get fixed. Changed to COALESCE-based upsert.

4. **super_admin role needs explicit permission bypass**: The permission service only bypassed "owner" and empty roles. super_admin must also be whitelisted.

5. **Module objects deactivated during migration don't reactivate on upsert**: The ON CONFLICT DO UPDATE must include `is_active = true`.

6. **SyncModuleExtras is the key startup hook for keeping metadata in sync**: It syncs nav items, translations, AND permissions. Any new manifest data type needs a sync call here.

7. **Custom events for cross-component communication**: `bpms-nav-updated` event + addEventListener pattern works well for sidebar refresh after nav editor changes.
