# W5H Session Summary: CRM Module Missing from Navigation

**Date:** 2026-04-05  
**Participants:** AIKU Viet + Claude Code

## Facts

| W | Value |
|---|-------|
| **WHO** | AIKU Viet + Claude Code |
| **WHAT** | Fixed missing CRM module in Settings > Navigation + orphan "workflows" nav item |
| **WHEN** | 2026-04-05 (post-deployment) |
| **WHERE** | Production DB: `metadata.navigation_item` table on 135.181.46.209 |
| **WHY** | Earlier SQL cleanup of duplicate nav items deleted CRM from correct workspace (Demo's = `3d8c90d6`) while keeping duplicates in wrong workspace (Mr's = `d421ae77`). API filters by `workspace_id`, so CRM disappeared. |

## Root Cause

SQL cleanup script did NOT consider workspace isolation. CRM items were duplicated across two workspaces; deletion removed the only correct copy, leaving duplicates in orphaned workspace.

## Resolution

1. **Inserted CRM parent + children** into correct workspace (`3d8c90d6`):
   - Parent: `crm` (group, icon=`briefcase`)
   - Children: People, Companies, Opportunities (leaf nodes with routes)

2. **Fixed orphan workflows item**:
   - Added `route=/workflows` and `label_key=workflows`
   - Changed from empty group to leaf node; now renders correctly

## Impact

- CRM module now visible in Settings > Navigation for Demo user
- No broken leaf nodes or empty groups
- Multi-workspace SQL cleanup requires workspace awareness going forward

## Lessons

- Always filter by `workspace_id` before bulk deletes in shared metadata tables
- Test DELETE queries on non-prod first with WHERE filters
