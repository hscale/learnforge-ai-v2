# Data Model: Missing Modules for a Complete BPMS

**Date**: 2026-03-31
**Branch**: `001-bpms-modules`

## Cross-Cutting Field Conventions

### Core Member Entity (auto-created per workspace)
All assignee, owner, requester, approver, and audit fields use RELATION → member.

### ISO 9001 Audit Trail (on ~30 transactional entities)
| Field | Type | Notes |
|-------|------|-------|
| createdBy | RELATION | → Member (who created) |
| modifiedBy | RELATION | → Member (who last modified) |

**Exempt entities** (static reference): Department, SLA, Warehouse, Folder, Audience, DocumentTemplate, EmailTemplate

### ISO 27001 Data Classification (on ~12 sensitive entities)
| Field | Type | Notes |
|-------|------|-------|
| classification | SELECT | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |

**Applies to**: Document, Invoice, Contract, Payroll, Employee, Ticket, KnowledgeBase, Budget, PurchaseRequest, Lead, RFQ, CustomerFeedback

### Customer-Centric Links (on all primary entities)
| Field | Type | Notes |
|-------|------|-------|
| companyId | RELATION | → CRM Company (cross-module, optional) |

### Project 360° Links (on 3 cross-module entities)
| Field | Type | Notes |
|-------|------|-------|
| projectId | RELATION | → Project (cross-module, optional) |

**Applies to**: Finance.Expense, Document.Document, Procurement.PurchaseRequest

## Module Overview

| Module | Objects | Relations | Triggers | Actions | Key ISO/PMBOK Features |
|--------|---------|-----------|----------|---------|----------------------|
| Core | 1 (Member) | 0 | 0 | 0 | All audit/assignee targets |
| HRM | 5 | 6 | 2 | 2 | 9001 audit, 27001 on Employee/Payroll |
| Project | 9 | 12 | 4 | 3 | PMBOK 8: EVM, WBS, Risk, Stakeholder, ChangeRequest, ResourceAllocation |
| Finance | 5 | 3 | 2 | 2 | 9001 audit, 27001 on Invoice/Budget, projectId |
| Inventory | 5 | 4 | 2 | 2 | 9001 audit, companyId on Product |
| Document | 4 | 4 | 2 | 1 | 9001 doc control, 27001, projectId |
| Helpdesk | 4 | 4 | 2 | 2 | 20000 SLA, 27001, companyId |
| Procurement | 4 | 3 | 1 | 2 | 27001, projectId, companyId |
| Marketing | 5 | 4 | 2 | 2 | 27001 on Lead, companyId |
| **Total** | **42** | **40** | **17** | **15** | |

---

## Core: Member Entity

### Member (auto-created per workspace — not a module)
| Field | Type | Nullable | Notes |
|-------|------|----------|-------|
| name | TEXT | yes | Display name (synced from workspace_member) |
| email | EMAIL | yes | |
| avatarUrl | LINK | yes | |
| role | TEXT | yes | e.g. "Admin", "Editor", "Viewer" |
| status | SELECT | yes | ACTIVE, INACTIVE |

No relations, no triggers, no actions. Created during workspace initialization.

---

## HRM Module

### Employee
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| nameFirstName | TEXT | yes | | |
| nameLastName | TEXT | yes | | |
| emailsPrimaryEmail | EMAIL | yes | | |
| phonePrimaryPhoneNumber | PHONE | yes | | |
| position | TEXT | yes | | Job title |
| departmentId | RELATION | yes | | → Department |
| hireDate | DATE_TIME | yes | | |
| salary | CURRENCY | yes | | |
| status | SELECT | yes | | ACTIVE, ON_LEAVE, TERMINATED |
| avatarUrl | LINK | yes | | |
| companyId | RELATION | yes | | → CRM Company (customer-centric) |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Department (reference entity — no audit/classification)
| Field | Type | Nullable | Notes |
|-------|------|----------|-------|
| name | TEXT | yes | |
| description | TEXT | yes | |
| headId | RELATION | yes | → Employee |
| parentDepartmentId | UUID | yes | Self-reference |

