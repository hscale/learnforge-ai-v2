# GraphQL API Contracts: BPM Execution

## Workflow Execution Queries (via /graphql)

### myTasks — Inbox query

```graphql
query($filter: TaskAssignmentFilterInput, $orderBy: [TaskAssignmentOrderByInput]) {
  myTasks(filter: $filter, orderBy: $orderBy) {
    totalCount
    edges {
      node {
        id
        sourceType        # workflow_approval | workflow_task | sla_breach
        sourceId
        title
        description
        recordId
        objectName
        moduleName
        priority          # low | normal | high | urgent
        status            # pending | completed | dismissed
        dueAt
        createdAt
        completedAt
      }
    }
  }
}
```

**Filter fields**: `status`, `sourceType`, `moduleName`, `priority`, `dueAt` (supports `lt`, `gt` for overdue queries)
**OrderBy fields**: `dueAt`, `priority`, `createdAt`

### myTasksCount — Badge count (lightweight)

```graphql
query {
  myTasksCount {
    total
    approvals
    tasks
    overdue
  }
}
```

### workflowExecutions — Execution history for a workflow

```graphql
query($definitionId: UUID!, $filter: WorkflowExecutionFilterInput) {
  workflowExecutions(definitionId: $definitionId, filter: $filter) {
    totalCount
    edges {
      node {
        id
        status          # running | paused | completed | failed | cancelled
        triggerRecordId
        triggerObjectName
        currentNodeId
        startedAt
        completedAt
        errorMessage
      }
    }
  }
}
```

### workflowExecution — Single execution detail

```graphql
query($id: UUID!) {
  workflowExecution(id: $id) {
    id
    status
    triggerRecordId
    triggerObjectName
    context
    startedAt
    completedAt
    errorMessage
    nodeStates {
      nodeId
      nodeType
      status
      input
      output
      errorMessage
      startedAt
      completedAt
    }
  }
}
```

### recordApprovals — Pending approvals for a specific record

```graphql
query($recordId: UUID!) {
  recordApprovals(recordId: $recordId) {
    id
    taskType          # approval | manual_task
    title
    description
    assigneeId
    status            # pending | approved | rejected | completed | timeout
    decision
    timeoutAt
    createdAt
    completedAt
  }
}
```

---

## Workflow Execution Mutations (via /graphql)

### completeHumanTask — Approve/Reject/Complete

```graphql
mutation($input: CompleteHumanTaskInput!) {
  completeHumanTask(input: $input) {
    id
    status
    completedAt
  }
}

# input type
input CompleteHumanTaskInput {
  taskId: UUID!
  action: String!        # "approve" | "reject" | "complete" | "request_info"
  comment: String        # Required for reject
  data: JSON             # Optional additional data
}
```

### cancelWorkflowExecution

```graphql
mutation($id: UUID!) {
  cancelWorkflowExecution(id: $id) {
    id
    status
  }
}
```

### retryWorkflowExecution — Retry from failed node

```graphql
mutation($id: UUID!) {
  retryWorkflowExecution(id: $id) {
    id
    status
    currentNodeId
  }
}
```

### dismissTask — Dismiss inbox item

```graphql
mutation($id: UUID!) {
  dismissTask(id: $id) {
    id
    status
  }
}
```

---

## SSE Events (via /events)

Event payload format (JSON):
```json
{
  "type": "task.created",
  "workspaceId": "uuid",
  "data": { ... }
}
```

### Event Types

| Type | Payload | Triggers |
|------|---------|----------|
| `task.created` | `{ taskId, assigneeId, title, sourceType }` | New inbox item |
| `task.completed` | `{ taskId, assigneeId }` | Task resolved |
| `workflow.started` | `{ executionId, definitionId, triggerRecordId }` | Workflow begins |
| `workflow.completed` | `{ executionId, status }` | Workflow finishes |
| `workflow.failed` | `{ executionId, errorMessage, nodeId }` | Workflow error |
| `approval.pending` | `{ humanTaskId, assigneeId, recordId, title }` | Approval requested |
| `approval.decided` | `{ humanTaskId, action, assigneeId }` | Approval resolved |
