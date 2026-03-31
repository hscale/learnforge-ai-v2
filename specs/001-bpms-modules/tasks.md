# Tasks: BPMS Modules (ISO + PMBOK 8 + Customer-Centric + Core Member)

**Input**: Design documents from `/specs/001-bpms-modules/`
**Prerequisites**: plan.md, spec.md, data-model.md, contracts/, research.md, quickstart.md

**Tests**: Not explicitly requested. Validation via seed data, `vite build`, and manual verification.

**Organization**: Tasks grouped by user story. Core Member entity in foundational phase (blocks all modules). PMBOK 8 entities in Project module (US2). ISO fields and Member relations in every manifest. Cross-module projectId in Finance/Document/Procurement.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Update loader, prepare i18n for all 42 entities including ISO/PMBOK/Member field labels.

- [x] T001 Update embed directive in `backend/internal/module/loader.go` to include all module directories: change `//go:embed modules/crm/manifest.json` to `//go:embed modules/*/manifest.json`
- [x] T002 [P] Add English labels for all 8 modules (42 entity types singular+plural) plus Member, ISO fields (Created By, Modified By, Classification, Document Number, Revision, First Response Time), PMBOK fields (Planned Value, Earned Value, Actual Cost, Schedule Variance, Cost Variance, Phase, Work Package, Risk, Stakeholder, Change Request, Resource Allocation, Allocation %, Depends On, WBS Parent) to `app/src/i18n/en.json`
- [x] T003 [P] Add Vietnamese labels for all 42 entity types plus Member, ISO, and PMBOK fields to `app/src/i18n/vi.json`

**Checkpoint**: Loader embeds all modules; i18n keys ready for all entities and fields.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Create core Member entity, ensure installer handles cross-module relations and duplicates.

⚠️ **CRITICAL**: Must complete before creating ANY module manifests.

- [x] T004 Create core Member metadata object auto-created per workspace: add a function in `backend/internal/core/service/auth_service.go` (or workspace init path) that inserts `object_metadata` for "member" (5 fields: name TEXT, email EMAIL, avatarUrl LINK, role TEXT, status SELECT ACTIVE/INACTIVE) and creates the `member` table in the workspace schema during signup/workspace creation. Sync initial records from `core.workspace_member`.
- [x] T005 Verify `registry.Install()` in `backend/internal/module/registry.go` handles missing cross-module relation targets gracefully — when `targetObject` (e.g., `company`, `member`, `project`) is not in `objectIDs` map AND not in existing `metadata.object_metadata`, skip the relation with a log warning. Add the check if missing.
- [x] T006 Verify `registry.Install()` prevents duplicate module installation by checking `metadata.module_installation` for existing `(workspace_id, module_name)`. Add early return with clear error if missing.

**Checkpoint**: Member entity exists in every workspace; installer handles cross-module and duplicates gracefully.

---

## Phase 3: User Story 1 — HRM Module (Priority: P1) 🎯 MVP

**Goal**: 5 objects (Employee, Department, LeaveRequest, Attendance, Payroll). Employee has companyId + classification. All transactional entities have createdBy/modifiedBy → member. LeaveRequest.approverId → member.

**Independent Test**: Install HRM, create employee linked to department + company + member, verify classification dropdown, verify member name display on audit fields.

### Implementation for User Story 1