### LeaveRequest
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| employeeId | RELATION | yes | | → Employee |
| leaveType | SELECT | yes | | ANNUAL, SICK, PERSONAL, UNPAID |
| startDate | DATE_TIME | yes | | |
| endDate | DATE_TIME | yes | | |
| status | SELECT | yes | | PENDING, APPROVED, REJECTED, CANCELLED |
| reason | TEXT | yes | | |
| approverId | RELATION | yes | | → Member |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Attendance
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| employeeId | RELATION | yes | | → Employee |
| date | DATE_TIME | yes | | |
| checkIn | DATE_TIME | yes | | |
| checkOut | DATE_TIME | yes | | |
| hoursWorked | NUMBER | yes | | |
| status | SELECT | yes | | PRESENT, ABSENT, LATE, HALF_DAY |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Payroll
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| employeeId | RELATION | yes | | → Employee |
| period | TEXT | yes | | e.g. "2026-03" |
| baseSalary | CURRENCY | yes | | |
| deductions | CURRENCY | yes | | |
| bonuses | CURRENCY | yes | | |
| netPay | CURRENCY | yes | | |
| status | SELECT | yes | | DRAFT, PROCESSED, PAID |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### HRM Relations
- Employee.departmentId → Department
- Department.headId → Employee
- LeaveRequest.employeeId → Employee
- LeaveRequest.approverId → Member (cross-module core)
- Attendance.employeeId → Employee
- Payroll.employeeId → Employee
- Employee.companyId → CRM Company (cross-module)

### HRM Workflow Nodes
- **Trigger** `hrm.leaveRequested`: Fires when LeaveRequest created with PENDING status
- **Trigger** `hrm.employeeStatusChanged`: Fires when Employee status changes
- **Action** `hrm.approveLeave`: Updates LeaveRequest status to APPROVED
- **Action** `hrm.createAttendanceRecord`: Creates Attendance record

---

## Project Module (PMBOK 8)

