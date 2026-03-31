# Feature Specification: Missing Modules for a Complete BPMS

**Feature Branch**: `001-bpms-modules`
**Created**: 2026-03-31
**Status**: Draft
**Input**: User description: "Missing Modules for a Complete BPMS"

## Clarifications

### Session 2026-03-31

- Q: Which ISO standards must modules follow? → A: ISO 9001 (Quality Management) + ISO 27001 (Information Security) + ISO 20000 (IT Service Management). All modules MUST include audit trail fields (created_by, modified_by) and support approval workflows. Document module MUST follow ISO 9001 document control (revision numbering, mandatory approval). Helpdesk module MUST align with ISO 20000 SLA governance. All modules MUST support data classification per ISO 27001.
- Q: Customer-centric linking scope? → A: All 8 modules MUST link their primary entities to CRM Person or Company via optional `customerId` or `companyId` RELATION fields. This ensures every module supports customer-centric views — e.g., a Company detail page shows invoices, tickets, projects, documents, purchase orders, campaigns, and employee interactions all linked to that customer.
- Q: ISO 9001 audit trail field scope? → A: Add `createdBy` and `modifiedBy` (UUID) audit fields to primary/transactional entities only (~25). Skip static reference entities: Department, SLA, Warehouse, Folder, Audience, DocumentTemplate, EmailTemplate. System `created_at`/`updated_at` timestamps already cover temporal auditing for all entities.
- Q: ISO 27001 data classification — which entities? → A: Add `classification` (SELECT: PUBLIC/INTERNAL/CONFIDENTIAL/RESTRICTED) to sensitive-content entities only (~12): Document, Invoice, Contract, Payroll, Employee, Ticket, KnowledgeBase, Budget, PurchaseRequest, Lead, RFQ, CustomerFeedback.
- Q: ISO 20000 SLA governance — scope beyond Helpdesk? → A: Helpdesk only. SLA entities, ticket first-response tracking, and escalation workflows are scoped exclusively to the Helpdesk module. Other modules do not require SLA governance fields.
- Q: Should Project module Agile entities (Sprint, Issue) be replaced with PMBOK equivalents? → A: Hybrid PMBOK 8 approach. Rename Sprint→Phase (flexible SELECT status: INITIATION/PLANNING/EXECUTION/MONITORING/CLOSING or custom), rename Issue→WorkPackage (keeps kanban pipeline OPEN/IN_PROGRESS/RESOLVED/CLOSED). PMBOK 8 is principle-based and supports visual management boards. Keep Milestone and TimeEntry as-is.
- Q: Which PMBOK 8 performance domain entities to add? → A: Add Risk (Uncertainty domain) + Stakeholder (Stakeholder domain). Project module grows from 5 to 7 entities: Project, Phase, Milestone, WorkPackage, TimeEntry, Risk, Stakeholder.
- Q: Should Project entity include PMBOK 8 Earned Value Management fields? → A: Yes. Add 5 EVM CURRENCY fields to Project: plannedValue (PV), earnedValue (EV), actualCost (AC), scheduleVariance (SV = EV - PV), costVariance (CV = EV - AC). Covers PMBOK 8 Measurement performance domain.
- Q: WBS hierarchy + ChangeRequest? → A: (1) Add `parentWorkPackageId` (UUID, self-reference) to WorkPackage for WBS tree decomposition. Follows existing Department/Folder self-reference pattern. (2) Add ChangeRequest entity with formal approval pipeline (DRAFT/SUBMITTED/UNDER_REVIEW/APPROVED/REJECTED/IMPLEMENTED). Project module grows to 8 entities: Project, Phase, Milestone, WorkPackage, TimeEntry, Risk, Stakeholder, ChangeRequest.
- Q: Should Project module workflow triggers reflect PMBOK 8? → A: Balanced approach — 4 triggers: `project.workPackageCreated`, `project.milestoneReached`, `project.riskIdentified`, `project.changeRequestSubmitted`. 3 actions: `project.assignWorkPackage`, `project.moveWorkPackageTo`, `project.approveChangeRequest`.
- Q: How to handle user/member references across all modules? → A: Create a core `Member` metadata object auto-created per workspace (not a module). All assigneeId/ownerId/requesterId/approverId fields across all modules become RELATION → member. Fixes ~15+ raw UUID fields. ISO 9001 audit fields (createdBy/modifiedBy) also become RELATION → member. Requires one foundational task to create Member metadata + table during workspace initialization.
- Q: Should other modules add projectId for Project 360° view? → A: Add optional `projectId` (RELATION → project, cross-module) to 3 entities: Finance.Expense (project costs), Document.Document (project documentation), Procurement.PurchaseRequest (project procurement). Skipped gracefully if Project module not installed. Enables Project detail page to aggregate expenses, documents, and purchase requests.
- Q: ResourceAllocation entity for PMBOK Team domain? → A: Yes. Add ResourceAllocation junction entity: projectId (→Project), memberId (→Member), phaseId (→Phase, optional), role (TEXT), allocationPercent (PERCENT), startDate, endDate. Project module grows to 9 entities. Enables "team for this project" and "projects for this member" views.
- Q: WorkPackage dependency tracking for PMBOK Schedule? → A: Add `dependsOnId` (RELATION → workPackage, self-reference) for simple single-predecessor Finish-to-Start dependency. Covers 80% of scheduling needs using the proven self-reference pattern.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Install HRM Module (Priority: P1)

