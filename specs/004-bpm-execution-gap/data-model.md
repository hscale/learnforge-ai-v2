# Data Model: BPM Execution Gap

**Date**: 2026-04-03 | **Branch**: `004-bpm-execution-gap`

## New Tables

All tables in `metadata` schema (shared, scoped by `workspace_id`).

### workflow_execution

Tracks each run of a workflow definition.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() | |
| workspace_id | UUID | NOT NULL, FK workspace | |
| definition_id | UUID | NOT NULL, FK workflow_definition | Which workflow |
| trigger_record_id | UUID | | Record that triggered this execution |
| trigger_object_name | TEXT | | Object type of trigger record |
| status | TEXT | NOT NULL, DEFAULT 'running' | running, paused, completed, failed, cancelled |
| current_node_id | TEXT | | Node ID currently executing (from definition JSON) |
| context | JSONB | NOT NULL, DEFAULT '{}' | Workflow variables, record snapshot, accumulated outputs |
| error_message | TEXT | | Last error if failed |
| started_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() | |
| completed_at | TIMESTAMPTZ | | |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() | |

**Indexes**: `(workspace_id, status)`, `(definition_id)`, `(trigger_record_id)`

### workflow_node_state

Tracks execution state of each node within a workflow execution.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() | |
| execution_id | UUID | NOT NULL, FK workflow_execution ON DELETE CASCADE | |
| node_id | TEXT | NOT NULL | Node ID from definition JSON |
| node_type | TEXT | NOT NULL | e.g., 'createRecord', 'approval' |
| status | TEXT | NOT NULL, DEFAULT 'pending' | pending, running, completed, failed, skipped |
| input | JSONB | | Resolved config passed to node |
| output | JSONB | | Result from node execution |
| error_message | TEXT | | Error if failed |
| started_at | TIMESTAMPTZ | | |
| completed_at | TIMESTAMPTZ | | |

**Indexes**: `(execution_id, node_id)` UNIQUE, `(execution_id, status)`

### workflow_human_task

Human-in-the-loop tasks created by approval/manualTask nodes.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() | |
| workspace_id | UUID | NOT NULL, FK workspace | |
| execution_id | UUID | NOT NULL, FK workflow_execution | |
| node_id | TEXT | NOT NULL | Node that created this task |
| task_type | TEXT | NOT NULL | 'approval' or 'manual_task' |
| title | TEXT | NOT NULL | Display title |
| description | TEXT | | Instructions for assignee |
| assignee_id | UUID | NOT NULL | User who must act |
| record_id | UUID | | Related record |
| object_name | TEXT | | Related object type |
| status | TEXT | NOT NULL, DEFAULT 'pending' | pending, approved, rejected, completed, timeout |
| decision | JSONB | | Approval decision + comment |
| timeout_at | TIMESTAMPTZ | | When this task expires |
| escalation_target_id | UUID | | Who to escalate to on timeout |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() | |
| completed_at | TIMESTAMPTZ | | |

**Indexes**: `(workspace_id, assignee_id, status)`, `(execution_id)`, `(record_id)`, `(status, timeout_at)` for SLA monitor

### task_assignment

Unified inbox items aggregating all types of work assigned to a user.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() | |
| workspace_id | UUID | NOT NULL, FK workspace | |
| assignee_id | UUID | NOT NULL | |
| source_type | TEXT | NOT NULL | 'workflow_approval', 'workflow_task', 'sla_breach' |
| source_id | UUID | NOT NULL | FK to workflow_human_task or other source |
| title | TEXT | NOT NULL | Display title |
| description | TEXT | | |
| record_id | UUID | | Related record to navigate to |
| object_name | TEXT | | Related object type |
| module_name | TEXT | | Source module (crm, helpdesk, etc.) |
| priority | TEXT | DEFAULT 'normal' | low, normal, high, urgent |
| status | TEXT | NOT NULL, DEFAULT 'pending' | pending, completed, dismissed |
| due_at | TIMESTAMPTZ | | |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() | |
| completed_at | TIMESTAMPTZ | | |

**Indexes**: `(workspace_id, assignee_id, status)` for inbox query, `(workspace_id, status, due_at)` for overdue check

