# Quickstart: BPM Execution Gap

## Dev Environment

```bash
# Backend
cd backend
export DATABASE_URL="postgres://$(whoami)@localhost:5432/bpms?sslmode=disable"
export JWT_SECRET="bpms-dev-secret-key"
export PORT=9090
go run ./cmd/api
# Migration 007 runs automatically on startup

# Frontend
cd app
npm install @dnd-kit/core @dnd-kit/sortable @dnd-kit/utilities
VITE_API_URL=http://localhost:9090 npx vite --port 3001

# Seed data + test workflows
python3 backend/seed_data.py
```

## Verify Workflow Execution

1. Login as `demo@bpms.dev` / `Demo1234!`
2. Go to Workflows → Create new workflow:
   - Trigger: "Record Created" on "opportunity"
   - Action: "Create Task" with title "Follow up on {{record.name}}"
   - Save and Activate
3. Go to CRM → Opportunities → Add new opportunity
4. Check `/inbox` — should see the auto-created task

## Verify Approval Flow

1. Create workflow with approval node:
   - Trigger: "Record Created" on "purchase_request"  
   - Action: "Approval" assigned to current user
   - Action: "Update Record" → status = "approved" (after approval)
2. Create a purchase request
3. Check `/inbox` — should see approval task
4. Open the purchase request — should see approval banner
5. Click "Approve" — workflow resumes, status updates

## Verify Kanban Drag-Drop

1. Go to CRM → Opportunities (kanban view)
2. Drag a deal card from one stage column to another
3. Verify the stage field updates
4. Check toast notification with undo option

## Key Files

### Backend (new)
- `backend/internal/engine/workflow/executor.go` — DAG executor
- `backend/internal/engine/workflow/actions.go` — Action registry
- `backend/internal/engine/workflow/sla_monitor.go` — Timeout checker
- `backend/internal/graphql/execution_resolver.go` — GraphQL API
- `backend/internal/migration/migrations/007_workflow_execution.sql` — Schema

### Frontend (new/modified)
- `app/src/pages/InboxPage.tsx` — Task inbox
- `app/src/components/ApprovalBanner.tsx` — Approval UI on records
- `app/src/components/KanbanBoard.tsx` — Modified: drag-drop support
- `app/src/components/Layout.tsx` — Modified: inbox badge in sidebar
- `app/src/hooks/useEventStream.ts` — SSE listener
- `app/src/hooks/useInboxCount.ts` — Badge count hook