An HR manager installs the Human Resources Management module from the module list. After installation, they immediately see Employee, Department, LeaveRequest, Attendance, and Payroll objects in the sidebar. They create departments, add employees linked to departments, and submit leave requests — all without any code changes or restarts.

**Why this priority**: HRM is the most universally needed business module after CRM. Every organization with employees needs to track people, departments, leave, and attendance. It also validates that the module system scales beyond the original CRM module.

**Independent Test**: Install the HRM module via the metadata API, verify all 5 objects appear in the UI, create records for each object type, and confirm relations (employee → department) work correctly in both list and detail views.

**Acceptance Scenarios**:

1. **Given** a workspace with only CRM installed, **When** the admin installs the HRM module, **Then** 5 new objects (Employee, Department, LeaveRequest, Attendance, Payroll) appear in the sidebar and are fully queryable.
2. **Given** HRM is installed, **When** a user creates an Employee and links them to a Department, **Then** the department detail page shows the employee in its related records.
3. **Given** HRM is installed, **When** a user submits a LeaveRequest with status PENDING, **Then** workflow triggers (`hrm.leaveRequested`) fire and the request appears in the leave request list with correct status badge.
4. **Given** HRM is installed, **When** a user views the Attendance list for today, **Then** they see check-in/check-out records with duration calculated.

---

### User Story 2 - Install Project Management Module (Priority: P2)

A project manager installs the PMBOK 8-aligned Project module to track projects, phases, milestones, work packages, and time entries. They create a project, define phases (INITIATION/PLANNING/EXECUTION/MONITORING/CLOSING), set milestones, break work into work packages, and track work packages through a pipeline (OPEN → IN_PROGRESS → RESOLVED → CLOSED) using the kanban board.

**Why this priority**: Project management is a core BPM function following PMBOK 8 principles (principle-based, outcome-driven, supporting predictive/adaptive/hybrid approaches). It exercises the kanban/pipeline UI with PMBOK-aligned terminology and adds time-tracking.

**Independent Test**: Install the Project module, create a project with phases and milestones, add work packages with pipeline stages, verify kanban view works for work packages, and log time entries.

**Acceptance Scenarios**:

