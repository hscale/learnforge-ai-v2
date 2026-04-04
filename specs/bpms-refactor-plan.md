# BPMS Systemic Refactor Plan — From Workflow Automation to Real BPM

**Date**: 2026-04-03
**Standards**: BPMN 2.0 (OMG/ISO 19510), ABPMP CBOK, ISO 9001 Process Approach
**Current compliance**: ~19% BPMN 2.0

---

## Diagnosis: What We Have vs What BPM Requires

### Current Architecture
```
Event Bus → Executor → Sequential DAG Walk → Action Handlers
                         (one node at a time, linear)
```

### What BPMN 2.0 Requires
```
Event Bus → Process Runtime
  → Token-based execution (tokens traverse the graph)
  → Gateway evaluation (XOR split/merge, AND fork/join, OR)
  → Activity lifecycle (created → ready → active → completing → completed)
  → Timer service (intermediate catch/boundary events)
  → Message correlator (inter-process communication)
  → Error propagation (boundary events → compensation)
  → Sub-process stack (embedded, call activity)
  → Variable scope (process → sub-process → activity)
```

### The Fundamental Problem

Our executor does this:
```go
for _, nodeID := range dag.Order {  // pre-computed linear order
    executeNode(nodeID)              // one at a time
}
```

BPMN 2.0 requires this:
```go
func advance(token *Token) {
    node := getNode(token.NodeID)
    switch node.Gateway {
    case XOR:  // exclusive: one token out
        branch := evaluateConditions(node.Outgoing)
        advance(&Token{NodeID: branch.Target})
    case AND:  // parallel: N tokens out, wait for all at join
        for _, flow := range node.Outgoing {
            advance(&Token{NodeID: flow.Target})  // fork
        }
    }
    switch node.Activity {
    case UserTask:
        pauseToken(token)  // wait for human
    case ServiceTask:
        result := executeService(node)
        advance(token.MoveTo(nextNode))
    }
}
```

---

## BPMN 2.0 Gap Analysis

| Category | Current | Target | Gap |
|----------|---------|--------|-----|
| **Execution Model** | Sequential DAG iteration | Token-based graph traversal | **CRITICAL** — requires engine rewrite |
| **Gateways** | XOR only (true/false) | XOR, AND, OR, Event-based | **CRITICAL** — no parallel, no multi-way |
| **Start Events** | Entity CRUD triggers | + Timer, Message, Signal, Manual | Medium |
| **End Events** | Implicit (last node) | Explicit: None, Error, Terminate, Signal | Medium |
| **Intermediate Events** | None | Timer catch, Message catch, Signal, Error boundary | **CRITICAL** — can't wait mid-process |
| **User Tasks** | Approval + ManualTask | + Form definition, multi-level, role-based | High |
| **Service Tasks** | Action handlers | + Input/output mapping, error boundary | High |
| **Script Tasks** | None | Data transformation, calculation | Medium |
| **Sub-Processes** | None | Embedded, Call Activity, Event Sub-Process | High |
| **Data Flow** | Context blob (Record + Variables) | Typed variables, I/O mapping, expressions | High |
| **Error Handling** | Fail-and-stop | Boundary events, compensation, error flows | **CRITICAL** |
| **Swimlanes** | None | Pools + Lanes for role-based routing | Medium |
| **Versioning** | Single version field | Version history, diff, rollback | Medium |
| **Process Analytics** | None | Cycle time, bottleneck, variant analysis | Medium |
| **Compliance** | Audit log only | Compliance mapping, attestation | Low |

---

## Refactor Phases

### Phase 1: Token-Based Engine Core (Foundation)

**Why first**: Everything else depends on this. Without tokens, you can't have parallel gateways, proper join semantics, or multiple active nodes.

**What changes**:

1. **New concept: Process Token**
   ```
   token {
     id, execution_id, current_node_id, status, parent_token_id,
     variables (JSONB — token-scoped data)
   }
   ```
   - A token represents one "thread" of execution within a process
   - Starts: one token created at start event
   - Parallel gateway: one token splits into N tokens (fork)
   - Join gateway: N tokens merge into one (synchronization)
   - End event: token consumed

2. **New table: `metadata.process_token`**
   ```sql
   CREATE TABLE metadata.process_token (
     id UUID PRIMARY KEY,
     execution_id UUID REFERENCES metadata.workflow_execution,
     current_node_id TEXT,
     status TEXT, -- 'active', 'waiting', 'completed', 'terminated'
     parent_token_id UUID, -- for fork/join tracking
     variables JSONB,
     created_at TIMESTAMPTZ,
     completed_at TIMESTAMPTZ
   );
   ```

