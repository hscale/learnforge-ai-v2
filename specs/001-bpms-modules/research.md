# Research: Missing Modules for a Complete BPMS

**Date**: 2026-03-31
**Branch**: `001-bpms-modules`

## Research Summary

No NEEDS CLARIFICATION items in Technical Context. Fifteen clarifications resolved across 3 `/speckit.clarify` sessions covering ISO compliance, customer-centric design, PMBOK 8 alignment, core Member entity, and cross-module integration.

## Decision 1: ISO Standards Scope

**Decision**: ISO 9001 + ISO 27001 + ISO 20000.
**Rationale**: User requirement. Each standard maps to existing field types.
**Alternatives**: ISO 9001 only (rejected: user chose all three).

## Decision 2: Customer-Centric Design

**Decision**: ALL modules link primary entities to CRM via companyId RELATION.
**Rationale**: Enables Customer 360° view on Company/Person detail pages.
**Alternatives**: Customer-facing modules only (rejected: user chose all).

## Decision 3: ISO 9001 Audit Trail Scope

**Decision**: `createdBy`/`modifiedBy` (RELATION → member) on ~30 transactional entities. 7 reference entities exempt.
**Rationale**: Reference entities rarely change. Audit fields now use Member RELATION for name display.

## Decision 4: ISO 27001 Classification Scope

**Decision**: `classification` SELECT on ~12 sensitive entities.
**Rationale**: Entities storing content organizations classify per security policies.

## Decision 5: ISO 20000 SLA Scope

**Decision**: Helpdesk module only.
**Rationale**: ISO 20000 aligns naturally with support workflows. Extending to other modules adds complexity without proportional value.

## Decision 6: PMBOK 8 Hybrid Approach

**Decision**: Rename Sprint→Phase, Issue→WorkPackage. Keep kanban. PMBOK 8 principle-based.
**Rationale**: PMBOK 7/8 shifted to outcomes over processes. Hybrid approach supports predictive, adaptive, and hybrid delivery.
**Alternatives**: Pure waterfall PMBOK (rejected: too rigid), Agile-only (rejected: user wants PMBOK).

## Decision 7: PMBOK 8 Performance Domain Entities

**Decision**: Add Risk (Uncertainty), Stakeholder (Stakeholders), ChangeRequest (Integration), ResourceAllocation (Team). Project module = 9 entities.
**Rationale**: Core PMBOK artifacts. Each maps to a simple metadata entity with standard field types.
**Alternatives**: Risk only (rejected: user added ChangeRequest). No new entities (rejected: missing core PMBOK domains).

## Decision 8: Earned Value Management

**Decision**: 5 EVM CURRENCY fields on Project: plannedValue, earnedValue, actualCost, scheduleVariance, costVariance.
**Rationale**: PMBOK 8 Measurement domain. Standard way to track "on time / on budget."

## Decision 9: WBS Hierarchy + Dependencies

**Decision**: `parentWorkPackageId` (self-ref) for WBS tree. `dependsOnId` (self-ref) for Finish-to-Start dependencies.
**Rationale**: Both use proven self-reference pattern (like Department.parentDepartmentId). Covers 80% of scheduling needs.
**Alternatives**: Junction entity for dependencies (rejected: over-engineering for v1).

## Decision 10: Core Member Entity

**Decision**: Auto-create `Member` metadata object per workspace during init. All assignee/owner/audit fields become RELATION → member.
**Rationale**: Highest-leverage change — fixes ~15+ raw UUID fields across ALL modules. Enables name display, picker dropdown, relation links, audit trail UI.
**Alternatives**: Raw UUIDs (rejected: no UI display). CRM Person (rejected: conflates contacts with team). HRM Employee (rejected: requires HRM installed).

## Decision 11: Cross-Module projectId

**Decision**: Add `projectId` (RELATION → project) to Expense, Document, PurchaseRequest.
**Rationale**: Enables Project 360° view. Same graceful-skip pattern as companyId.
**Alternatives**: No cross-linking (rejected: misses project cost/doc/procurement tracking). All entities (rejected: over-linking).

## Decision 12: PMBOK Workflow Nodes

**Decision**: 4 triggers + 3 actions (balanced).
**Rationale**: Covers core automation needs without over-engineering.

## Decision 13: Module Independence

**Decision**: Each module independently installable. Cross-module relations skipped when target absent.
**Rationale**: Installer resolves objects via objectIDs map. Missing targets silently skipped.

## Decision 14: Manifest-Only Architecture

**Decision**: All modules are pure JSON manifests. No Go code per module.
**Rationale**: ISO/PMBOK fields use standard metadata types. Workflow engine handles business rules.

## Decision 15: Seed Data Strategy

**Decision**: Extended seed_data.py with Member records, ISO fields, customer links, PMBOK entities.
**Rationale**: Demo must show ISO compliance, customer 360°, PMBOK project structure, and Member name display.