1. **Given** the Project module is installed, **When** a user creates a Project and adds Milestones, **Then** milestones appear as related records on the project detail page with due dates and completion status.
2. **Given** the Project module is installed, **When** a user creates Phases (INITIATION, PLANNING, EXECUTION), **Then** phases appear linked to the project with start/end dates and status.
3. **Given** the Project module is installed, **When** a user views WorkPackages in kanban mode, **Then** work packages are grouped by stage (OPEN, IN_PROGRESS, RESOLVED, CLOSED) and can be dragged between columns.
4. **Given** the Project module is installed, **When** a user logs a TimeEntry against a work package, **Then** the total hours are visible on the work package detail and the project summary.
5. **Given** the Project module is installed, **When** a user creates a Risk with probability=HIGH and impact=HIGH, **Then** the risk appears in the project's risk register with status IDENTIFIED and the workflow trigger (`project.riskIdentified`) fires.
6. **Given** the Project module is installed, **When** a user adds a Stakeholder linked to a CRM Person, **Then** the stakeholder shows engagement level and influence and appears on the project detail page.
7. **Given** the Project module is installed, **When** a user submits a ChangeRequest, **Then** it enters the approval pipeline (DRAFT→SUBMITTED→UNDER_REVIEW→APPROVED/REJECTED) and the kanban board shows change requests by status.
8. **Given** a WorkPackage has child work packages, **When** a user views the parent, **Then** the WBS hierarchy is visible in related records.
9. **Given** the Project module is installed, **When** a user creates ResourceAllocations linking Members to a Project with roles and allocation percentages, **Then** the project detail page shows the team roster and each member's detail shows their project assignments.

---

### User Story 3 - Install Finance Module (Priority: P3)

A finance team member installs the Finance module to manage invoices, payments, expenses, accounts, and budgets. They create invoices linked to CRM companies, record payments against invoices, track expenses by category, and monitor budget utilization.

**Why this priority**: Finance ties directly to CRM (invoices → companies) and validates cross-module relations. Currency fields and calculated totals exercise the metadata engine's type system.

**Independent Test**: Install Finance module, create an invoice linked to a CRM company, record a payment, verify the invoice status updates, and check that expense categories aggregate correctly.

**Acceptance Scenarios**:

1. **Given** Finance and CRM are both installed, **When** a user creates an Invoice and links it to a Company, **Then** the company detail page shows the invoice in related records and the invoice shows the company name.
2. **Given** an Invoice exists with amount $10,000, **When** a user records a Payment of $5,000, **Then** the invoice shows as PARTIALLY_PAID with balance of $5,000.
3. **Given** Finance is installed, **When** a user creates Expenses across categories, **Then** the expense list supports filtering by category and the total amount is visible.

---

### User Story 4 - Install Inventory Module (Priority: P4)

A warehouse manager installs the Inventory module to track products, warehouses, stock movements, purchase orders, and suppliers. They manage product catalog, record stock in/out movements, and create purchase orders linked to suppliers.

**Why this priority**: Inventory is essential for product-based businesses and introduces stock-tracking concepts (movements, quantities) that test the metadata engine with more complex business logic.

**Independent Test**: Install Inventory module, create products and warehouses, record stock movements, create a purchase order linked to a supplier, and verify stock quantities update correctly.

**Acceptance Scenarios**:

1. **Given** Inventory is installed, **When** a user creates a Product and records a StockMovement of type IN with quantity 100, **Then** the product shows current stock of 100.
2. **Given** a Product has stock of 100, **When** a StockMovement of type OUT with quantity 30 is recorded, **Then** the product shows current stock of 70.
3. **Given** Inventory is installed, **When** a user creates a PurchaseOrder linked to a Supplier with line items, **Then** the supplier detail page shows the purchase order in related records.

---

### User Story 5 - Install Document Management Module (Priority: P5)

An office administrator installs the Document module to organize documents in folders, track document versions, route documents for approval, and use document templates. They upload documents, organize into folders, and send documents through an approval workflow.