- [x] T007 [US1] Create HRM manifest at `backend/internal/module/modules/hrm/manifest.json` per data-model.md: Employee (14 fields incl. companyId→company, classification, createdBy→member, modifiedBy→member), Department (4 fields, no audit — headId→employee, parentDepartmentId UUID), LeaveRequest (9 fields incl. approverId→member, audit→member), Attendance (8 fields incl. audit→member), Payroll (10 fields incl. classification, audit→member). 7 relations (Employee→Department, Department.headId→Employee, LeaveRequest→Employee, LeaveRequest.approverId→member, Attendance→Employee, Payroll→Employee, Employee.companyId→company). createdBy/modifiedBy relations to member on all transactional entities. 2 triggers (hrm.leaveRequested, hrm.employeeStatusChanged), 2 actions (hrm.approveLeave, hrm.createAttendanceRecord).
- [x] T008 [US1] Add HRM seed data section to `backend/seed_data.py` — 3 departments, 8 employees (companyId links, classification=INTERNAL, createdBy/modifiedBy=member UUIDs), 4 leave requests (approverId=member), 5 attendance records, 3 payroll records (classification=CONFIDENTIAL). Check if HRM module installed before seeding.
- [x] T009 [US1] Verify HRM: install module via API, confirm 5 objects in sidebar, create Employee with companyId → verify on Company detail, verify classification dropdown on Employee/Payroll, verify createdBy/modifiedBy show member names (not UUIDs), test kanban for LeaveRequest status.

**Checkpoint**: HRM fully functional with Member relations + ISO + customer-centric.

---

## Phase 4: User Story 2 — Project Module / PMBOK 8 (Priority: P2)

**Goal**: 9 objects (Project with EVM, Phase, Milestone, WorkPackage with WBS+dependencies, TimeEntry, Risk, Stakeholder, ChangeRequest, ResourceAllocation). Project has companyId. All transactional entities have audit→member. WorkPackage.assigneeId→member. ownerId→member. 4 triggers, 3 actions.

**Independent Test**: Install Project, create project with EVM fields + companyId, create phases, build WBS hierarchy with work packages, set dependencies, create risks/stakeholders, submit change request through approval pipeline, allocate resources, verify kanban for WorkPackage and ChangeRequest.

### Implementation for User Story 2

- [x] T010 [US2] Create Project manifest at `backend/internal/module/modules/project/manifest.json` per data-model.md: Project (15 fields incl. ownerId→member, companyId→company, 5 EVM CURRENCY, audit→member), Phase (8 fields incl. audit→member, status: INITIATION/PLANNING/EXECUTION/MONITORING/CLOSING), Milestone (7 fields incl. audit→member), WorkPackage (12 fields incl. assigneeId→member, phaseId→phase, parentWorkPackageId UUID, dependsOnId→workPackage, audit→member, status: OPEN/IN_PROGRESS/RESOLVED/CLOSED, workPackageType: DELIVERABLE/ACTIVITY/TASK/MILESTONE_TASK), TimeEntry (8 fields incl. workPackageId→workPackage, memberId→member, audit→member), Risk (11 fields incl. ownerId→member, audit→member, probability/impact/riskResponse/status SELECTs), Stakeholder (9 fields incl. contactPersonId→person, audit→member), ChangeRequest (13 fields incl. requestedById→member, approvedById→member, audit→member, status: DRAFT/SUBMITTED/UNDER_REVIEW/APPROVED/REJECTED/IMPLEMENTED), ResourceAllocation (9 fields incl. memberId→member, phaseId→phase, allocationPercent PERCENT, audit→member). 21 relations. 4 triggers (project.workPackageCreated, project.milestoneReached, project.riskIdentified, project.changeRequestSubmitted), 3 actions (project.assignWorkPackage, project.moveWorkPackageTo, project.approveChangeRequest).
- [x] T011 [US2] Add Project seed data section to `backend/seed_data.py` — 3 projects (companyId links, EVM values, ownerId=member), 5 phases per project, 6 milestones, 15 work packages with WBS hierarchy (3 levels) and dependencies, 10 time entries, 5 risks (various probability/impact), 4 stakeholders (linked to CRM people), 3 change requests (various statuses), 6 resource allocations. Check if Project module installed before seeding.
- [x] T012 [US2] Verify Project: install module, confirm 9 objects in sidebar, create Project with EVM fields, create Phase (INITIATION), create WorkPackage with parentWorkPackageId (WBS), set dependsOnId, verify kanban for WorkPackage, create Risk (HIGH/HIGH), verify trigger fires, add Stakeholder linked to CRM Person, submit ChangeRequest through pipeline, create ResourceAllocation with allocation%, verify Project→Company customer link, verify member names on all assignee/owner/audit fields.

