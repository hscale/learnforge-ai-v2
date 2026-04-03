package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"bpms/internal/engine/event"
	"bpms/internal/notification"
	wfservice "bpms/internal/workflow"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// eventToTrigger maps internal event types to workflow trigger type names.
var eventToTrigger = map[event.EventType]string{
	event.EntityCreated:      "recordCreated",
	event.EntityUpdated:      "recordUpdated",
	event.EntityDeleted:      "recordDeleted",
	event.EntityFieldChanged: "fieldChanged",
}

// Executor runs workflow definitions in response to entity events.
type Executor struct {
	pool     *pgxpool.Pool
	bus      *event.Bus
	actions  *ActionRegistry
	wfSvc    *wfservice.Service
	notifSvc *notification.Service
}

// NewExecutor creates a workflow executor.
func NewExecutor(pool *pgxpool.Pool, bus *event.Bus, actions *ActionRegistry, wfSvc *wfservice.Service) *Executor {
	return &Executor{
		pool:    pool,
		bus:     bus,
		actions: actions,
		wfSvc:   wfSvc,
	}
}

// SetNotificationService sets the notification service for sending notifications.
func (e *Executor) SetNotificationService(svc *notification.Service) {
	e.notifSvc = svc
}

// RegisterWithBus subscribes to entity events that can trigger workflows.
func (e *Executor) RegisterWithBus(bus *event.Bus) {
	for _, evtType := range []event.EventType{
		event.EntityCreated,
		event.EntityUpdated,
		event.EntityDeleted,
		event.EntityFieldChanged,
	} {
		et := evtType // capture
		bus.Subscribe(et, func(ctx context.Context, evt event.Event) {
			e.onEntityEvent(ctx, evt)
		})
	}
}

// onEntityEvent finds active workflow definitions matching the event and executes them.
func (e *Executor) onEntityEvent(ctx context.Context, evt event.Event) {
	triggerType, ok := eventToTrigger[evt.Type]
	if !ok {
		return
	}

	rows, err := e.pool.Query(ctx, `
		SELECT id, workspace_id
		FROM metadata.workflow_definition
		WHERE status = 'active'
		  AND trigger_type = $1
		  AND workspace_id = $2
		  AND (trigger_config->>'objectName' = $3 OR trigger_config->>'objectName' IS NULL)
	`, triggerType, evt.WorkspaceID, evt.ObjectName)
	if err != nil {
		log.Printf("workflow executor: query matching definitions: %v", err)
		return
	}
	defer rows.Close()

	type match struct {
		id  uuid.UUID
		ws  uuid.UUID
	}
	var matches []match
	for rows.Next() {
		var m match
		if err := rows.Scan(&m.id, &m.ws); err != nil {
			log.Printf("workflow executor: scan definition row: %v", err)
			continue
		}
		matches = append(matches, m)
	}

	for _, m := range matches {
		go func(defID uuid.UUID) {
			if err := e.Execute(context.Background(), defID, evt); err != nil {
				log.Printf("workflow executor: execute definition %s: %v", defID, err)
			}
		}(m.id)
	}
}

// Execute runs a workflow definition for a given triggering event.
func (e *Executor) Execute(ctx context.Context, definitionID uuid.UUID, evt event.Event) error {
	// 1. Load definition
	def, err := e.wfSvc.GetWorkflow(ctx, definitionID, evt.WorkspaceID)
	if err != nil {
		return fmt.Errorf("load workflow definition: %w", err)
	}

	// 2. Parse DAG
	dag, err := ParseDAG(def.Definition)
	if err != nil {
		return fmt.Errorf("parse workflow DAG: %w", err)
	}

	// 3. Create execution row
	executionID := uuid.New()
	wfCtx := NewContext(evt.Data)
	wfCtx.Variables["__workspaceId"] = evt.WorkspaceID.String()
	wfCtx.Variables["__objectName"] = evt.ObjectName

	// Set locale from event data (passed by frontend via __locale)
	if locale, ok := evt.Data["__locale"].(string); ok && locale != "" {
		wfCtx.Locale = locale
	}

	ctxJSON, _ := json.Marshal(wfCtx)

	_, err = e.pool.Exec(ctx, `
		INSERT INTO metadata.workflow_execution
			(id, workspace_id, definition_id, trigger_record_id, trigger_object_name, status, context, started_at)
		VALUES ($1, $2, $3, $4, $5, 'running', $6, now())
	`, executionID, evt.WorkspaceID, definitionID, evt.RecordID, evt.ObjectName, ctxJSON)
	if err != nil {
		return fmt.Errorf("create workflow execution: %w", err)
	}

	// Publish workflow.started event
	e.bus.Publish(ctx, event.Event{
		Type:        "workflow.started",
		WorkspaceID: evt.WorkspaceID,
		ObjectName:  "workflow_execution",
		RecordID:    executionID,
		Data: map[string]interface{}{
			"definitionId":    definitionID.String(),
			"triggerRecordId": evt.RecordID.String(),
			"objectName":      evt.ObjectName,
		},
	})

	// 4. Execute nodes in topological order
	return e.executeNodes(ctx, executionID, evt.WorkspaceID, dag, dag.Order, wfCtx, evt)
}