**Why this priority**: Document management is a common BPM need that exercises the attachment system and introduces approval workflows, validating the workflow builder integration.

**Independent Test**: Install Document module, create folders, add documents to folders, submit a document for approval, and verify the approval workflow triggers.

**Acceptance Scenarios**:

1. **Given** Document module is installed, **When** a user creates a Folder and adds Documents, **Then** documents appear as related records within the folder and can be browsed hierarchically.
2. **Given** a Document exists, **When** a user submits it for Approval, **Then** the document status changes to PENDING_APPROVAL and the assigned approver sees it in their pending approvals list.
3. **Given** Document module is installed, **When** a user creates a Template, **Then** new documents can be initialized from that template with pre-filled content.

---

### User Story 6 - Install Helpdesk Module (Priority: P6)

A support team lead installs the Helpdesk module to manage support tickets, define SLAs, build a knowledge base, and collect customer feedback. They create tickets linked to CRM contacts, track SLA compliance, and publish knowledge base articles.

**Why this priority**: Helpdesk directly extends CRM (tickets → people/companies) and adds SLA-based workflow triggers which test time-based automation capabilities.

**Independent Test**: Install Helpdesk module, create tickets linked to CRM people, define SLAs, verify ticket status pipeline works in kanban, and create knowledge base articles.

**Acceptance Scenarios**:

1. **Given** Helpdesk and CRM are both installed, **When** a user creates a Ticket linked to a Person, **Then** the person detail page shows the ticket in related records and the ticket shows contact information.
2. **Given** an SLA is defined with 4-hour response time, **When** a Ticket is created with that SLA, **Then** the ticket shows the SLA deadline and workflow triggers (`helpdesk.slaBreach`) are available.
3. **Given** Helpdesk is installed, **When** a user creates a KnowledgeBase article, **Then** it is searchable and can be linked to tickets as a resolution reference.

---

### User Story 7 - Install Procurement Module (Priority: P7)

A procurement officer installs the Procurement module to manage purchase requests, vendors, contracts, and requests for quotation (RFQs). They submit purchase requests, manage vendor relationships, track contracts, and run RFQ processes.

**Why this priority**: Procurement connects to Finance (purchase orders → invoices) and Inventory (procurement → stock), validating multi-module cross-references.

**Independent Test**: Install Procurement module, create vendors, submit purchase requests, create contracts with expiry dates, and generate RFQs.

**Acceptance Scenarios**:

1. **Given** Procurement is installed, **When** a user creates a PurchaseRequest with line items and submits it, **Then** the request enters an approval pipeline (DRAFT → SUBMITTED → APPROVED → ORDERED → RECEIVED).
2. **Given** Procurement is installed, **When** a user creates a Contract with a Vendor, **Then** the vendor detail page shows the contract with start/end dates and status.
3. **Given** Procurement is installed, **When** a user creates an RFQ and sends it to multiple Vendors, **Then** each vendor's response can be recorded and compared.

---

### User Story 8 - Install Marketing Module (Priority: P8)

A marketing manager installs the Marketing module to manage campaigns, track leads, create email templates, define audiences, and measure conversions. They create campaigns linked to audiences, track lead sources, and measure campaign performance.

**Why this priority**: Marketing connects to CRM (leads → people, campaigns → companies) and rounds out the full business suite. Lead scoring and conversion tracking exercise calculated/derived field concepts.

**Independent Test**: Install Marketing module, create a campaign with an audience, track leads from that campaign, and verify conversion records link back to both the campaign and the CRM contact.

**Acceptance Scenarios**:

1. **Given** Marketing and CRM are both installed, **When** a user creates a Campaign and assigns an Audience, **Then** the campaign shows audience size and the audience members are linked to CRM people.
2. **Given** a Campaign is active, **When** a new Lead is captured with that campaign as source, **Then** the campaign metrics update to reflect the new lead and the lead appears in both the campaign detail and the CRM people list.
3. **Given** Marketing is installed, **When** a user creates an EmailTemplate, **Then** it is available for selection in workflow actions (`marketing.sendCampaignEmail`).

