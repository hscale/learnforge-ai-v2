# Feature Specification: Real Business Data Models

**Feature Branch**: `008-real-business-models`
**Created**: 2026-04-04
**Status**: Draft
**Input**: Enrich data models with cross-module relations, missing core objects, and realistic fields

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Cross-Module Relations & Missing Objects (Priority: P1)

A business user creates a won Opportunity in CRM. They click "Create Quote" which generates a Quote record linked to the Opportunity with line items (products, quantities, prices). After the quote is approved, they click "Create Invoice" which generates a Finance Invoice from the Quote data. The entire CRM → Quote → Invoice chain works without re-entering data.

**Why this priority**: Without cross-module flow, modules are disconnected silos. This is the #1 complaint — data doesn't flow between modules.

**Independent Test**: Create Opportunity → Create Quote with 3 line items → Approve → Generate Invoice → Verify Invoice has same line items and total.

**Acceptance Scenarios**:

1. **Given** a won Opportunity, **When** user creates a Quote, **Then** a Quote record is created linked to the Opportunity with company and contact pre-filled
2. **Given** a Quote with line items, **When** the Quote total is calculated, **Then** it equals the sum of (qty × price) for all line items
3. **Given** an approved Quote, **When** a workflow creates an Invoice, **Then** the Invoice line items match the Quote and the total is correct
4. **Given** a Purchase Request, **When** it's approved, **Then** a Purchase Order is auto-created linked to the PR with the same line items and vendor

---

### User Story 2 — Enriched Module Fields (Priority: P2)

Each module has realistic field counts matching real business needs. CRM Person has source, multiple phones, job title. HRM Employee has managerId for org chart. Finance Invoice has payment terms, due date calculation, aging status. Inventory Product has reorder point, safety stock, cost price.

**Why this priority**: Current objects have 5-10 fields each. Real business objects need 15-30 fields to be usable without custom field creation.

**Independent Test**: View any object's field list in Settings > Data Model. Verify it has at least 15 meaningful fields that match industry standards.

**Acceptance Scenarios**:

1. **Given** a CRM Person record, **When** viewing its fields, **Then** it includes: source, jobTitle, phone, linkedIn, lastContactedAt, leadScore, in addition to existing fields
2. **Given** an HRM Employee record, **When** viewing fields, **Then** it includes: managerId, emergencyContact, startDate, probationEndDate, employmentType
3. **Given** a Finance Invoice, **When** viewing fields, **Then** it includes: paymentTerms, lineItemsJson, subtotal, taxAmount, totalAmount, paidAmount, balanceDue

---

### User Story 3 — Unified Vendor/Supplier & Manager Hierarchy (Priority: P3)

Procurement Vendor and Inventory Supplier are unified into a single Vendor object shared across modules. HRM Employee has a managerId field enabling org chart traversal and approval chain routing.

**Why this priority**: Duplicate vendor tables cause data sync issues. Missing manager hierarchy breaks org-based approval workflows.

**Independent Test**: Create a Vendor once, reference it from both PO and Contract. View Employee org chart by following managerId chain.

**Acceptance Scenarios**:

1. **Given** a Vendor record, **When** creating a Purchase Order, **Then** the PO vendor dropdown shows the same Vendor list as Contract vendor
2. **Given** an Employee with managerId set, **When** a workflow needs "manager approval", **Then** it resolves the correct manager from the Employee record

---

### Edge Cases

- What happens when a Quote has zero line items? System shows warning, allows save but blocks invoice generation.
- What happens when an Employee's manager is deleted? ManagerId becomes null, approval workflows fall back to workspace admin.
- What happens when a Vendor is deactivated? Existing POs/Contracts remain linked, new POs can't select the vendor.

## Requirements *(mandatory)*

### Functional Requirements

**Cross-Module Objects & Relations**
- **FR-001**: System MUST provide a Quote object in CRM linked to Opportunity, with line items support
- **FR-002**: System MUST provide cross-module relations: Opportunity → Quote → Invoice, PurchaseRequest → PurchaseOrder
- **FR-003**: System MUST unify Vendor/Supplier into a single shared object referenced by Inventory and Procurement

**Enriched Fields**
- **FR-004**: CRM Person MUST have at minimum 15 fields including source, jobTitle, phone, linkedIn, leadScore
- **FR-005**: HRM Employee MUST have managerId field for org hierarchy
- **FR-006**: Finance Invoice MUST have lineItemsJson, subtotal, taxAmount, balanceDue fields
- **FR-007**: Inventory Product MUST have reorderPoint, safetyStock, costPrice fields
- **FR-008**: Helpdesk Ticket MUST have a comments/notes threading capability

**Process Completeness**
- **FR-009**: Each module MUST have at least 2 workflow templates that demonstrate realistic multi-step business processes
- **FR-010**: Workflows MUST use cross-module actions (e.g., approved PR creates PO in Inventory module)

### Key Entities (New/Modified)

- **Quote** (CRM): Links Opportunity → line items → Invoice generation. Fields: quoteNumber, opportunityId, companyId, contactId, lineItemsJson, subtotal, tax, total, status, validUntil, terms
- **Vendor** (Shared): Unified vendor/supplier. Fields: name, contactName, email, phone, address, category, rating, status, paymentTerms, taxId

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Each module has at least 12 fields per primary object (currently 5-10)
- **SC-002**: At least 5 cross-module relations exist (Opportunity→Quote, Quote→Invoice, PR→PO, Employee→Manager, Vendor shared)
- **SC-003**: Seed data includes realistic linked records (Quotes with line items, Invoices from Quotes, POs from PRs)

## Assumptions

- Line items stored as JSONB field (lineItemsJson) rather than a separate LineItem table — simpler for metadata-driven system
- Vendor unification done by adding fields to Procurement Vendor and deprecating Inventory Supplier
- Calculated fields (subtotal, balanceDue) stored as regular fields updated by workflow actions, not computed at query time
- Existing seed data will be extended, not replaced
