# Lessons Learned — Full Session 2026-04-04 to 2026-04-05

1. **Module migration requires UPSERT not INSERT** — ON CONFLICT DO UPDATE with is_active=true. When extracting objects between modules (e.g., note from CRM to standalone notes), INSERT fails on duplicate keys. UPSERT also reactivates previously soft-deleted objects.

2. **Migration SQL files must be listed in migrator.go files array** — Easy to forget after creating the .sql file. The migration won't run until the filename is added to the Go source array.

3. **sidebar-section CSS applies uppercase to all children** — Don't wrap nav items in a sidebar-section div or all text becomes uppercase. Use separate container classes for section headers vs nav item lists.

4. **super_admin role needs explicit permission bypass alongside owner** — The permission check function originally only bypassed for workspace owner. super_admin is a separate role that also needs unconditional bypass.

5. **SyncModuleExtras is the key startup hook** — Must sync nav items, translations, AND permissions on server startup. When adding a new extension type to manifests, remember to add the corresponding sync phase.

6. **Custom events (bpms-nav-updated) work well for cross-component sidebar refresh** — When the nav editor saves changes, dispatching a custom DOM event lets the sidebar re-fetch without prop drilling or global state.

7. **ON CONFLICT DO NOTHING prevents data repair** — Use COALESCE-based upsert for nav items so that empty labels/routes from buggy installs get repaired on next sync, rather than silently skipped.

8. **Seed data should reflect target market (Vietnam 2026) not generic US data** — Vietnamese company names (FPT, VNG, Viettel), Vietnamese personal names, VND currency, HCMC/Hanoi locations resonate better with the target audience.

9. **Module manifests should include permissions array for auto-registration in roles matrix** — Without manifest-declared permissions, admins have to manually create permission entries. Auto-registration via Phase 4e in Install() ensures permissions exist immediately.

10. **navigationItemsAll query needed for admin editor** — The regular navigation query filters out is_active=false items, which means hidden items disappear from the editor. A separate "all" query is required for the admin view.