---

### Edge Cases

- What happens when a module is installed that has relations to objects from a module that is NOT installed? The relation field MUST be skipped gracefully — no errors, the field is simply omitted.
- What happens when a user attempts to install the same module twice? The system MUST reject the duplicate installation with a clear error message.
- How does the system handle two modules that define objects with the same nameSingular? The second installation MUST fail with a conflict error identifying the collision.
- What happens when a module manifest references a field type not supported by the system? Installation MUST fail with a validation error before any DDL is executed.
- How does seed data behave when multiple modules are installed in different orders? Seed scripts MUST check for module installation status and skip records for uninstalled modules.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST support installation of each module independently via a JSON manifest file, with no code changes or application restarts required.
- **FR-002**: Each module MUST define its objects, fields, relations, workflow triggers, and workflow actions entirely within its manifest.json file.
- **FR-003**: Upon installation, all module objects MUST be immediately queryable via the GraphQL API and visible in the frontend sidebar.
- **FR-004**: Cross-module relations MUST work when both referenced modules are installed. If the target module is not installed, the relation field MUST be skipped gracefully during installation.
- **FR-005**: Each module MUST include a seed data script that populates realistic sample records for demonstration and testing purposes.
- **FR-006**: Module workflow triggers and actions MUST auto-register in the workflow builder palette upon installation, with no frontend code changes.
- **FR-007**: Each module MUST use only the existing 16 field types — no new field types are introduced.
- **FR-008**: The system MUST prevent duplicate module installation within the same workspace.
- **FR-009**: Each module's objects MUST support all existing UI features: inline editing, filtering, sorting, column reorder, side panel, and kanban view (for objects with SELECT/pipeline fields).
- **FR-010**: Module manifests MUST follow the established naming conventions: camelCase for field names, Tabler icon names for icons, SVG paths for workflow node icons.
- **FR-011**: Primary/transactional entities (~25) MUST include ISO 9001 audit trail fields: `createdBy` (UUID), `modifiedBy` (UUID) to track accountability. Static reference entities (Department, SLA, Warehouse, Folder, Audience, DocumentTemplate, EmailTemplate) are exempt. System-level `created_at`/`updated_at` timestamps satisfy temporal audit requirements for all entities.
- **FR-012**: The Document module MUST follow ISO 9001 document control: controlled document numbering (`documentNumber`), mandatory revision tracking (`revisionNumber`), and approval-before-publish workflow.
- **FR-013**: The Helpdesk module MUST align with ISO 20000 IT Service Management: SLAs MUST define response and resolution targets by priority, tickets MUST track first-response time, and escalation rules MUST be configurable via workflow triggers.
- **FR-014**: Sensitive-content entities (~12) MUST include an ISO 27001 data classification field (`classification`: PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED): Document, Invoice, Contract, Payroll, Employee, Ticket, KnowledgeBase, Budget, PurchaseRequest, Lead, RFQ, CustomerFeedback.
- **FR-015**: All modules MUST link their primary entities to CRM via optional `customerId` (→ Person) or `companyId` (→ Company) RELATION fields. This enables a unified customer 360° view where a Company or Person detail page aggregates records from all installed modules.
- **FR-016**: The system MUST auto-create a core `Member` metadata object per workspace during workspace initialization. All assignee, owner, requester, approver, and ISO 9001 audit fields (createdBy, modifiedBy) across all modules MUST use RELATION → member instead of raw UUID. The Member entity syncs with `core.workspace_member` and provides name display, dropdown picker, and relation links in the UI.
- **FR-017**: Finance.Expense, Document.Document, and Procurement.PurchaseRequest MUST include an optional `projectId` (RELATION → project, cross-module) to enable Project 360° views. The relation MUST be skipped gracefully if the Project module is not installed.
- **FR-018**: The sidebar navigation MUST be dynamically generated from installed module metadata, grouped by module name with collapsible sections. The hardcoded CRM-only navigation MUST be replaced with a metadata-driven sidebar that automatically shows all installed module objects. Each module section MUST display the module icon and label, with individual object links using their metadata icon and labelPlural. The Member entity (core) MUST be excluded from the sidebar.

