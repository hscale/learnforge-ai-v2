# Tasks: Real Business Data Models

## Phase 1: Enrich All 9 Module Manifests

- [x] T001 [P] Enrich CRM manifest — add Quote object, add fields to Person/Company/Opportunity, add cross-module relations
- [x] T002 [P] Enrich HRM manifest — add managerId to Employee, add PerformanceReview object, add fields
- [x] T003 [P] Enrich Project manifest — add Issue object, add fields to WorkPackage/Risk
- [x] T004 [P] Enrich Finance manifest — add JournalEntry object, add lineItemsJson/balanceDue to Invoice, add fields
- [x] T005 [P] Enrich Inventory manifest — unify Supplier→Vendor reference, add reorderPoint/costPrice to Product, add fields
- [x] T006 [P] Enrich Document manifest — add retention fields, add fields to DocumentApproval
- [x] T007 [P] Enrich Helpdesk manifest — add TicketComment object, add fields to Ticket
- [x] T008 [P] Enrich Procurement manifest — add fields to Vendor (shared), add fields to PurchaseRequest/Contract
- [x] T009 [P] Enrich Marketing manifest — add fields to Campaign/Lead, add LeadActivity object

## Phase 2: Cross-Module Workflow Templates

- [x] T010 Update seed_data.py — add Quote records linked to Opportunities, Invoices linked to Quotes, POs linked to PRs
- [x] T011 Update workflow seeds — add cross-module workflows: Quote→Invoice, PR→PO, Lead→Opportunity

## Phase 3: Verify

- [x] T012 Backend build gate: `go build ./...`
- [x] T013 Deploy and verify modules install correctly