3. **Rewrite executor core**:
   - Replace `for range dag.Order` with `advance(token)` recursive/queue-based traversal
   - Token moves through the graph, not nodes executing in pre-computed order
   - Multiple tokens can be active simultaneously (parallel paths)
   - Each token tracks its own position and local variables

4. **Backward compatibility**: Existing sequential workflows continue to work (single token, linear path)

**DB migration**: Add `process_token` table. Keep existing `workflow_node_state` for audit.

---

### Phase 2: Gateway Patterns (BPMN Core)

**Why**: Gateways are the heart of process logic. Without them, every process is a straight pipe.

**What to implement**:

1. **Exclusive Gateway (XOR)** — ALREADY EXISTS as `condition` node
   - Improve: support multi-way branching (not just true/false)
   - Add: default flow (if no condition matches)
   - Add: merge behavior (XOR join — first token through continues)

2. **Parallel Gateway (AND)** — NEW
   - Fork: incoming token spawns N outgoing tokens (one per outgoing edge)
   - Join: wait for ALL incoming tokens, then produce one outgoing token
   - Requires token-based engine from Phase 1

3. **Inclusive Gateway (OR)** — NEW
   - Fork: evaluate all outgoing conditions, spawn tokens for all that match
   - Join: wait for all active incoming tokens (not all possible, just active ones)

4. **Approval Rejection Branching** — CRITICAL FIX
   - Approval node gets TWO outgoing edges: "approved" and "rejected"
   - On approval: token follows "approved" edge
   - On rejection: token follows "rejected" edge
   - Currently: rejection kills the whole workflow — unacceptable

**Visual builder**: Add diamond gateway shapes to DuraDX palette with proper edge connection UX.

---

### Phase 3: Error Handling & Events (Resilience)

**Why**: Production processes fail. Without error handling, every failure kills the entire process.

**What to implement**:

1. **Boundary Error Event**
   - Attach to any activity (user task, service task)
   - If the activity fails, the boundary event catches the error
   - Routes to an error handling path (notification, compensation, retry)

2. **Error End Event**
   - Terminates the process with an error
   - Different from normal end — triggers error notification

3. **Timer Intermediate Event** (Catch)
   - Pause execution for a duration or until a specific date
   - Use case: "Wait 24 hours, then send reminder"
   - Implementation: token enters "waiting" state, timer service wakes it

4. **Timer Boundary Event**
   - Attach to user task: "If not completed in 48h, escalate"
   - Non-interrupting: creates a parallel path (reminder) while keeping the original task active
   - Interrupting: cancels the task and follows the escalation path

5. **Compensation**
   - When a process fails after some steps completed, undo the completed steps
   - Each activity can define a compensation handler
   - Use case: PO approved → budget deducted → vendor rejects → compensation undoes budget deduction

---

### Phase 4: Advanced Activities & Data (Usability)

**Why**: Real processes need rich interactions and data manipulation.

1. **User Task with Form Definition**
   - Each user task specifies which fields to show the assignee
   - Form schema stored in node config: `{ fields: [{name, type, required, options}] }`
   - Assignee sees a structured form, not just approve/reject buttons
   - Use case: "Enter approved amount" (might differ from requested amount)

2. **Script Task / Transform Node**
   - Execute data transformation logic
   - Expression language: basic math, string manipulation, date calculation
   - Use case: "Calculate total = quantity × unit_price × (1 + tax_rate)"

3. **Multi-Level Approval Chain**
   - Sequential: A approves → B approves → C approves
   - Percentage: 3 of 5 approvers must approve
   - Role-based: "Any user with role=finance-approver"

4. **Input/Output Mapping (Declarative)**
   - Each node defines explicit input mapping: which variables → which config fields
   - Each node defines explicit output mapping: which result fields → which variables
   - Use case: "Map PR.amount to PO.totalAmount, PR.vendor to PO.supplierName"

5. **Sub-Process / Call Activity**
   - Embed one process inside another
   - Call Activity: invoke a different workflow definition
   - Variable passing: parent → child (input), child → parent (output)

---

### Phase 5: Process Monitoring & Analytics (Visibility)

**Why**: You can't improve what you can't measure.

1. **Process Instance Dashboard**
   - Running / Completed / Failed counts per process
   - Average cycle time per process
   - Trend over time (daily/weekly/monthly)

2. **Node-Level Metrics**
   - Average duration per node (identify bottlenecks)
   - Failure rate per node
   - Queue time for user tasks (waiting for human)

3. **Execution Heatmap**
   - Overlay on the process diagram
   - Color nodes by: execution count, avg duration, failure rate
   - Visual bottleneck identification

