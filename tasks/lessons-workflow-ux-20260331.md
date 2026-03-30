# Lessons Learned — Workflow Builder UX Overhaul (2026-03-31)

## What went well
- Systems thinking analysis upfront identified all 7 broken feedback loops before writing code
- DuraDX extension API (registerNodeTypes, registerEditors) was perfectly designed for this — zero modifications to the builder package needed
- Delegating workflow operations through existing /metadata handler avoided new routes
- Parallel agent strategy kept main context clean

## Patterns to repeat
- **Data-driven node types**: Node types as DB rows, not hardcoded. Any module can contribute. Frontend reads at mount time.
- **Module manifest extension**: Adding new arrays to manifest.json (triggers/actions) is the cleanest way to extend the module system
- **Handler delegation pattern**: MetadataHandler.SetWorkflowHandler() — delegate to sub-handlers instead of growing one giant switch

## Mistakes / corrections
- None from user this session — plan was approved without changes

## Rules for next time
- When adding a new "kind of thing" to the system, always check if the module manifest pattern applies
- Prefer JSONB columns for opaque blobs (workflow definition) — no schema coupling
- Register node types + editors in ONE file per domain (bpms-nodes.ts + bpms-editors.tsx), not scattered