### Key Entities

- **Member**: (Core — auto-created per workspace, not a module entity.) A workspace member synced from `core.workspace_member`. Attributes: name, email, avatarUrl, role, status (ACTIVE/INACTIVE). All assigneeId, ownerId, requesterId, approverId, createdBy, modifiedBy fields across all modules use RELATION → member.
- **Employee**: A person employed by the organization. Attributes: name, email, department, position, hire date, salary, status (ACTIVE/ON_LEAVE/TERMINATED), companyId (CRM Company — customer-centric: tracks which client an employee serves). Related to Department.
- **Department**: An organizational unit. Attributes: name, description, head (employee), parent department (self-referencing).
- **LeaveRequest**: A request for time off. Attributes: employee, leave type (ANNUAL/SICK/PERSONAL/UNPAID), start date, end date, status (PENDING/APPROVED/REJECTED/CANCELLED), approver.
- **Attendance**: A daily check-in/check-out record. Attributes: employee, date, check-in time, check-out time, hours worked, status (PRESENT/ABSENT/LATE/HALF_DAY).
- **Payroll**: A monthly pay record. Attributes: employee, period, base salary, deductions, bonuses, net pay, status (DRAFT/PROCESSED/PAID), classification (ISO 27001).
- **Project**: A PMBOK 8-aligned project with EVM tracking. Attributes: name, description, status (INITIATING/PLANNING/EXECUTING/MONITORING_CONTROLLING/CLOSING/COMPLETED/CANCELLED), start date, end date, owner, companyId (CRM Company — customer-centric link), plannedValue (EVM PV — CURRENCY), earnedValue (EVM EV — CURRENCY), actualCost (EVM AC — CURRENCY), scheduleVariance (EVM SV — CURRENCY), costVariance (EVM CV — CURRENCY).
- **Milestone**: A significant checkpoint. Attributes: name, project, due date, status (PENDING/COMPLETED), description.
- **Phase**: A PMBOK 8 project phase (formerly Sprint). Attributes: name, project, start date, end date, goal, status (INITIATION/PLANNING/EXECUTION/MONITORING/CLOSING). Supports flexible phase definitions per PMBOK 8 tailoring.
- **WorkPackage**: A trackable deliverable unit in the WBS (formerly Issue). Attributes: title, description, project, assigneeId (→ Member), priority (LOW/MEDIUM/HIGH/CRITICAL), status (OPEN/IN_PROGRESS/RESOLVED/CLOSED), type (DELIVERABLE/ACTIVITY/TASK/MILESTONE_TASK), phaseId (→ Phase), parentWorkPackageId (UUID, self-reference for WBS hierarchy), dependsOnId (RELATION → WorkPackage, self-reference for Finish-to-Start dependency). Supports kanban visual management per PMBOK 8.
- **TimeEntry**: A logged work period. Attributes: user, project, work package, hours, date, description.
- **Risk**: A PMBOK 8 risk register entry (Uncertainty domain). Attributes: title, description, project, probability (LOW/MEDIUM/HIGH/VERY_HIGH), impact (LOW/MEDIUM/HIGH/VERY_HIGH), riskResponse (AVOID/MITIGATE/TRANSFER/ACCEPT), status (IDENTIFIED/ANALYZING/RESPONDING/MONITORING/CLOSED), owner, category.
- **Stakeholder**: A PMBOK 8 stakeholder register entry (Stakeholder domain). Attributes: name, project, role, influence (LOW/MEDIUM/HIGH), engagement (UNAWARE/RESISTANT/NEUTRAL/SUPPORTIVE/LEADING), contactPersonId (→ CRM Person), notes.
- **ChangeRequest**: A PMBOK 8 change management record. Attributes: title, description, project, requestedBy (→ Member), priority (LOW/MEDIUM/HIGH/CRITICAL), status (DRAFT/SUBMITTED/UNDER_REVIEW/APPROVED/REJECTED/IMPLEMENTED), impact (LOW/MEDIUM/HIGH), category (SCOPE/SCHEDULE/COST/QUALITY/RESOURCE), approvedBy (→ Member), approvalDate, implementationDate.
- **ResourceAllocation**: A PMBOK 8 Team domain junction entity for resource management. Attributes: projectId (→ Project), memberId (→ Member), phaseId (→ Phase, optional), role (TEXT — e.g., "Project Manager", "Developer", "QA Lead"), allocationPercent (PERCENT), startDate, endDate.
- **Invoice**: A billing document. Attributes: number, company (CRM), amount, tax, total, status (DRAFT/SENT/PARTIALLY_PAID/PAID/OVERDUE/CANCELLED), due date, classification (ISO 27001).
- **Payment**: A received payment. Attributes: invoice, amount, date, method (BANK_TRANSFER/CREDIT_CARD/CASH/CHECK), reference number.
- **Expense**: A business expenditure. Attributes: title, amount, category (TRAVEL/OFFICE/SOFTWARE/EQUIPMENT/MARKETING/OTHER), date, status (PENDING/APPROVED/REJECTED/REIMBURSED), projectId (→ Project, cross-module — tracks project costs).
- **Account**: A financial account. Attributes: name, type (ASSET/LIABILITY/EQUITY/REVENUE/EXPENSE), balance, currency, status (ACTIVE/INACTIVE).
- **Budget**: A financial plan. Attributes: name, department, fiscal year, total amount, spent amount, remaining, status (DRAFT/ACTIVE/CLOSED), classification (ISO 27001).
- **Product**: A saleable or trackable item. Attributes: name, SKU, description, category, unit price, unit of measure, status (ACTIVE/DISCONTINUED).
- **Warehouse**: A storage location. Attributes: name, address, capacity, manager, status (ACTIVE/INACTIVE).
- **StockMovement**: Inventory change record. Attributes: product, warehouse, type (IN/OUT/TRANSFER/ADJUSTMENT), quantity, date, reference.
- **PurchaseOrder**: An order to a supplier. Attributes: supplier, order number, status (DRAFT/SUBMITTED/CONFIRMED/RECEIVED/CANCELLED), total, date.
- **Supplier**: An external vendor. Attributes: name, contact email, phone, address, payment terms, status (ACTIVE/INACTIVE).
- **Document**: A managed file. Attributes: title, folder, version, status (DRAFT/PUBLISHED/ARCHIVED), author, file type, documentNumber (ISO 9001 controlled numbering), revisionNumber (ISO 9001 revision tracking), classification (ISO 27001), companyId (CRM Company — customer-centric link), projectId (→ Project, cross-module — project documentation).
- **Folder**: A container for documents. Attributes: name, parent folder (self-referencing), description.
- **DocumentApproval**: An approval request. Attributes: document, approver, status (PENDING/APPROVED/REJECTED), comments, date.
- **DocumentTemplate**: A reusable template. Attributes: name, description, content, category.
- **Ticket**: A support request. Attributes: title, description, reporter (CRM person), assignee, priority (LOW/MEDIUM/HIGH/URGENT), status (NEW/OPEN/IN_PROGRESS/WAITING/RESOLVED/CLOSED), firstResponseTime (ISO 20000), classification (ISO 27001).
- **SLA**: Service level agreement. Attributes: name, response time (hours), resolution time (hours), priority level.
- **KnowledgeBase**: A help article. Attributes: title, content, category, tags, status (DRAFT/PUBLISHED/ARCHIVED), classification (ISO 27001).
- **CustomerFeedback**: Satisfaction record. Attributes: ticket, rating (1-5), comment, date, customer (CRM person), classification (ISO 27001).
- **PurchaseRequest**: Internal buy request. Attributes: title, requester, department, total, status (DRAFT/SUBMITTED/APPROVED/ORDERED/RECEIVED/CANCELLED), companyId (CRM Company — customer-centric: tracks which client the purchase serves), projectId (→ Project, cross-module — project procurement).
- **Vendor**: A procurement partner. Attributes: name, contact, email, phone, category, rating, status (ACTIVE/INACTIVE/BLACKLISTED).
- **Contract**: A legal agreement. Attributes: vendor, title, start date, end date, value, status (DRAFT/ACTIVE/EXPIRED/TERMINATED), auto-renew flag, classification (ISO 27001).
- **RFQ**: Request for quotation. Attributes: title, description, deadline, status (DRAFT/SENT/CLOSED), vendors invited, classification (ISO 27001).
- **Campaign**: A marketing initiative. Attributes: name, type (EMAIL/SOCIAL/ADS/EVENT), status (DRAFT/ACTIVE/PAUSED/COMPLETED), start date, end date, budget, companyId (CRM Company — customer-centric link).
- **Lead**: A potential customer. Attributes: name, email, source (campaign), status (NEW/CONTACTED/QUALIFIED/CONVERTED/LOST), score, classification (ISO 27001).
- **EmailTemplate**: Reusable email layout. Attributes: name, subject, body, category, status (DRAFT/ACTIVE).
- **Audience**: A targetable group. Attributes: name, description, criteria, size, status (ACTIVE/ARCHIVED).
- **Conversion**: A tracked success event. Attributes: lead, campaign, type (SIGNUP/PURCHASE/SUBSCRIPTION), date, value.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: All 8 modules can be installed independently in under 5 seconds each, with all objects immediately visible and functional in the UI.
- **SC-002**: Each module's objects support all existing CRUD operations (create, read, update, delete) through the UI within 2 clicks of navigation.
- **SC-003**: Cross-module relations (e.g., Invoice → Company, Ticket → Person) display correctly on both sides of the relationship in under 1 second.
- **SC-004**: The workflow builder palette shows all module-contributed triggers and actions immediately after module installation without page reload.
- **SC-005**: Seed data for all 8 modules (combined 200+ records) loads successfully in under 30 seconds.
- **SC-006**: Users can switch between any module's objects via the sidebar with consistent navigation, filtering, sorting, and inline editing across all modules.
- **SC-007**: All module objects with pipeline/status fields display correctly in kanban view with drag-and-drop stage transitions.
- **SC-008**: Installing all 8 modules in a single workspace does not degrade list page load time beyond 2 seconds for any object type.

## Assumptions

- The existing module system (manifest.json → registry.Install()) is sufficient for all 8 modules without structural changes to the installer.
- All modules use only the 16 existing field types — no new field types are needed.
- Cross-module relations are optional: each module functions independently even if the target module is not installed.
- The CRM module is already installed and serves as the reference implementation for module structure.
- Seed data scripts follow the same pattern as the existing `seed_data.py` (GraphQL mutations via HTTP).
- Module manifests are embedded in the Go binary (loaded from `backend/internal/module/modules/<name>/manifest.json`).
- The existing UI components (RecordListPage, RecordDetailPage, KanbanBoard, SidePanel, EditableCell) handle all new object types without modification.
- Workflow triggers/actions for each module follow the established naming convention (`<module>.<eventName>`).
- No module requires background jobs, scheduled tasks, or real-time calculations at the database level — all logic is handled through the workflow engine or UI-level display.
- i18n translations for module labels will be added to both en.json and vi.json.
