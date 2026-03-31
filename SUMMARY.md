# BPMS Modules — Session Summary

## W5H

- **What**: Added 8 ISO-compliant, PMBOK 8-aligned, customer-centric business modules (HRM, Project, Finance, Inventory, Document, Helpdesk, Procurement, Marketing) + core Member entity + dynamic sidebar + full i18n (EN/VI) + UX improvements
- **Why**: Transform BPMS from CRM-only to a complete business platform with 42 entity types, ISO 9001/27001/20000 compliance, PMBOK 8 project management, and customer 360° views
- **Who**: Developer (Claude Code agent) for netadx1ai/isobpms
- **When**: 2026-03-31
- **Where**: Branch `001-bpms-modules`, repository github.com/netadx1ai/isobpms
- **How**: Metadata-driven module system — JSON manifests processed by registry.Install(), no hardcoded entities

## Key Deliverables

| Category | Count | Details |
|----------|-------|---------|
| Modules | 8 | HRM, Project (PMBOK 8), Finance, Inventory, Document, Helpdesk, Procurement, Marketing |
| Entity types | 42 | 1 core (Member) + 41 module entities |
| Relations | 40+ | Cross-module (companyId, projectId, member) with graceful skip |
| Workflow nodes | 32 | 17 triggers + 15 actions |
| Seed records | 300+ | Realistic data across all modules |
| i18n keys | 450+ | Full EN + VI translations for UI + metadata labels |
| Go code changes | 4 files | loader.go, registry.go, auth_service.go, metadata_handler.go |
| Frontend changes | 17 files | Layout, EditableCell, RecordListPage, App.tsx, all components |

## Architecture Decisions

1. Core Member entity auto-created per workspace (not a module)
2. All assignee/owner/audit fields → RELATION to member
3. Cross-module relations gracefully skipped if target not installed
4. PMBOK 8 hybrid approach: Phase, WorkPackage, Risk, Stakeholder, ChangeRequest, ResourceAllocation
5. EVM fields on Project (PV, EV, AC, SV, CV)
6. Dynamic sidebar from metadata (replaces hardcoded nav)
7. Per-cell pencil edit icon (replaces single-click conflict)
8. installModule API added to /metadata endpoint

## Bugs Fixed

- Employee `position` field collision with system column → renamed to `jobTitle`
- Multi-word table names (camelCase → snake_case in CreateTable + AddForeignKey + ConfigBuilder)
- Missing installModule API mutation
- Missing `position` column on Member table
- Seed data ~50 field name mismatches
- `create()` function casing bug (`capitalize()` → first-char-only)
- setEditingRowId reference after state removal
- i18n key mismatches (module_projects → module_project)