// executeNodes iterates through the given node IDs and executes each one.
// Condition nodes cause branching: only the taken branch is executed,
// nodes on the skipped branch are marked as 'skipped'.
func (e *Executor) executeNodes(ctx context.Context, executionID, wsID uuid.UUID, dag *DAG, nodeIDs []string, wfCtx *ExecutionContext, evt event.Event) error {
	// skipSet tracks nodes that should be skipped due to condition branching
	skipSet := make(map[string]bool)

	for _, nodeID := range nodeIDs {
		// Skip nodes on a not-taken condition branch
		if skipSet[nodeID] {
			continue
		}

		node, ok := dag.Nodes[nodeID]
		if !ok {
			continue
		}

		// Create node state row (status=running)
		nodeStateID := uuid.New()
		_, err := e.pool.Exec(ctx, `
			INSERT INTO metadata.workflow_node_state
				(id, execution_id, node_id, node_type, status, started_at)
			VALUES ($1, $2, $3, $4, 'running', now())
		`, nodeStateID, executionID, nodeID, node.Type)
		if err != nil {
			return fmt.Errorf("create node state for %s: %w", nodeID, err)
		}

		category := nodeCategory(node.Type)

		// Parallel gateway: passthrough — topological sort handles ordering
		if category == "parallel" {
			output := map[string]interface{}{"type": "parallel", "branches": len(dag.NextNodes(nodeID))}
			outputJSON, _ := json.Marshal(output)
			e.pool.Exec(ctx, `
				UPDATE metadata.workflow_node_state
				SET status = 'completed', output = $2, completed_at = now()
				WHERE id = $1
			`, nodeStateID, outputJSON)
			wfCtx.SetNodeOutput(nodeID, output)
			log.Printf("workflow executor: parallel node %s, %d branches", nodeID, len(dag.NextNodes(nodeID)))
			continue
		}

		// Wait/Timer node: pause execution, SLA monitor will resume
		if category == "wait" {
			durationHours := 0.0
			if v, ok := node.Data["hours"].(float64); ok {
				durationHours = v
			} else if v, ok := node.Data["duration"].(float64); ok {
				durationHours = v
			} else if v, ok := node.Data["minutes"].(float64); ok {
				durationHours = v / 60.0
			}
			if durationHours <= 0 {
				durationHours = 1 // default 1 hour
			}

			taskID := uuid.New()
			timeoutAt := time.Now().Add(time.Duration(durationHours * float64(time.Hour)))

			_, err = e.pool.Exec(ctx, `
				INSERT INTO metadata.workflow_human_task
					(id, workspace_id, execution_id, node_id, task_type, title, description, assignee_id, status, timeout_at)
				VALUES ($1, $2, $3, $4, 'timer_wait', $5, $6, $7, 'pending', $8)
			`, taskID, wsID, executionID, nodeID,
				fmt.Sprintf("Timer: wait %.1f hours", durationHours),
				"Auto-completes when timer expires",
				wsID, // system task — use workspace ID as placeholder assignee
				timeoutAt)
			if err != nil {
				e.failNode(ctx, nodeStateID, err.Error())
				e.failExecution(ctx, executionID, wsID, err.Error())
				return err
			}

			e.pool.Exec(ctx, `
				UPDATE metadata.workflow_execution
				SET status = 'paused', current_node_id = $2, updated_at = now()
				WHERE id = $1
			`, executionID, nodeID)

			e.pool.Exec(ctx, `
				UPDATE metadata.workflow_node_state SET status = 'waiting' WHERE id = $1
			`, nodeStateID)

			log.Printf("workflow executor: timer/wait node %s, pausing for %.1f hours", nodeID, durationHours)
			return nil // paused, SLA monitor will trigger resume
		}

		// Condition node: evaluate and determine branch
		if category == "condition" {
			result := EvalCondition(node.Data, wfCtx)
			output := map[string]interface{}{"result": result}

			// Determine which targets to follow vs skip
			nextNodes := dag.NextNodes(nodeID)
			var followTarget string
			var skipTargets []string

			branchLabel := "true"
			if !result {
				branchLabel = "false"
			}

			// Check labeled edges
			for _, target := range nextNodes {
				edgeLabel := ""
				if labels, ok := dag.EdgeLabels[nodeID]; ok {
					edgeLabel = labels[target]
				}
				if edgeLabel == branchLabel {
					followTarget = target
				} else if edgeLabel != "" {
					skipTargets = append(skipTargets, target)
				}
			}

			// Fallback: first edge = true, second = false
			if followTarget == "" && len(nextNodes) >= 2 {
				if result {
					followTarget = nextNodes[0]
					skipTargets = nextNodes[1:]
				} else {
					followTarget = nextNodes[1]
					skipTargets = []string{nextNodes[0]}
				}
			} else if followTarget == "" && len(nextNodes) == 1 {
				// Only one path — follow it regardless
				followTarget = nextNodes[0]
			}

			// Collect all descendants of the follow target so we don't accidentally skip them
			followDescendants := make(map[string]bool)
			if followTarget != "" {
				followDescendants = dag.Descendants(followTarget)
			}

			// Mark skipped branch nodes (and their exclusive descendants)
			for _, skipID := range skipTargets {
				skippedDescendants := dag.Descendants(skipID)
				for id := range skippedDescendants {
					// Don't skip nodes that are also reachable from the taken branch
					if !followDescendants[id] {
						skipSet[id] = true
						e.markNodeSkipped(ctx, executionID, id, node.Type)
					}
				}
			}

			// Complete the condition node
			outputJSON, _ := json.Marshal(output)
			_, err = e.pool.Exec(ctx, `
				UPDATE metadata.workflow_node_state
				SET status = 'completed', output = $2, completed_at = now()
				WHERE id = $1
			`, nodeStateID, outputJSON)
			if err != nil {
				return fmt.Errorf("complete condition node state %s: %w", nodeID, err)
			}

			wfCtx.SetNodeOutput(nodeID, output)

			log.Printf("workflow executor: condition node %s evaluated to %v, following=%s, skipping=%v",
				nodeID, result, followTarget, skipTargets)
			continue
		}

		// Parallel gateway (AND): passthrough — topological sort already orders branches
		if category == "parallel" {
			branches := len(dag.NextNodes(nodeID))
			output := map[string]interface{}{"type": "parallel", "branches": branches}
			outputJSON, _ := json.Marshal(output)
			e.pool.Exec(ctx, `
				UPDATE metadata.workflow_node_state
				SET status = 'completed', output = $2, completed_at = now()
				WHERE id = $1
			`, nodeStateID, outputJSON)
			wfCtx.SetNodeOutput(nodeID, output)
			log.Printf("workflow executor: parallel node %s, %d branches", nodeID, branches)
			continue
		}

		// Timer/Wait node: pause execution, SLA monitor will resume when timer expires
		if category == "wait" {
			durationHours := 1.0
			if v, ok := node.Data["hours"].(float64); ok && v > 0 {
				durationHours = v
			} else if v, ok := node.Data["duration"].(float64); ok && v > 0 {
				durationHours = v
			} else if v, ok := node.Data["minutes"].(float64); ok && v > 0 {
				durationHours = v / 60.0
			}

			taskID := uuid.New()
			timeoutAt := time.Now().Add(time.Duration(durationHours * float64(time.Hour)))

			e.pool.Exec(ctx, `
				INSERT INTO metadata.workflow_human_task
					(id, workspace_id, execution_id, node_id, task_type, title, assignee_id, status, timeout_at)
				VALUES ($1, $2, $3, $4, 'timer_wait', $5, $6, 'pending', $7)
			`, taskID, wsID, executionID, nodeID,
				fmt.Sprintf("Timer: wait %.1f hours", durationHours),
				wsID, timeoutAt)

			e.pool.Exec(ctx, `
				UPDATE metadata.workflow_execution
				SET status = 'paused', current_node_id = $2, updated_at = now()
				WHERE id = $1
			`, executionID, nodeID)
			e.pool.Exec(ctx, `
				UPDATE metadata.workflow_node_state SET status = 'waiting' WHERE id = $1
			`, nodeStateID)

			log.Printf("workflow executor: timer/wait node %s, pausing for %.1f hours", nodeID, durationHours)
			return nil
		}

		// Human-in-the-loop: pause execution
		if category == "human" {
			if err := e.handleHumanNode(ctx, executionID, wsID, node, wfCtx, evt); err != nil {
				e.failNode(ctx, nodeStateID, err.Error())
				e.failExecution(ctx, executionID, wsID, err.Error())
				return err
			}

			// Set execution to paused
			_, err = e.pool.Exec(ctx, `
				UPDATE metadata.workflow_execution
				SET status = 'paused', current_node_id = $2, updated_at = now()
				WHERE id = $1
			`, executionID, nodeID)
			if err != nil {
				return fmt.Errorf("pause execution: %w", err)
			}

			// Mark node state as waiting
			_, err = e.pool.Exec(ctx, `
				UPDATE metadata.workflow_node_state
				SET status = 'waiting'
				WHERE id = $1
			`, nodeStateID)
			if err != nil {
				return fmt.Errorf("set node waiting: %w", err)
			}

			e.bus.Publish(ctx, event.Event{
				Type:        "approval.pending",
				WorkspaceID: wsID,
				ObjectName:  "workflow_human_task",
				RecordID:    executionID,
				Data: map[string]interface{}{
					"executionId": executionID.String(),
					"nodeId":      nodeID,
					"taskType":    node.Type,
				},
			})

			return nil // paused, will resume later
		}

		// Action node: find handler and execute
		handler := e.actions.Get(node.Type)
		if handler == nil {
			errMsg := fmt.Sprintf("no action handler for node type: %s", node.Type)
			e.failNode(ctx, nodeStateID, errMsg)
			e.failExecution(ctx, executionID, wsID, errMsg)
			return fmt.Errorf(errMsg)
		}

		// Resolve config templates with context
		config := wfCtx.ResolveConfig(node.Data)

		// Store input
		inputJSON, _ := json.Marshal(config)
		e.pool.Exec(ctx, `
			UPDATE metadata.workflow_node_state SET input = $2 WHERE id = $1
		`, nodeStateID, inputJSON)

		output, err := handler.Execute(ctx, config, wfCtx)
		if err != nil {
			e.failNode(ctx, nodeStateID, err.Error())
			e.failExecution(ctx, executionID, wsID, err.Error())
			return fmt.Errorf("execute node %s (%s): %w", nodeID, node.Type, err)
		}

		// Record output and complete node
		outputJSON, _ := json.Marshal(output)
		_, err = e.pool.Exec(ctx, `
			UPDATE metadata.workflow_node_state
			SET status = 'completed', output = $2, completed_at = now()
			WHERE id = $1
		`, nodeStateID, outputJSON)
		if err != nil {
			return fmt.Errorf("complete node state %s: %w", nodeID, err)
		}

		// Store output in workflow context for downstream nodes
		wfCtx.SetNodeOutput(nodeID, output)
	}

	// All nodes completed successfully
	_, err := e.pool.Exec(ctx, `
		UPDATE metadata.workflow_execution
		SET status = 'completed', completed_at = now(), updated_at = now()
		WHERE id = $1
	`, executionID)
	if err != nil {
		return fmt.Errorf("complete execution: %w", err)
	}

	// Save final context
	ctxJSON, _ := json.Marshal(wfCtx)
	e.pool.Exec(ctx, `
		UPDATE metadata.workflow_execution SET context = $2 WHERE id = $1
	`, executionID, ctxJSON)

	e.bus.Publish(ctx, event.Event{
		Type:        "workflow.completed",
		WorkspaceID: wsID,
		ObjectName:  "workflow_execution",
		RecordID:    executionID,
		Data: map[string]interface{}{
			"executionId": executionID.String(),
		},
	})

	// Notify trigger record creator about completion
	if e.notifSvc != nil {
		e.notifyWorkflowResult(ctx, executionID, wsID, "workflow_completed", "Workflow completed", "")
	}

	return nil
}

