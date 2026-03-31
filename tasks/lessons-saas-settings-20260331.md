# Lessons Learned — SaaS Settings (2026-03-31)

## Patterns to Repeat

1. **Dogfood before shipping**: Found 10 issues in 15 minutes that would have been user-facing bugs
2. **availableModules uses module_installation table directly**: Don't infer status from object_metadata — use the source of truth
3. **Breadcrumb label map**: Static lookup for known routes beats auto-capitalization
4. **ICON_MAP pattern**: Selective icon imports + alias map keeps bundle small while supporting all manifest icons
5. **Settings pages as separate files**: Inline functions in App.tsx don't scale — extract to pages/

## Mistakes to Avoid

1. **module_installation.is_active column not updated**: deactivateModule only set object_metadata.is_active but forgot module_installation.is_active — two sources of truth diverged
2. **listWorkspaceMembers vs member entity query**: Frontend initially queried the member entity (edges/nodes) instead of the dedicated listWorkspaceMembers API which returns the correct join data
3. **Dashboard title "CRM Dashboard"**: Hardcoded title from early CRM-only phase — should have been updated when modules were added
4. **Breadcrumb clips**: topbar-left needs flex:1 to not get squeezed by topbar-right — always test with long breadcrumbs