### Project
| Field | Type | Nullable | ISO/PMBOK | Notes |
|-------|------|----------|-----------|-------|
| name | TEXT | yes | | |
| description | TEXT | yes | | |
| status | SELECT | yes | PMBOK | INITIATING, PLANNING, EXECUTING, MONITORING_CONTROLLING, CLOSING, COMPLETED, CANCELLED |
| startDate | DATE_TIME | yes | | |
| endDate | DATE_TIME | yes | | |
| ownerId | RELATION | yes | | → Member |
| priority | SELECT | yes | | LOW, MEDIUM, HIGH, CRITICAL |
| companyId | RELATION | yes | | → CRM Company (customer-centric) |
| plannedValue | CURRENCY | yes | EVM | PV — budgeted cost of work scheduled |
| earnedValue | CURRENCY | yes | EVM | EV — budgeted cost of work performed |
| actualCost | CURRENCY | yes | EVM | AC — actual cost of work performed |
| scheduleVariance | CURRENCY | yes | EVM | SV = EV - PV |
| costVariance | CURRENCY | yes | EVM | CV = EV - AC |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Phase (formerly Sprint)
| Field | Type | Nullable | PMBOK | Notes |
|-------|------|----------|-------|-------|
| name | TEXT | yes | | |
| projectId | RELATION | yes | | → Project |
| startDate | DATE_TIME | yes | | |
| endDate | DATE_TIME | yes | | |
| goal | TEXT | yes | | Phase objective |
| status | SELECT | yes | Process Group | INITIATION, PLANNING, EXECUTION, MONITORING, CLOSING |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Milestone
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| name | TEXT | yes | | |
| projectId | RELATION | yes | | → Project |
| dueDate | DATE_TIME | yes | | |
| status | SELECT | yes | | PENDING, COMPLETED |
| description | TEXT | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### WorkPackage (formerly Issue)
| Field | Type | Nullable | PMBOK | Notes |
|-------|------|----------|-------|-------|
| title | TEXT | yes | | |
| description | TEXT | yes | | |
| projectId | RELATION | yes | | → Project |
| assigneeId | RELATION | yes | | → Member |
| priority | SELECT | yes | | LOW, MEDIUM, HIGH, CRITICAL |
| status | SELECT | yes | | OPEN, IN_PROGRESS, RESOLVED, CLOSED |
| workPackageType | SELECT | yes | WBS | DELIVERABLE, ACTIVITY, TASK, MILESTONE_TASK |
| phaseId | RELATION | yes | | → Phase |
| parentWorkPackageId | UUID | yes | WBS | Self-reference for hierarchy |
| dependsOnId | RELATION | yes | Schedule | → WorkPackage (Finish-to-Start) |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### TimeEntry
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| projectId | RELATION | yes | | → Project |
| workPackageId | RELATION | yes | | → WorkPackage |
| hours | NUMBER | yes | | |
| date | DATE_TIME | yes | | |
| description | TEXT | yes | | |
| memberId | RELATION | yes | | → Member |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Risk (PMBOK 8 Uncertainty Domain)
| Field | Type | Nullable | PMBOK | Notes |
|-------|------|----------|-------|-------|
| title | TEXT | yes | | |
| description | TEXT | yes | | |
| projectId | RELATION | yes | | → Project |
| probability | SELECT | yes | Risk | LOW, MEDIUM, HIGH, VERY_HIGH |
| impact | SELECT | yes | Risk | LOW, MEDIUM, HIGH, VERY_HIGH |
| riskResponse | SELECT | yes | Risk | AVOID, MITIGATE, TRANSFER, ACCEPT |
| status | SELECT | yes | | IDENTIFIED, ANALYZING, RESPONDING, MONITORING, CLOSED |
| ownerId | RELATION | yes | | → Member |
| category | TEXT | yes | | e.g. Technical, External, Organizational |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Stakeholder (PMBOK 8 Stakeholder Domain)
| Field | Type | Nullable | PMBOK | Notes |
|-------|------|----------|-------|-------|
| name | TEXT | yes | | |
| projectId | RELATION | yes | | → Project |
| role | TEXT | yes | | e.g. Sponsor, Customer, Team Lead |
| influence | SELECT | yes | Stakeholder | LOW, MEDIUM, HIGH |
| engagement | SELECT | yes | Stakeholder | UNAWARE, RESISTANT, NEUTRAL, SUPPORTIVE, LEADING |
| contactPersonId | RELATION | yes | | → CRM Person (cross-module) |
| notes | TEXT | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### ChangeRequest (PMBOK 8 Integration Domain)
| Field | Type | Nullable | PMBOK | Notes |
|-------|------|----------|-------|-------|
| title | TEXT | yes | | |
| description | TEXT | yes | | |
| projectId | RELATION | yes | | → Project |
| requestedById | RELATION | yes | | → Member |
| priority | SELECT | yes | | LOW, MEDIUM, HIGH, CRITICAL |
| status | SELECT | yes | Change Ctrl | DRAFT, SUBMITTED, UNDER_REVIEW, APPROVED, REJECTED, IMPLEMENTED |
| impact | SELECT | yes | | LOW, MEDIUM, HIGH |
| category | SELECT | yes | | SCOPE, SCHEDULE, COST, QUALITY, RESOURCE |
| approvedById | RELATION | yes | | → Member |
| approvalDate | DATE_TIME | yes | | |
| implementationDate | DATE_TIME | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### ResourceAllocation (PMBOK 8 Team Domain)
| Field | Type | Nullable | PMBOK | Notes |
|-------|------|----------|-------|-------|
| projectId | RELATION | yes | | → Project |
| memberId | RELATION | yes | | → Member |
| phaseId | RELATION | yes | | → Phase (optional) |
| role | TEXT | yes | | e.g. "Project Manager", "Developer" |
| allocationPercent | PERCENT | yes | Team | 0-100% |
| startDate | DATE_TIME | yes | | |
| endDate | DATE_TIME | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Project Relations
- Phase.projectId → Project
- Milestone.projectId → Project
- WorkPackage.projectId → Project
- WorkPackage.phaseId → Phase
- WorkPackage.assigneeId → Member (cross-module core)
- WorkPackage.dependsOnId → WorkPackage (self-reference)
- TimeEntry.projectId → Project
- TimeEntry.workPackageId → WorkPackage
- TimeEntry.memberId → Member (cross-module core)
- Risk.projectId → Project
- Risk.ownerId → Member (cross-module core)
- Stakeholder.projectId → Project
- Stakeholder.contactPersonId → CRM Person (cross-module)
- ChangeRequest.projectId → Project
- ChangeRequest.requestedById → Member (cross-module core)
- ChangeRequest.approvedById → Member (cross-module core)
- ResourceAllocation.projectId → Project
- ResourceAllocation.memberId → Member (cross-module core)
- ResourceAllocation.phaseId → Phase
- Project.ownerId → Member (cross-module core)
- Project.companyId → CRM Company (cross-module)