**Checkpoint**: PMBOK 8 Project fully functional — EVM, WBS, dependencies, Risk, Stakeholder, ChangeRequest, ResourceAllocation, all with Member relations.

---

## Phase 5: User Story 3 — Finance Module (Priority: P3)

**Goal**: 5 objects. Invoice has companyId + classification. Expense has projectId (Project 360°). Budget has classification. All audit→member.

**Independent Test**: Install Finance, create invoice linked to CRM company with classification, create expense linked to project, verify Project 360° and Customer 360° views.

### Implementation for User Story 3

- [x] T013 [P] [US3] Create Finance manifest at `backend/internal/module/modules/finance/manifest.json` per data-model.md: Invoice (12 fields incl. companyId→company, classification, audit→member), Payment (7 fields incl. audit→member), Expense (10 fields incl. projectId→project, audit→member), Account (8 fields incl. audit→member), Budget (10 fields incl. classification, audit→member). 3 relations (Invoice.companyId→company, Payment→Invoice, Expense.projectId→project). 2 triggers, 2 actions.
- [x] T014 [US3] Add Finance seed data to `backend/seed_data.py` — 6 invoices (companyId, classification=CONFIDENTIAL), 8 payments, 10 expenses (projectId links where Project installed), 4 accounts, 2 budgets (classification=INTERNAL). Check Finance + CRM + Project installed before cross-module seeding.
- [x] T015 [US3] Verify Finance: install module, confirm Invoice→Company, Expense→Project cross-module relations, verify classification on Invoice/Budget, verify member names on audit fields, test kanban for Invoice status.

**Checkpoint**: Finance fully functional with Customer 360° + Project 360° + ISO.

---

## Phase 6: User Story 4 — Inventory Module (Priority: P4)

**Goal**: 5 objects. Product has companyId. Warehouse is reference (no audit). All transactional entities audit→member.

**Independent Test**: Install Inventory, create products with companyId, stock movements, verify audit fields show member names.

### Implementation for User Story 4

- [x] T016 [P] [US4] Create Inventory manifest at `backend/internal/module/modules/inventory/manifest.json` per data-model.md: Product (11 fields incl. companyId→company, audit→member), Warehouse (5 fields, no audit — managerId→member), StockMovement (8 fields incl. audit→member), PurchaseOrder (9 fields incl. audit→member), Supplier (8 fields incl. audit→member). 4 relations (StockMovement→Product, StockMovement→Warehouse, PurchaseOrder→Supplier, Product.companyId→company). 2 triggers, 2 actions.
- [x] T017 [US4] Add Inventory seed data to `backend/seed_data.py` — 8 products (companyId), 2 warehouses (managerId=member), 12 stock movements, 4 purchase orders, 5 suppliers. Check if Inventory installed before seeding.
- [x] T018 [US4] Verify Inventory: install module, test Product→Company customer link, verify member names on audit fields, test PurchaseOrder kanban.

**Checkpoint**: Inventory fully functional with customer-centric + Member audit.

---

## Phase 7: User Story 5 — Document Module (Priority: P5)

**Goal**: 4 objects. Document has ISO 9001 doc control + classification + companyId + projectId (Project 360°). authorId→member. Folder/DocumentTemplate are reference entities. DocumentApproval.approverId→member.

**Independent Test**: Install Document, create document with documentNumber/revisionNumber/classification linked to company and project, submit for approval, verify Project 360° and Customer 360°.

### Implementation for User Story 5

