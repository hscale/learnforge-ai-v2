# Workflow Onboarding UX — Starter Workflows

## W5H Summary

- **Who:** AIKU Viet (developer)
- **What:** Added starter workflows to module manifests so new workspaces get pre-built example workflows on module install, instead of an empty Workflows page
- **When:** 2026-04-08
- **Where:** ISO BPMS (app.isobpms.com) — backend module installer + frontend workflow list
- **Why:** New users creating workspaces saw empty Workflows page after module install — no idea what workflows look like or how to use them. Zero onboarding for the workflow feature.
- **How:** 
  1. Added `StarterWorkflowDef` struct to `manifest.go` with name, description, triggerType, triggerConfig, definition fields
  2. Added Phase 3b in `registry.Install()` — after registering node types, inserts starter workflows into `metadata.workflow_definition` with ON CONFLICT DO NOTHING
  3. Added starter workflows to 4 module manifests: CRM (3), HRM (2), Helpdesk (2), Marketing (2) = 9 total
  4. Improved WorkflowListPage empty state with icon + hint + CTA button
  5. Added "Starter" badge (blue info badge) on module-created workflows
  6. Added `createdBy` to workflow list API query for starter detection
  7. Added i18n keys in en.json and vi.json
  8. Built and deployed both backend + frontend to production
  9. E2E verified: fresh signup → CRM module installs → 3 starter workflows appear with badges

## Files Changed (13 files, +440 -16 lines)

| File | Change |
|------|--------|
| `backend/internal/module/manifest.go` | Added StarterWorkflowDef struct + field |
| `backend/internal/module/registry.go` | Phase 3b: create starter workflows on install |
| `backend/internal/module/modules/crm/manifest.json` | 3 starter workflows |
| `backend/internal/module/modules/hrm/manifest.json` | 2 starter workflows |
| `backend/internal/module/modules/helpdesk/manifest.json` | 2 starter workflows |
| `backend/internal/module/modules/marketing/manifest.json` | 2 starter workflows |
| `app/src/pages/WorkflowListPage.tsx` | Better empty state + Starter badge |
| `app/src/workflow/api.ts` | Added createdBy to list query |
| `app/src/i18n/en.json` | New i18n keys |
| `app/src/i18n/vi.json` | New i18n keys (Vietnamese) |
| `CHANGELOG.md` | Updated |

## Token Usage

- Estimated tokens: ~50K input, ~15K output across the session

## Lesson Learned

- Module manifests are the right place for starter/template content — they already carry objects, fields, triggers, actions, navigation, translations, permissions, settings. Adding starterWorkflows is a natural extension.
- ON CONFLICT DO NOTHING in the installer prevents duplicates on re-install without needing complex dedup logic.
- Starter workflows should be "draft" status, not "active" — users should review before enabling automation.
- The "Starter" badge detection uses `moduleName && !createdBy && version === 1` — simple heuristic that works because module-created workflows have no createdBy (null) and version stays 1 until user edits.
- Existing workspaces don't retroactively get starter workflows — they only appear on fresh module install. This is acceptable but could be improved with a migration or "reset to defaults" button.