### Project Workflow Nodes
- **Trigger** `project.workPackageCreated`: Fires when new WorkPackage created
- **Trigger** `project.milestoneReached`: Fires when Milestone → COMPLETED
- **Trigger** `project.riskIdentified`: Fires when Risk created with IDENTIFIED status
- **Trigger** `project.changeRequestSubmitted`: Fires when ChangeRequest → SUBMITTED
- **Action** `project.assignWorkPackage`: Assigns work package to member
- **Action** `project.moveWorkPackageTo`: Changes work package status
- **Action** `project.approveChangeRequest`: Approves change request

---

## Finance Module

### Invoice
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| invoiceNumber | TEXT | yes | | |
| companyId | RELATION | yes | | → CRM Company (cross-module + customer-centric) |
| amount | CURRENCY | yes | | Subtotal |
| tax | CURRENCY | yes | | |
| total | CURRENCY | yes | | |
| status | SELECT | yes | | DRAFT, SENT, PARTIALLY_PAID, PAID, OVERDUE, CANCELLED |
| dueDate | DATE_TIME | yes | | |
| issuedDate | DATE_TIME | yes | | |
| description | TEXT | yes | | |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Payment
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| invoiceId | RELATION | yes | | → Invoice |
| amount | CURRENCY | yes | | |
| date | DATE_TIME | yes | | |
| method | SELECT | yes | | BANK_TRANSFER, CREDIT_CARD, CASH, CHECK |
| referenceNumber | TEXT | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Expense
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| title | TEXT | yes | | |
| amount | CURRENCY | yes | | |
| category | SELECT | yes | | TRAVEL, OFFICE, SOFTWARE, EQUIPMENT, MARKETING, OTHER |
| date | DATE_TIME | yes | | |
| status | SELECT | yes | | PENDING, APPROVED, REJECTED, REIMBURSED |
| description | TEXT | yes | | |
| receipt | LINK | yes | | URL to receipt |
| projectId | RELATION | yes | | → Project (cross-module, Project 360°) |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Account
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| name | TEXT | yes | | |
| accountType | SELECT | yes | | ASSET, LIABILITY, EQUITY, REVENUE, EXPENSE |
| balance | CURRENCY | yes | | |
| currency | TEXT | yes | | e.g. "USD" |
| status | SELECT | yes | | ACTIVE, INACTIVE |
| description | TEXT | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Budget
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| name | TEXT | yes | | |
| departmentId | UUID | yes | | Optional link to HRM Department |
| fiscalYear | TEXT | yes | | e.g. "2026" |
| totalAmount | CURRENCY | yes | | |
| spentAmount | CURRENCY | yes | | |
| remainingAmount | CURRENCY | yes | | |
| status | SELECT | yes | | DRAFT, ACTIVE, CLOSED |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Finance Relations
- Invoice.companyId → CRM Company (cross-module)
- Payment.invoiceId → Invoice
- Expense.projectId → Project (cross-module, Project 360°)