- [x] T019 [P] [US5] Create Document manifest at `backend/internal/module/modules/document/manifest.json` per data-model.md: Document (15 fields incl. documentNumber, revisionNumber, companyId→company, projectId→project, authorId→member, classification, audit→member), Folder (3 fields, no audit), DocumentApproval (7 fields incl. approverId→member, audit→member), DocumentTemplate (4 fields, no audit). 6 relations (Document→Folder, Document.companyId→company, Document.projectId→project, Document.authorId→member, DocumentApproval→Document, DocumentApproval.approverId→member). 2 triggers, 1 action.
- [x] T020 [US5] Add Document seed data to `backend/seed_data.py` — 3 folders, 8 documents (documentNumber "DOC-001"-"DOC-008", revisionNumber, classification, companyId, projectId), 4 approvals (approverId=member), 3 templates. Check if Document + CRM + Project installed before cross-module seeding.
- [x] T021 [US5] Verify Document: install module, verify documentNumber/revisionNumber fields, test classification dropdown, verify Document→Company and Document→Project cross-module links, verify authorId/approverId show member names.

**Checkpoint**: Document fully functional with ISO 9001 doc control + Project 360° + Customer 360°.

---

## Phase 8: User Story 6 — Helpdesk Module (Priority: P6)

**Goal**: 4 objects. Ticket has ISO 20000 firstResponseTime + classification + companyId + reporterId→person + assigneeId→member. SLA is reference. KnowledgeBase/CustomerFeedback have classification.

**Independent Test**: Install Helpdesk, create ticket linked to CRM person + company with SLA, verify firstResponseTime, assignee shows member name, classification dropdowns.

### Implementation for User Story 6

- [x] T022 [P] [US6] Create Helpdesk manifest at `backend/internal/module/modules/helpdesk/manifest.json` per data-model.md: Ticket (13 fields incl. reporterId→person, assigneeId→member, companyId→company, slaId→sla, firstResponseTime, classification, audit→member), SLA (5 fields, no audit), KnowledgeBase (8 fields incl. classification, audit→member), CustomerFeedback (8 fields incl. customerId→person, classification, audit→member). 6 relations (Ticket.reporterId→person, Ticket.assigneeId→member, Ticket.companyId→company, Ticket.slaId→sla, CustomerFeedback→Ticket, CustomerFeedback.customerId→person). 2 triggers, 2 actions.
- [x] T023 [US6] Add Helpdesk seed data to `backend/seed_data.py` — 3 SLAs, 10 tickets (reporterId→person, assigneeId=member, companyId, classification=INTERNAL, firstResponseTime), 5 KB articles (classification=PUBLIC), 6 feedback (classification=INTERNAL). Check Helpdesk + CRM installed before cross-module seeding.
- [x] T024 [US6] Verify Helpdesk: install module, confirm Ticket→Person and Ticket→Company cross-module, verify firstResponseTime (ISO 20000), verify assigneeId shows member name, test classification on Ticket/KB/Feedback, test kanban for Ticket status.

**Checkpoint**: Helpdesk fully functional with ISO 20000 SLA + ISO 27001 + customer-centric + Member.

---

## Phase 9: User Story 7 — Procurement Module (Priority: P7)

**Goal**: 4 objects. PurchaseRequest has companyId + projectId (Project 360°) + classification + requesterId→member. Contract/RFQ have classification. All audit→member.

**Independent Test**: Install Procurement, create vendor, submit purchase request linked to company + project with classification, create contract, verify Project 360°.

### Implementation for User Story 7

- [x] T025 [P] [US7] Create Procurement manifest at `backend/internal/module/modules/procurement/manifest.json` per data-model.md: PurchaseRequest (12 fields incl. requesterId→member, companyId→company, projectId→project, classification, audit→member), Vendor (10 fields incl. audit→member), Contract (11 fields incl. classification, audit→member), RFQ (8 fields incl. classification, audit→member). 4 relations (Contract→Vendor, PurchaseRequest.companyId→company, PurchaseRequest.projectId→project, PurchaseRequest.requesterId→member). 1 trigger, 2 actions.
- [x] T026 [US7] Add Procurement seed data to `backend/seed_data.py` — 5 vendors, 6 purchase requests (companyId, projectId, requesterId=member, classification=INTERNAL), 4 contracts (classification=CONFIDENTIAL), 3 RFQs (classification=INTERNAL). Check Procurement + CRM + Project installed before cross-module seeding.
- [x] T027 [US7] Verify Procurement: install module, test Contract→Vendor, verify PurchaseRequest→Company + PurchaseRequest→Project cross-module, test classification on PR/Contract/RFQ, verify requesterId shows member name, test kanban for PurchaseRequest status.