---

## Existing Table Modifications

### workflow_definition (no changes)
Already has: `status`, `trigger_type`, `trigger_config`, `definition` (JSONB). Sufficient for executor.

### No changes to process_definition tables
Process engine remains independent. May integrate later if needed.

---

## Entity Relationships

```
workflow_definition 1──* workflow_execution
workflow_execution  1──* workflow_node_state
workflow_execution  1──* workflow_human_task
workflow_human_task 1──1 task_assignment (via source_type + source_id)

task_assignment ──> workspace member (assignee_id)
task_assignment ──> any record (record_id + object_name)
```

---

## State Transitions

### workflow_execution.status
```
running → completed    (all nodes done)
running → paused       (human task node reached)
running → failed       (node execution error)
running → cancelled    (manual cancellation)
paused  → running      (human task completed, resume)
failed  → running      (retry from failed node)
```

### workflow_node_state.status
```
pending  → running     (node starts executing)
running  → completed   (success)
running  → failed      (error)
pending  → skipped     (condition branch not taken)
```

### workflow_human_task.status
```
pending  → approved    (user approves)
pending  → rejected    (user rejects)
pending  → completed   (manual task done)
pending  → timeout     (SLA monitor timeout)
```

### task_assignment.status
```
pending   → completed  (user acts on it)
pending   → dismissed  (user dismisses)
```

---

## Migration File

New migration: `007_workflow_execution.sql`

```sql
-- Workflow execution tracking
CREATE TABLE IF NOT EXISTS metadata.workflow_execution (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL,
    definition_id UUID NOT NULL REFERENCES metadata.workflow_definition(id),
    trigger_record_id UUID,
    trigger_object_name TEXT,
    status TEXT NOT NULL DEFAULT 'running',
    current_node_id TEXT,
    context JSONB NOT NULL DEFAULT '{}',
    error_message TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_wf_exec_ws_status ON metadata.workflow_execution(workspace_id, status);
CREATE INDEX idx_wf_exec_def ON metadata.workflow_execution(definition_id);
CREATE INDEX idx_wf_exec_record ON metadata.workflow_execution(trigger_record_id);

-- Node-level execution state
CREATE TABLE IF NOT EXISTS metadata.workflow_node_state (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    execution_id UUID NOT NULL REFERENCES metadata.workflow_execution(id) ON DELETE CASCADE,
    node_id TEXT NOT NULL,
    node_type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    input JSONB,
    output JSONB,
    error_message TEXT,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_wf_node_exec_node ON metadata.workflow_node_state(execution_id, node_id);
CREATE INDEX idx_wf_node_exec_status ON metadata.workflow_node_state(execution_id, status);

-- Human-in-the-loop tasks
CREATE TABLE IF NOT EXISTS metadata.workflow_human_task (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL,
    execution_id UUID NOT NULL REFERENCES metadata.workflow_execution(id),
    node_id TEXT NOT NULL,
    task_type TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    assignee_id UUID NOT NULL,
    record_id UUID,
    object_name TEXT,
    status TEXT NOT NULL DEFAULT 'pending',
    decision JSONB,
    timeout_at TIMESTAMPTZ,
    escalation_target_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX idx_wf_human_ws_assignee ON metadata.workflow_human_task(workspace_id, assignee_id, status);
CREATE INDEX idx_wf_human_exec ON metadata.workflow_human_task(execution_id);
CREATE INDEX idx_wf_human_record ON metadata.workflow_human_task(record_id);
CREATE INDEX idx_wf_human_timeout ON metadata.workflow_human_task(status, timeout_at);

-- Unified task inbox
CREATE TABLE IF NOT EXISTS metadata.task_assignment (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL,
    assignee_id UUID NOT NULL,
    source_type TEXT NOT NULL,
    source_id UUID NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    record_id UUID,
    object_name TEXT,
    module_name TEXT,
    priority TEXT DEFAULT 'normal',
    status TEXT NOT NULL DEFAULT 'pending',
    due_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX idx_task_inbox ON metadata.task_assignment(workspace_id, assignee_id, status);
CREATE INDEX idx_task_overdue ON metadata.task_assignment(workspace_id, status, due_at);
```