### Finance Workflow Nodes
- **Trigger** `finance.invoiceOverdue`: Fires when Invoice dueDate passes with status != PAID
- **Trigger** `finance.paymentReceived`: Fires when Payment created
- **Action** `finance.updateInvoiceStatus`: Changes invoice status
- **Action** `finance.createExpense`: Creates expense record

---

## Inventory Module

### Product
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| name | TEXT | yes | | |
| sku | TEXT | yes | | Stock keeping unit |
| description | TEXT | yes | | |
| category | TEXT | yes | | |
| unitPrice | CURRENCY | yes | | |
| unitOfMeasure | TEXT | yes | | e.g. "pcs", "kg" |
| status | SELECT | yes | | ACTIVE, DISCONTINUED |
| currentStock | INTEGER | yes | | |
| companyId | RELATION | yes | | → CRM Company (customer-centric) |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Warehouse (reference entity — no audit/classification)
| Field | Type | Nullable | Notes |
|-------|------|----------|-------|
| name | TEXT | yes | |
| address | TEXT | yes | |
| capacity | INTEGER | yes | |
| managerId | RELATION | yes | → Member |
| status | SELECT | yes | ACTIVE, INACTIVE |

### StockMovement
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| productId | RELATION | yes | | → Product |
| warehouseId | RELATION | yes | | → Warehouse |
| movementType | SELECT | yes | | IN, OUT, TRANSFER, ADJUSTMENT |
| quantity | INTEGER | yes | | |
| date | DATE_TIME | yes | | |
| reference | TEXT | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### PurchaseOrder
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| supplierId | RELATION | yes | | → Supplier |
| orderNumber | TEXT | yes | | |
| status | SELECT | yes | | DRAFT, SUBMITTED, CONFIRMED, RECEIVED, CANCELLED |
| total | CURRENCY | yes | | |
| orderDate | DATE_TIME | yes | | |
| expectedDate | DATE_TIME | yes | | |
| description | TEXT | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Supplier
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| name | TEXT | yes | | |
| contactEmail | EMAIL | yes | | |
| contactPhone | PHONE | yes | | |
| address | TEXT | yes | | |
| paymentTerms | TEXT | yes | | |
| status | SELECT | yes | | ACTIVE, INACTIVE |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Inventory Relations
- StockMovement.productId → Product
- StockMovement.warehouseId → Warehouse
- PurchaseOrder.supplierId → Supplier
- Product.companyId → CRM Company (cross-module)

### Inventory Workflow Nodes
- **Trigger** `inventory.lowStock`: Fires when Product currentStock drops below threshold
- **Trigger** `inventory.orderReceived`: Fires when PurchaseOrder → RECEIVED
- **Action** `inventory.createStockMovement`: Creates stock movement
- **Action** `inventory.updateProductStock`: Updates currentStock

---

## Document Module

### Document
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| title | TEXT | yes | | |
| folderId | RELATION | yes | | → Folder |
| version | INTEGER | yes | | |
| status | SELECT | yes | | DRAFT, PUBLISHED, ARCHIVED |
| authorId | RELATION | yes | | → Member |
| fileType | TEXT | yes | | e.g. "pdf", "docx" |
| fileUrl | LINK | yes | | |
| description | TEXT | yes | | |
| documentNumber | TEXT | yes | 9001 | Controlled document number |
| revisionNumber | INTEGER | yes | 9001 | Revision tracking |
| companyId | RELATION | yes | | → CRM Company (customer-centric) |
| projectId | RELATION | yes | | → Project (cross-module, Project 360°) |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Folder (reference entity — no audit/classification)
| Field | Type | Nullable | Notes |
|-------|------|----------|-------|
| name | TEXT | yes | |
| parentFolderId | UUID | yes | Self-reference |
| description | TEXT | yes | |

### DocumentApproval
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| documentId | RELATION | yes | | → Document |
| approverId | RELATION | yes | | → Member |
| status | SELECT | yes | | PENDING, APPROVED, REJECTED |
| comments | TEXT | yes | | |
| date | DATE_TIME | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### DocumentTemplate (reference entity — no audit/classification)
| Field | Type | Nullable | Notes |
|-------|------|----------|-------|
| name | TEXT | yes | |
| description | TEXT | yes | |
| content | TEXT | yes | |
| category | TEXT | yes | |