**Checkpoint**: Procurement fully functional with Project 360° + Customer 360° + ISO + Member.

---

## Phase 10: User Story 8 — Marketing Module (Priority: P8)

**Goal**: 5 objects. Campaign has companyId. Lead has classification + assignedTo→member. EmailTemplate/Audience are reference entities. All transactional entities audit→member.

**Independent Test**: Install Marketing, create campaign linked to company, capture leads with classification and assignee, track conversions, verify member names.

### Implementation for User Story 8

- [x] T028 [P] [US8] Create Marketing manifest at `backend/internal/module/modules/marketing/manifest.json` per data-model.md: Campaign (9 fields incl. companyId→company, audit→member), Lead (11 fields incl. assignedTo→member, campaignId→campaign, classification, audit→member), EmailTemplate (5 fields, no audit), Audience (5 fields, no audit), Conversion (7 fields incl. audit→member). 5 relations (Lead→Campaign, Lead.assignedTo→member, Conversion→Lead, Conversion→Campaign, Campaign.companyId→company). 2 triggers, 2 actions.
- [x] T029 [US8] Add Marketing seed data to `backend/seed_data.py` — 4 campaigns (companyId), 10 leads (assignedTo=member, classification=INTERNAL), 3 email templates, 3 audiences, 8 conversions. Check Marketing + CRM installed before cross-module seeding.
- [x] T030 [US8] Verify Marketing: install module, test Lead→Campaign, verify Campaign→Company, test classification on Lead, verify assignedTo shows member name, test kanban for Lead status.

**Checkpoint**: Marketing fully functional with customer-centric + ISO + Member.

---

## Phase 11: Polish & Cross-Cutting Concerns

**Purpose**: End-to-end validation — all modules, ISO compliance, PMBOK 8, Member relations, Customer 360°, Project 360°, performance.

- [x] T031 Install all 8 modules in a single workspace and verify no conflicts (object name collisions, FK failures, Member relation resolution)
- [x] T032 [P] Run full `backend/seed_data.py` with all modules installed — verify 250+ records seeded with Member references, ISO fields, customer links, PMBOK structure, and Project 360° links
- [x] T033 [P] Verify workflow builder palette shows all 17 triggers + 15 actions from all modules
- [x] T034 [P] Run `npx vite build` in `app/` — confirm zero errors and zero warnings
- [x] T035 [P] Run existing `backend/e2e_test.py` — confirm all existing tests still pass
- [x] T036 Verify Customer 360° view: open CRM Company detail → confirm related records from all installed modules (Employees, Projects, Invoices, Documents, Tickets, PurchaseRequests, Campaigns)
- [x] T037 Verify Project 360° view: open Project detail → confirm linked Expenses, Documents, PurchaseRequests from Finance/Document/Procurement modules
- [x] T038 Verify Member relations: confirm all assignee/owner/audit fields across all modules display member names (not UUIDs) in list views and detail pages
- [x] T039 Verify ISO 27001 classification: spot-check 3 entities (Employee, Invoice, Ticket) — confirm PUBLIC/INTERNAL/CONFIDENTIAL/RESTRICTED dropdown in both light and dark themes
- [x] T040 Verify ISO 9001 audit trail: confirm createdBy/modifiedBy display member names on record detail pages
- [x] T041 Verify ISO 9001 document control: create Document — confirm documentNumber and revisionNumber fields present
- [x] T042 Verify ISO 20000 SLA: create Ticket with SLA — confirm firstResponseTime field present
- [x] T043 Verify PMBOK 8: create Project with EVM fields → create Phases → create WorkPackage WBS hierarchy → set dependsOnId → create Risk → add Stakeholder → submit ChangeRequest → create ResourceAllocation. Full PMBOK workflow.
- [x] T044 Verify performance: list page load for any module's objects stays under 2 seconds with all 8 modules + Member installed

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: Depends on T001 (embed) — T004 (Member) is the critical path
- **User Stories (Phase 3–10)**: ALL depend on Phase 1 + Phase 2 (Member must exist)
  - All 8 manifest tasks can run in parallel (different files)
  - Seed data tasks depend on manifest completion (same file — sequential)
  - Verification tasks depend on both manifest + seed data