4. **SLA Compliance Dashboard**
   - % of processes completed within SLA
   - Per-node SLA compliance
   - Trend over time

5. **Process Variant Analysis**
   - Which paths through the process are most common?
   - Are there unexpected paths (errors, retries)?
   - Compare actual execution vs designed "happy path"

---

### Phase 6: Process Governance (Enterprise)

**Why**: Production BPM requires change management, compliance, and accountability.

1. **Process Versioning**
   - Maintain version history (v1, v2, v3...) with full definition snapshot
   - Diff between versions (visual + structural)
   - Rollback to previous version
   - In-flight instances continue on old version; new instances use new version

2. **Process Owner & RACI**
   - Each process has an owner (accountable person)
   - RACI matrix: Responsible, Accountable, Consulted, Informed per activity

3. **Process Categories & Taxonomy**
   - Group processes by domain (not just module): Operational, Support, Management
   - Tag-based classification
   - ISO 9001 process map alignment

4. **Change Approval**
   - Changes to active processes require approval before deployment
   - Approval workflow for process changes (meta-workflow)

5. **Compliance Mapping**
   - Map process activities to regulatory requirements
   - Track compliance attestation per process instance
   - Generate compliance reports

---

## Implementation Priority & Effort

| Phase | Effort | Impact | Priority | Dependencies |
|-------|--------|--------|----------|-------------|
| **1. Token Engine** | 2 weeks | Critical | **P0** | None — foundational |
| **2. Gateways** | 1 week | Critical | **P0** | Phase 1 |
| **3. Error Handling** | 2 weeks | High | **P1** | Phase 1 |
| **4. Activities & Data** | 2 weeks | High | **P1** | Phase 2 |
| **5. Monitoring** | 1 week | Medium | **P2** | Phase 1 |
| **6. Governance** | 2 weeks | Medium | **P2** | Phase 1 |

**Total: ~10 weeks to production-grade BPMN 2.0 engine**

### MVP Path (4 weeks → ~60% BPMN compliance)

**Week 1-2**: Phase 1 (Token engine) + Phase 2 (Gateways)
- Token-based execution, XOR/AND/OR gateways, approval rejection branching

**Week 3**: Phase 3 (Error handling basics) + Phase 4 (Data mapping)
- Boundary error events, timer events, input/output mapping, script task

**Week 4**: Phase 5 (Basic monitoring)
- Process dashboard, node metrics, execution heatmap

---

## Architecture Decision: Rewrite vs Extend

### Option A: Extend Current Engine
- Add token tracking on top of current sequential executor
- Simulate parallel execution with coroutines
- **Pro**: Less code change, faster
- **Con**: Architectural debt, limited concurrency, fragile

### Option B: Rewrite Engine Core (Recommended)
- New `ProcessRuntime` package replacing current executor
- Token-based graph traversal from the start
- Keep existing DB schema, add `process_token` table
- **Pro**: Clean architecture, proper BPMN semantics, scalable
- **Con**: 2 weeks of engine work, migration effort

**Recommendation**: **Option B** — The current sequential iterator will never support parallel gateways or proper error handling. A clean rewrite of the ~400-line executor is faster than patching it with workarounds.

---

## Example: Purchase Order Process (After Refactor)

```bpmn
[Start: PR Created]
    │
[XOR Gateway: Amount Check]
    ├── amount < 1000 ──→ [Auto-Approve Task] ──→ [Create PO from PR]
    ├── amount 1000-10000 → [Manager Approval]
    │                          ├── approved ──→ [Create PO from PR]
    │                          └── rejected ──→ [Notify Requester] ──→ [Error End]
    └── amount > 10000 ──→ [AND Gateway: Parallel Approval]
                              ├── [VP Approval]
                              └── [Finance Approval]
                              └── [AND Join: Both Complete]
                                    ├── all approved ──→ [Create PO from PR]
                                    └── any rejected ──→ [Notify Requester] ──→ [Error End]

[Create PO from PR]  ← data mapping: PR fields → PO fields
    │
[AND Gateway: Parallel Prep]
    ├── [Select Vendor (User Task with form)]
    └── [Reserve Budget (Script Task: calculate)]
    └── [AND Join]
          │
    [Send PO to Vendor (Service Task)]
          │
    [Timer Event: Wait for delivery (boundary: 30 days)]
          │
    [Receive Goods (User Task: warehouse)]
          │
    [3-Way Match (Script: PO + Receipt + Invoice)]
          │
    [Process Payment (Service Task)]
          │
    [End: PO Closed]
```

This process uses: XOR gateway, AND gateway, approval with rejection, data mapping, script tasks, user tasks with forms, timer events, parallel execution — all from Phases 1-4.