### Document Relations
- Document.folderId → Folder
- Document.companyId → CRM Company (cross-module)
- Document.projectId → Project (cross-module, Project 360°)
- Document.authorId → Member (cross-module core)
- DocumentApproval.documentId → Document
- DocumentApproval.approverId → Member (cross-module core)

### Document Workflow Nodes
- **Trigger** `document.approvalRequested`: Fires when DocumentApproval created with PENDING
- **Trigger** `document.published`: Fires when Document → PUBLISHED
- **Action** `document.createApproval`: Creates approval request

---

## Helpdesk Module

### Ticket
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| title | TEXT | yes | | |
| description | TEXT | yes | | |
| reporterId | RELATION | yes | | → CRM Person (cross-module) |
| assigneeId | RELATION | yes | | → Member |
| priority | SELECT | yes | | LOW, MEDIUM, HIGH, URGENT |
| status | SELECT | yes | | NEW, OPEN, IN_PROGRESS, WAITING, RESOLVED, CLOSED |
| slaId | RELATION | yes | | → SLA |
| category | TEXT | yes | | |
| companyId | RELATION | yes | | → CRM Company (customer-centric) |
| firstResponseTime | DATE_TIME | yes | 20000 | ISO 20000: when first response sent |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### SLA (reference entity — no audit/classification)
| Field | Type | Nullable | Notes |
|-------|------|----------|-------|
| name | TEXT | yes | |
| responseTime | INTEGER | yes | Hours |
| resolutionTime | INTEGER | yes | Hours |
| priorityLevel | SELECT | yes | LOW, MEDIUM, HIGH, URGENT |
| description | TEXT | yes | |

### KnowledgeBase
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| title | TEXT | yes | | |
| content | TEXT | yes | | |
| category | TEXT | yes | | |
| tags | TEXT | yes | | Comma-separated |
| status | SELECT | yes | | DRAFT, PUBLISHED, ARCHIVED |
| viewCount | INTEGER | yes | | |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### CustomerFeedback
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| ticketId | RELATION | yes | | → Ticket |
| rating | RATING | yes | | 1-5 |
| comment | TEXT | yes | | |
| date | DATE_TIME | yes | | |
| customerId | RELATION | yes | | → CRM Person |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Helpdesk Relations
- Ticket.reporterId → CRM Person (cross-module)
- Ticket.assigneeId → Member (cross-module core)
- Ticket.companyId → CRM Company (cross-module)
- Ticket.slaId → SLA
- CustomerFeedback.ticketId → Ticket
- CustomerFeedback.customerId → CRM Person (cross-module)

### Helpdesk Workflow Nodes
- **Trigger** `helpdesk.ticketCreated`: Fires when new Ticket created
- **Trigger** `helpdesk.slaBreach`: Fires when SLA deadline breached
- **Action** `helpdesk.assignTicket`: Assigns ticket to member
- **Action** `helpdesk.escalateTicket`: Changes priority to URGENT

---

## Procurement Module

