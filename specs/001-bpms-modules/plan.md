# Implementation Plan: Missing Modules for a Complete BPMS

**Branch**: `001-bpms-modules` | **Date**: 2026-03-31 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-bpms-modules/spec.md`

## Summary

Add 8 ISO-compliant, customer-centric, PMBOK 8-aligned business modules plus a core Member entity. Key architectural decisions:

- **Core Member entity**: Auto-created per workspace. All assignee/owner/audit fields across all modules become RELATION → member (fixes ~15+ raw UUIDs).
- **PMBOK 8 Project module**: 9 entities (Project with EVM, Phase, Milestone, WorkPackage with WBS + dependencies, TimeEntry, Risk, Stakeholder, ChangeRequest, ResourceAllocation). 4 triggers, 3 actions.
- **ISO compliance**: ISO 9001 (audit trails on ~30 entities, document control), ISO 27001 (classification on ~12 entities), ISO 20000 (SLA governance in Helpdesk).
- **Customer-centric**: All primary entities link to CRM via companyId.
- **Project 360°**: Expense, Document, PurchaseRequest gain projectId cross-module relation.

Total: 1 core entity + 41 module entities = 42 entity types across 8 modules.

## Technical Context

**Language/Version**: Go 1.25 (backend), React 18 + TypeScript (frontend)
**Primary Dependencies**: Chi v5, pgx v5, Apollo Client, Vite
**Storage**: PostgreSQL 14+ with multi-tenant workspace schemas
**Testing**: `backend/e2e_test.py` (API tests), `npx vite build` (frontend gate), `seed_data.py` (data validation)
**Target Platform**: Web application (browser)
**Project Type**: Web service (Go API + React SPA)
**Performance Goals**: Module installation <5s, list page load <2s with all modules installed
**Constraints**: No new field types, no frontend component changes. One core change: Member entity auto-creation in workspace init.
**Scale/Scope**: 8 modules, 42 entity types, ~250+ seed records, ~30 workflow node types (15 triggers + 15 actions)
**Compliance**: ISO 9001 + ISO 27001 + ISO 20000. PMBOK 8 (Project module).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Gate | Status |
|-----------|------|--------|
| I. Metadata-Driven Architecture | All entities via manifest.json or core metadata init. Member is metadata, not a Go struct. ISO/PMBOK fields are standard types. | PASS |
| II. Security & Data Safety | All DDL via `registry.Install()` + `pgx.Identifier.Sanitize()`. Member sync uses existing workspace_member data. | PASS |
| III. Code Quality | Core Member init is one function added to workspace creation path. Modules are pure JSON. Minimal Go code changes. | PASS |
| IV. Testing Standards | Extended seed_data.py covers Member + all modules. Existing e2e tests must pass. | PASS |
| V. User Experience Consistency | Member RELATION enables name display + picker in UI. All objects use existing components. i18n updated. | PASS |
| VI. Performance Requirements | Member entity uses existing FK/index patterns. Cross-module relations use standard indexes. | PASS |

**No violations. One justified complexity item: core Member entity (see Complexity Tracking).**

## Project Structure

### Documentation (this feature)

```text
specs/001-bpms-modules/
├── plan.md              # This file
├── research.md          # Phase 0 — decisions consolidated
├── data-model.md        # Phase 1 — all 42 entities
├── quickstart.md        # Phase 1 — install & verify guide
├── contracts/           # Phase 1 — manifest schema
└── tasks.md             # Phase 2 (/speckit.tasks)
```

### Source Code (repository root)

```text
backend/
├── cmd/api/main.go                          # Updated: Member entity init on workspace creation
├── internal/
│   ├── core/service/auth_service.go         # Updated: create Member metadata + table on signup
│   └── module/
│       ├── loader.go                        # Updated: embed all 9 module dirs
│       └── modules/
│           ├── crm/manifest.json            # Existing
│           ├── hrm/manifest.json            # 5 objects + ISO + Member relations
│           ├── project/manifest.json        # 9 objects (PMBOK 8) + ISO + Member relations
│           ├── finance/manifest.json        # 5 objects + ISO + projectId
│           ├── inventory/manifest.json      # 5 objects + ISO + companyId
│           ├── document/manifest.json       # 4 objects + ISO 9001 doc control + projectId
│           ├── helpdesk/manifest.json       # 4 objects + ISO 20000 SLA
│           ├── procurement/manifest.json    # 4 objects + ISO + projectId
│           └── marketing/manifest.json      # 5 objects + ISO
└── seed_data.py                             # Updated: seed Member + all 8 modules

app/
└── src/
    └── i18n/
        ├── en.json                          # Updated: Member + PMBOK + ISO field labels
        └── vi.json                          # Updated: Member + PMBOK + ISO field labels
```

**Structure Decision**: Web application layout. Core Member entity requires a small Go code change (workspace init). All modules are pure JSON manifests.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Core Member entity init (Go code) | Enables RELATION → member for ~15+ fields across all 8 modules. Without it, assignee/owner/audit fields are unlinked UUIDs with no UI display. | Raw UUIDs rejected: no name display, no picker dropdown, no relation links. Using CRM Person rejected: conflates contacts with team members. |
