# Contract: Module Manifest Schema

**Date**: 2026-03-31
**Branch**: `001-bpms-modules`

## Manifest Structure

Each module is a JSON file at `backend/internal/module/modules/<name>/manifest.json`.

```json
{
  "name": "<module-name>",
  "version": "1.0.0",
  "description": "<human-readable description>",
  "icon": "<TablerIconName>",
  "objects": [ ... ],
  "relations": [ ... ],
  "triggers": [ ... ],
  "actions": [ ... ]
}
```

## Field Types (allowed values)

TEXT, NUMBER, BOOLEAN, DATE_TIME, UUID, RELATION, CURRENCY, JSON, EMAIL, PHONE, LINK, SELECT, MULTI_SELECT, INTEGER, RATING, PERCENT

## Core Member Entity

The `member` object is auto-created per workspace (not via module manifest). All modules can RELATION to it:

```json
{"name": "assigneeId", "label": "Assignee", "type": "RELATION", "isNullable": true, "isUnique": false, "isSystem": false}
```
With relation:
```json
{"type": "MANY_TO_ONE", "sourceObject": "<entity>", "sourceField": "assigneeId", "targetObject": "member"}
```

**Fields that MUST use RELATION → member** (not raw UUID):
- `assigneeId`, `ownerId`, `requesterId`, `approverId`, `memberId`
- `authorId`, `managerId`, `headId` (where targeting workspace members)
- `createdBy`, `modifiedBy` (ISO 9001 audit trail)
- `assignedTo` (Marketing Lead)

## ISO Compliance Fields

### ISO 9001 Audit Trail (RELATION → member, on ~30 transactional entities)
```json
{"name": "createdBy", "label": "Created By", "type": "RELATION", "isNullable": true, "isUnique": false, "isSystem": false},
{"name": "modifiedBy", "label": "Modified By", "type": "RELATION", "isNullable": true, "isUnique": false, "isSystem": false}
```
With relations:
```json
{"type": "MANY_TO_ONE", "sourceObject": "<entity>", "sourceField": "createdBy", "targetObject": "member"},
{"type": "MANY_TO_ONE", "sourceObject": "<entity>", "sourceField": "modifiedBy", "targetObject": "member"}
```

**Exempt**: Department, SLA, Warehouse, Folder, Audience, DocumentTemplate, EmailTemplate

### ISO 27001 Data Classification (on ~12 sensitive entities)
```json
{"name": "classification", "label": "Classification", "type": "SELECT", "isNullable": true, "isUnique": false, "isSystem": false, "options": {"values": ["PUBLIC", "INTERNAL", "CONFIDENTIAL", "RESTRICTED"]}}
```

### ISO 9001 Document Control (Document module only)
```json
{"name": "documentNumber", "label": "Document Number", "type": "TEXT", ...},
{"name": "revisionNumber", "label": "Revision", "type": "INTEGER", ...}
```

### ISO 20000 SLA Tracking (Helpdesk module only)
```json
{"name": "firstResponseTime", "label": "First Response", "type": "DATE_TIME", ...}
```

## Customer-Centric Links
```json
{"name": "companyId", "label": "Company", "type": "RELATION", ...}
```
Relation: `{"type": "MANY_TO_ONE", "sourceObject": "<entity>", "sourceField": "companyId", "targetObject": "company"}`

## Project 360° Links (on Expense, Document, PurchaseRequest)
```json
{"name": "projectId", "label": "Project", "type": "RELATION", ...}
```
Relation: `{"type": "MANY_TO_ONE", "sourceObject": "<entity>", "sourceField": "projectId", "targetObject": "project"}`

## PMBOK 8 Specific Patterns

### EVM Fields (on Project entity)
```json
{"name": "plannedValue", "label": "Planned Value (PV)", "type": "CURRENCY", ...},
{"name": "earnedValue", "label": "Earned Value (EV)", "type": "CURRENCY", ...},
{"name": "actualCost", "label": "Actual Cost (AC)", "type": "CURRENCY", ...},
{"name": "scheduleVariance", "label": "Schedule Variance (SV)", "type": "CURRENCY", ...},
{"name": "costVariance", "label": "Cost Variance (CV)", "type": "CURRENCY", ...}
```

### WBS Self-Reference (on WorkPackage)
```json
{"name": "parentWorkPackageId", "label": "Parent Work Package", "type": "UUID", ...}
```

### Dependency Self-Reference (on WorkPackage)
```json
{"name": "dependsOnId", "label": "Depends On", "type": "RELATION", ...}
```
Relation: `{"type": "MANY_TO_ONE", "sourceObject": "workPackage", "sourceField": "dependsOnId", "targetObject": "workPackage"}`

## Naming Conventions

| Element | Convention | Example |
|---------|-----------|---------|
| Module name | lowercase | `project` |
| Object nameSingular | camelCase | `workPackage` |
| Object namePlural | camelCase | `workPackages` |
| Field name | camelCase | `parentWorkPackageId` |
| DB column (auto) | snake_case | `parent_work_package_id` |
| Trigger/action type | `<module>.<camelCase>` | `project.workPackageCreated` |

## Cross-Module Relations

Gracefully skipped if target module not installed:
- `*.companyId` → `crm.company`
- `*.projectId` → `project.project`
- `*.reporterId` → `crm.person`
- `*.createdBy` / `*.modifiedBy` / `*.assigneeId` → `core.member`