### PurchaseRequest
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| title | TEXT | yes | | |
| requesterId | RELATION | yes | | → Member |
| departmentId | UUID | yes | | Optional link to HRM Department |
| total | CURRENCY | yes | | |
| status | SELECT | yes | | DRAFT, SUBMITTED, APPROVED, ORDERED, RECEIVED, CANCELLED |
| description | TEXT | yes | | |
| requestDate | DATE_TIME | yes | | |
| companyId | RELATION | yes | | → CRM Company (customer-centric) |
| projectId | RELATION | yes | | → Project (cross-module, Project 360°) |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Vendor
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| name | TEXT | yes | | |
| contactName | TEXT | yes | | |
| contactEmail | EMAIL | yes | | |
| contactPhone | PHONE | yes | | |
| category | TEXT | yes | | |
| rating | RATING | yes | | |
| status | SELECT | yes | | ACTIVE, INACTIVE, BLACKLISTED |
| address | TEXT | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Contract
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| vendorId | RELATION | yes | | → Vendor |
| title | TEXT | yes | | |
| startDate | DATE_TIME | yes | | |
| endDate | DATE_TIME | yes | | |
| value | CURRENCY | yes | | |
| status | SELECT | yes | | DRAFT, ACTIVE, EXPIRED, TERMINATED |
| autoRenew | BOOLEAN | yes | | |
| description | TEXT | yes | | |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### RFQ
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| title | TEXT | yes | | |
| description | TEXT | yes | | |
| deadline | DATE_TIME | yes | | |
| status | SELECT | yes | | DRAFT, SENT, CLOSED |
| itemsRequested | TEXT | yes | | |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Procurement Relations
- Contract.vendorId → Vendor
- PurchaseRequest.companyId → CRM Company (cross-module)
- PurchaseRequest.projectId → Project (cross-module, Project 360°)
- PurchaseRequest.requesterId → Member (cross-module core)

### Procurement Workflow Nodes
- **Trigger** `procurement.contractExpiring`: Fires when Contract endDate approaching
- **Action** `procurement.approvePurchaseRequest`: Changes PurchaseRequest → APPROVED
- **Action** `procurement.createContract`: Creates contract

---

## Marketing Module

### Campaign
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| name | TEXT | yes | | |
| campaignType | SELECT | yes | | EMAIL, SOCIAL, ADS, EVENT |
| status | SELECT | yes | | DRAFT, ACTIVE, PAUSED, COMPLETED |
| startDate | DATE_TIME | yes | | |
| endDate | DATE_TIME | yes | | |
| budget | CURRENCY | yes | | |
| description | TEXT | yes | | |
| companyId | RELATION | yes | | → CRM Company (customer-centric) |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Lead
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| nameFirstName | TEXT | yes | | |
| nameLastName | TEXT | yes | | |
| email | EMAIL | yes | | |
| source | TEXT | yes | | Campaign name or channel |
| campaignId | RELATION | yes | | → Campaign |
| status | SELECT | yes | | NEW, CONTACTED, QUALIFIED, CONVERTED, LOST |
| score | INTEGER | yes | | |
| assignedTo | RELATION | yes | | → Member |
| classification | SELECT | yes | 27001 | PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### EmailTemplate (reference entity — no audit/classification)
| Field | Type | Nullable | Notes |
|-------|------|----------|-------|
| name | TEXT | yes | |
| subject | TEXT | yes | |
| body | TEXT | yes | |
| category | TEXT | yes | |
| status | SELECT | yes | DRAFT, ACTIVE |

### Audience (reference entity — no audit/classification)
| Field | Type | Nullable | Notes |
|-------|------|----------|-------|
| name | TEXT | yes | |
| description | TEXT | yes | |
| criteria | TEXT | yes | |
| size | INTEGER | yes | |
| status | SELECT | yes | ACTIVE, ARCHIVED |

### Conversion
| Field | Type | Nullable | ISO | Notes |
|-------|------|----------|-----|-------|
| leadId | RELATION | yes | | → Lead |
| campaignId | RELATION | yes | | → Campaign |
| conversionType | SELECT | yes | | SIGNUP, PURCHASE, SUBSCRIPTION |
| date | DATE_TIME | yes | | |
| value | CURRENCY | yes | | |
| createdBy | RELATION | yes | 9001 | → Member |
| modifiedBy | RELATION | yes | 9001 | → Member |

### Marketing Relations
- Lead.campaignId → Campaign
- Lead.assignedTo → Member (cross-module core)
- Conversion.leadId → Lead
- Conversion.campaignId → Campaign
- Campaign.companyId → CRM Company (cross-module)

### Marketing Workflow Nodes
- **Trigger** `marketing.leadCaptured`: Fires when new Lead created
- **Trigger** `marketing.campaignCompleted`: Fires when Campaign → COMPLETED
- **Action** `marketing.sendCampaignEmail`: Sends email using template
- **Action** `marketing.updateLeadScore`: Updates lead score