// handleHumanNode creates human task and task assignment records.
func (e *Executor) handleHumanNode(ctx context.Context, executionID, wsID uuid.UUID, node *Node, wfCtx *ExecutionContext, evt event.Event) error {
	taskType := node.Type // "approval" or "manualTask"

	// Resolve config (handles i18n maps and template substitution)
	resolvedData := wfCtx.ResolveConfig(node.Data)

	title, _ := resolvedData["title"].(string)
	if title == "" {
		title = fmt.Sprintf("%s task", taskType)
	}
	description, _ := resolvedData["description"].(string)

	assigneeID := e.resolveAssignee(node.Data, wfCtx, evt)

	var timeoutAt *time.Time
	if timeoutStr, ok := node.Data["timeout"].(string); ok && timeoutStr != "" {
		if d, err := time.ParseDuration(timeoutStr); err == nil {
			t := time.Now().Add(d)
			timeoutAt = &t
		}
	}

	humanTaskID := uuid.New()
	_, err := e.pool.Exec(ctx, `
		INSERT INTO metadata.workflow_human_task
			(id, workspace_id, execution_id, node_id, task_type, title, description, assignee_id, record_id, object_name, timeout_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, humanTaskID, wsID, executionID, node.ID, taskType, title, description,
		assigneeID, evt.RecordID, evt.ObjectName, timeoutAt)
	if err != nil {
		return fmt.Errorf("create human task: %w", err)
	}

	// Create unified task assignment
	_, err = e.pool.Exec(ctx, `
		INSERT INTO metadata.task_assignment
			(workspace_id, assignee_id, source_type, source_id, title, description, record_id, object_name, module_name, priority, due_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, wsID, assigneeID, "workflow_human_task", humanTaskID, title, description,
		evt.RecordID, evt.ObjectName, nil, "normal", timeoutAt)
	if err != nil {
		return fmt.Errorf("create task assignment: %w", err)
	}

	// Notify assignee
	if e.notifSvc != nil && assigneeID != uuid.Nil {
		notifType := "task_assigned"
		if taskType == "approval" {
			notifType = "approval_requested"
		}
		link := "/tasks"
		_ = e.notifSvc.Create(ctx, wsID, assigneeID, notifType, title, description, link)
	}

	return nil
}

// resolveAssignee determines the assignee UUID from node config.
func (e *Executor) resolveAssignee(data map[string]interface{}, wfCtx *ExecutionContext, evt event.Event) uuid.UUID {
	// Check approverId or assignTo in node config
	for _, key := range []string{"approverId", "assignTo"} {
		if v, ok := data[key].(string); ok && v != "" && v != "record_owner" {
			if id, err := uuid.Parse(v); err == nil {
				return id
			}
		}
	}

	// Try record owner from event data
	if ownerID, ok := evt.Data["owner_id"].(string); ok && ownerID != "" {
		if id, err := uuid.Parse(ownerID); err == nil {
			return id
		}
	}

	// Fall back to workspace ID from context variables as a last-resort user
	if wsUserID, ok := wfCtx.Variables["__userId"].(string); ok {
		if id, err := uuid.Parse(wsUserID); err == nil {
			return id
		}
	}

	// Ultimate fallback: zero UUID (should not happen in practice)
	return uuid.Nil
}

// ResumeExecution continues a paused workflow after human task completion.
func (e *Executor) ResumeExecution(ctx context.Context, executionID uuid.UUID) error {
	// 1. Load execution
	var wsID, defID uuid.UUID
	var status, currentNodeID string
	var ctxJSON []byte
	err := e.pool.QueryRow(ctx, `
		SELECT workspace_id, definition_id, status, current_node_id, context
		FROM metadata.workflow_execution
		WHERE id = $1
	`, executionID).Scan(&wsID, &defID, &status, &currentNodeID, &ctxJSON)
	if err != nil {
		return fmt.Errorf("load execution: %w", err)
	}

	if status != "paused" {
		return fmt.Errorf("execution %s is not paused (status=%s)", executionID, status)
	}

	// 2. Load definition
	def, err := e.wfSvc.GetWorkflow(ctx, defID, wsID)
	if err != nil {
		return fmt.Errorf("load definition for resume: %w", err)
	}

	// 3. Parse DAG
	dag, err := ParseDAG(def.Definition)
	if err != nil {
		return fmt.Errorf("parse DAG for resume: %w", err)
	}

	// 4. Restore execution context
	var wfCtx ExecutionContext
	if err := json.Unmarshal(ctxJSON, &wfCtx); err != nil {
		// Fallback to empty context
		wfCtx = ExecutionContext{
			Record:    make(map[string]interface{}),
			Variables: make(map[string]interface{}),
		}
	}

	// 5. Mark current node as completed
	_, err = e.pool.Exec(ctx, `
		UPDATE metadata.workflow_node_state
		SET status = 'completed', completed_at = now()
		WHERE execution_id = $1 AND node_id = $2
	`, executionID, currentNodeID)
	if err != nil {
		return fmt.Errorf("complete paused node: %w", err)
	}

	// 6. Set execution back to running
	_, err = e.pool.Exec(ctx, `
		UPDATE metadata.workflow_execution
		SET status = 'running', current_node_id = NULL, updated_at = now()
		WHERE id = $1
	`, executionID)
	if err != nil {
		return fmt.Errorf("resume execution: %w", err)
	}

	// 7. Find remaining nodes after current node
	remaining := e.remainingNodes(dag, currentNodeID)

	// 7b. Check if the human node has branching (approved/rejected edges)
	// If so, apply skip logic similar to condition nodes
	nextNodes := dag.NextNodes(currentNodeID)
	if len(nextNodes) > 1 && dag.EdgeLabels[currentNodeID] != nil {
		// Load the human task decision
		var decision string
		_ = e.pool.QueryRow(ctx, `
			SELECT COALESCE(decision->>'action', 'approved')
			FROM metadata.workflow_human_task
			WHERE execution_id = $1 AND node_id = $2
			ORDER BY created_at DESC LIMIT 1
		`, executionID, currentNodeID).Scan(&decision)

		// Map decision to branch label
		branchLabel := "true" // approved = true branch
		if decision == "rejected" || decision == "reject" {
			branchLabel = "false"
		}

		// Determine follow vs skip targets (same logic as condition nodes)
		var followTarget string
		var skipTargets []string
		for _, target := range nextNodes {
			edgeLabel := ""
			if labels, ok := dag.EdgeLabels[currentNodeID]; ok {
				edgeLabel = labels[target]
			}
			if edgeLabel == branchLabel || edgeLabel == decision {
				followTarget = target
			} else if edgeLabel != "" {
				skipTargets = append(skipTargets, target)
			}
		}

		// Fallback: first edge = true, second = false
		if followTarget == "" && len(nextNodes) >= 2 {
			if branchLabel == "true" {
				followTarget = nextNodes[0]
				skipTargets = nextNodes[1:]
			} else {
				followTarget = nextNodes[1]
				skipTargets = []string{nextNodes[0]}
			}
		}

		// Build skip set for remaining nodes
		if len(skipTargets) > 0 {
			followDescendants := make(map[string]bool)
			if followTarget != "" {
				followDescendants = dag.Descendants(followTarget)
			}

			skipSet := make(map[string]bool)
			for _, skipID := range skipTargets {
				skippedDescendants := dag.Descendants(skipID)
				for id := range skippedDescendants {
					if !followDescendants[id] {
						skipSet[id] = true
						e.markNodeSkipped(ctx, executionID, id, "human_branch")
					}
				}
			}

			// Filter remaining nodes to exclude skipped ones
			var filtered []string
			for _, id := range remaining {
				if !skipSet[id] {
					filtered = append(filtered, id)
				}
			}
			remaining = filtered
		}

		log.Printf("workflow executor: human node %s decision=%s, branchLabel=%s, follow=%s, skip=%v",
			currentNodeID, decision, branchLabel, followTarget, skipTargets)
	}
	if len(remaining) == 0 {
		// No more nodes — complete execution
		_, err = e.pool.Exec(ctx, `
			UPDATE metadata.workflow_execution
			SET status = 'completed', completed_at = now(), updated_at = now()
			WHERE id = $1
		`, executionID)
		if err != nil {
			return fmt.Errorf("complete execution after resume: %w", err)
		}

		e.bus.Publish(ctx, event.Event{
			Type:        "workflow.completed",
			WorkspaceID: wsID,
			ObjectName:  "workflow_execution",
			RecordID:    executionID,
			Data: map[string]interface{}{
				"executionId": executionID.String(),
			},
		})
		return nil
	}

	// 8. Build a synthetic event for executeNodes
	evt := event.Event{
		WorkspaceID: wsID,
		ObjectName:  toString(wfCtx.Variables["__objectName"]),
	}

	return e.executeNodes(ctx, executionID, wsID, dag, remaining, &wfCtx, evt)
}

// remainingNodes returns the nodes in DAG.Order that come after the given nodeID.
func (e *Executor) remainingNodes(dag *DAG, afterNodeID string) []string {
	found := false
	var remaining []string
	for _, id := range dag.Order {
		if found {
			remaining = append(remaining, id)
		}
		if id == afterNodeID {
			found = true
		}
	}
	return remaining
}

// markNodeSkipped inserts a node state row with status 'skipped' for a condition branch not taken.
func (e *Executor) markNodeSkipped(ctx context.Context, executionID uuid.UUID, nodeID string, conditionNodeType string) {
	_, err := e.pool.Exec(ctx, `
		INSERT INTO metadata.workflow_node_state
			(id, execution_id, node_id, node_type, status, started_at, completed_at, output)
		VALUES ($1, $2, $3, $4, 'skipped', now(), now(), $5)
		ON CONFLICT DO NOTHING
	`, uuid.New(), executionID, nodeID, conditionNodeType,
		[]byte(`{"reason":"condition branch not taken"}`))
	if err != nil {
		log.Printf("workflow executor: failed to mark node %s as skipped: %v", nodeID, err)
	}
}

// failNode marks a node state as failed.
func (e *Executor) failNode(ctx context.Context, nodeStateID uuid.UUID, errMsg string) {
	_, err := e.pool.Exec(ctx, `
		UPDATE metadata.workflow_node_state
		SET status = 'failed', error_message = $2, completed_at = now()
		WHERE id = $1
	`, nodeStateID, errMsg)
	if err != nil {
		log.Printf("workflow executor: failed to mark node failed: %v", err)
	}
}

// failExecution marks a workflow execution as failed.
func (e *Executor) failExecution(ctx context.Context, executionID, wsID uuid.UUID, errMsg string) {
	_, err := e.pool.Exec(ctx, `
		UPDATE metadata.workflow_execution
		SET status = 'failed', error_message = $2, completed_at = now(), updated_at = now()
		WHERE id = $1
	`, executionID, errMsg)
	if err != nil {
		log.Printf("workflow executor: failed to mark execution failed: %v", err)
	}

	e.bus.Publish(ctx, event.Event{
		Type:        "workflow.failed",
		WorkspaceID: wsID,
		ObjectName:  "workflow_execution",
		RecordID:    executionID,
		Data: map[string]interface{}{
			"executionId": executionID.String(),
			"error":       errMsg,
		},
	})

	// Notify about failure
	if e.notifSvc != nil {
		e.notifyWorkflowResult(ctx, executionID, wsID, "workflow_failed", "Workflow failed", errMsg)
	}
}

// notifyWorkflowResult sends a notification about a workflow execution result.
func (e *Executor) notifyWorkflowResult(ctx context.Context, executionID, wsID uuid.UUID, notifType, title, body string) {
	// Look up the definition name and trigger record creator
	var defName string
	var triggerRecordID *uuid.UUID
	var triggerObjectName *string
	err := e.pool.QueryRow(ctx, `
		SELECT wd.name, we.trigger_record_id, we.trigger_object_name
		FROM metadata.workflow_execution we
		JOIN metadata.workflow_definition wd ON we.definition_id = wd.id
		WHERE we.id = $1
	`, executionID).Scan(&defName, &triggerRecordID, &triggerObjectName)
	if err != nil {
		return
	}

	fullTitle := title + ": " + defName
	link := "/workflows"

	// Try to find the workspace members to notify (use first admin/owner)
	rows, err := e.pool.Query(ctx, `
		SELECT user_id FROM core.workspace_member
		WHERE workspace_id = $1 AND role IN ('owner', 'admin')
		LIMIT 3
	`, wsID)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var userID uuid.UUID
		if err := rows.Scan(&userID); err != nil {
			continue
		}
		_ = e.notifSvc.Create(ctx, wsID, userID, notifType, fullTitle, body, link)
	}
}