- **Polish (Phase 11)**: Depends on all 8 modules installed

### User Story Dependencies

All 8 user stories can start after Phase 2. No inter-story dependencies:
- **US1 (HRM)**: companyId→company, audit→member (both pre-installed)
- **US2 (Project)**: companyId→company, ownerId→member, contactPersonId→person
- **US3 (Finance)**: companyId→company, projectId→project (cross-module, skipped if absent)
- **US4 (Inventory)**: companyId→company, managerId→member
- **US5 (Document)**: companyId→company, projectId→project, authorId/approverId→member
- **US6 (Helpdesk)**: reporterId→person, assigneeId→member, companyId→company
- **US7 (Procurement)**: companyId→company, projectId→project, requesterId→member
- **US8 (Marketing)**: companyId→company, assignedTo→member

### Parallel Opportunities

All 8 manifest tasks can run simultaneously:
```bash
Task: T007 [US1] Create HRM manifest
Task: T010 [US2] Create Project manifest
Task: T013 [US3] Create Finance manifest
Task: T016 [US4] Create Inventory manifest
Task: T019 [US5] Create Document manifest
Task: T022 [US6] Create Helpdesk manifest
Task: T025 [US7] Create Procurement manifest
Task: T028 [US8] Create Marketing manifest
```

i18n tasks parallel:
```bash
Task: T002 Add English translations
Task: T003 Add Vietnamese translations
```

Polish validation tasks parallel:
```bash
Task: T032 Run seed_data.py
Task: T033 Verify workflow palette
Task: T034 Run vite build
Task: T035 Run e2e tests
```

---

## Implementation Strategy

### MVP First (US1 Only)

1. Phase 1: Setup (T001–T003)
2. Phase 2: Foundational — **T004 (Member) is critical path**
3. Phase 3: HRM (T007–T009)
4. **STOP**: Verify Member names display, ISO fields work, customer link works
5. Demo: proves core Member + ISO + customer-centric module system

### Incremental Delivery

1. Setup + Foundational (Member) → Core ready
2. HRM → Member + ISO + customer validated → MVP
3. Project (PMBOK 8) → Full PMBOK validation (EVM, WBS, Risk, etc.)
4. Finance → Project 360° validated (Expense→Project)
5. Inventory → Customer-centric validated
6. Document → ISO 9001 doc control + Project 360° validated
7. Helpdesk → ISO 20000 SLA validated
8. Procurement → Triple cross-module (company + project + member) validated
9. Marketing → Full suite complete
10. Polish → Cross-module + ISO + PMBOK + Member + 360° final validation

### Parallel Strategy

1. Setup + Foundational (critical: Member entity)
2. Create all 8 manifests in parallel
3. Seed data sections sequentially (same file)
4. Install and verify each module
5. Final polish

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps to spec user stories
- **T004 (Member entity) is the single critical-path task** — all modules depend on it
- All createdBy/modifiedBy/assigneeId/ownerId fields are RELATION → member (not UUID)
- Cross-module relations (companyId, projectId, member) gracefully skipped if target not installed
- Project module has 9 entities (PMBOK 8) — largest module
- Seed data must populate Member UUIDs, ISO classification values, EVM amounts, WBS hierarchy
- Commit order: T004 (Member) → one module per commit → seed data → polish
