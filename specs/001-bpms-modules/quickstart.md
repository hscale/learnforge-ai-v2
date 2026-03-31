# Quickstart: BPMS Modules (ISO + PMBOK 8 + Customer-Centric)

**Date**: 2026-03-31
**Branch**: `001-bpms-modules`

## Prerequisites

- Backend running on port 9090 (`cd backend && go run ./cmd/api`)
- Frontend running on port 3001 (`cd app && VITE_API_URL=http://localhost:9090 npx vite --port 3001`)
- CRM module installed (default on first workspace)
- Member entity auto-created (happens on workspace init)

## Install All Modules

```bash
# Login + get access token
TOKEN=$(curl -s http://localhost:9090/graphql \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation{getLoginTokenFromCredentials(email:\"demo@bpms.dev\",password:\"Demo1234!\"){loginToken{token}}}"}' \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['getLoginTokenFromCredentials']['loginToken']['token'])")

ACCESS=$(curl -s http://localhost:9090/graphql \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"mutation{getAccessTokensFromLoginToken(loginToken:\\\"$TOKEN\\\"){tokens{accessToken{token}}}}\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['getAccessTokensFromLoginToken']['tokens']['accessToken']['token'])")

# Install all 8 modules
for mod in hrm project finance inventory document helpdesk procurement marketing; do
  curl -s -X POST http://localhost:9090/metadata \
    -H "Authorization: Bearer $ACCESS" \
    -H "Content-Type: application/json" \
    -d "{\"query\":\"mutation(\$m:String!){installModule(module:\$m){success}}\",\"variables\":{\"module\":\"$mod\"}}"
  echo " → $mod installed"
done
```

## Seed Data

```bash
python3 backend/seed_data.py
```

Seeds ~250+ records across all modules with:
- Member references (createdBy, modifiedBy, assigneeId — names displayed in UI)
- ISO 27001 classification values on sensitive entities
- Customer links (companyId) to CRM companies
- PMBOK project structure (phases, work packages, risks, stakeholders)
- EVM values on projects (PV, EV, AC, SV, CV)

## Verification Checklist

### Core Member
- [ ] Member records visible in the system (synced from workspace_member)
- [ ] Assignee dropdowns show member names (not UUIDs) on WorkPackage, Ticket, Lead
- [ ] Created By / Modified By fields display member names on record detail pages

### PMBOK 8 Project Module (9 entities)
- [ ] Create a Project with EVM fields (plannedValue, earnedValue, actualCost)
- [ ] Create Phases: INITIATION → PLANNING → EXECUTION
- [ ] Create WorkPackages with WBS hierarchy (parent → child)
- [ ] Set dependsOnId between work packages (Finish-to-Start)
- [ ] View WorkPackages in kanban (OPEN/IN_PROGRESS/RESOLVED/CLOSED)
- [ ] Create Risk with probability=HIGH, impact=HIGH → verify `project.riskIdentified` trigger
- [ ] Add Stakeholder linked to CRM Person → verify engagement level
- [ ] Submit ChangeRequest → verify approval pipeline in kanban
- [ ] Create ResourceAllocation → verify team roster on project detail

### ISO Compliance
- [ ] **9001 Audit**: createdBy/modifiedBy show member names on Employee, Invoice, Ticket
- [ ] **27001 Classification**: dropdown shows PUBLIC/INTERNAL/CONFIDENTIAL/RESTRICTED on Document, Invoice, Ticket
- [ ] **9001 Doc Control**: Document has documentNumber + revisionNumber fields
- [ ] **20000 SLA**: Ticket has firstResponseTime field; SLA defines response/resolution targets

### Customer 360°
- [ ] Open CRM Company detail → see linked Employees, Projects, Invoices, Documents, Tickets, PurchaseRequests, Campaigns

### Project 360°
- [ ] Open Project detail → see linked Expenses (Finance), Documents (Document), PurchaseRequests (Procurement)

### Cross-Module Graceful Degradation
- [ ] Install Finance without Project → projectId field silently skipped
- [ ] Install Helpdesk without CRM → reporterId field silently skipped

## Module Summary

| Module | Objects | PMBOK/ISO Features | Customer Link | Project Link |
|--------|---------|-------------------|---------------|-------------|
| **Core** | Member (1) | All audit/assignee targets | — | — |
| **HRM** | Employee, Department, LeaveRequest, Attendance, Payroll (5) | 9001 audit, 27001 | Employee | — |
| **Project** | Project, Phase, Milestone, WorkPackage, TimeEntry, Risk, Stakeholder, ChangeRequest, ResourceAllocation (9) | PMBOK 8 (EVM, WBS, Risk, Team, Change Ctrl) | Project | — |
| **Finance** | Invoice, Payment, Expense, Account, Budget (5) | 9001 audit, 27001 | Invoice | Expense |
| **Inventory** | Product, Warehouse, StockMovement, PurchaseOrder, Supplier (5) | 9001 audit | Product | — |
| **Document** | Document, Folder, DocumentApproval, DocumentTemplate (4) | 9001 doc control + audit, 27001 | Document | Document |
| **Helpdesk** | Ticket, SLA, KnowledgeBase, CustomerFeedback (4) | 20000 SLA, 9001, 27001 | Ticket | — |
| **Procurement** | PurchaseRequest, Vendor, Contract, RFQ (4) | 9001, 27001 | PurchaseRequest | PurchaseRequest |
| **Marketing** | Campaign, Lead, EmailTemplate, Audience, Conversion (5) | 9001, 27001 on Lead | Campaign | — |
| **Total** | **42 entities** | | | |

## Troubleshooting

| Issue | Fix |
|-------|-----|
| Member names show as UUIDs | Member metadata not created — check workspace init |
| Assignee dropdown empty | No Member records — ensure workspace_member sync ran |
| projectId field missing | Project module not installed — install it first |
| Classification not showing | Entity not in the ISO 27001 list (reference entities exempt) |
| EVM fields show $0.00 | Values are manually entered — update Project record |
| WBS hierarchy not visible | Check parentWorkPackageId is set on child work packages |
