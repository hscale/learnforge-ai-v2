package graphql

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"bpms/internal/audit"
	"bpms/internal/auth"
	"bpms/internal/engine/workflow"
	"bpms/internal/notification"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ExecutionResolver handles workflow execution queries and mutations.
type ExecutionResolver struct {
	pool     *pgxpool.Pool
	executor *workflow.Executor
	notifSvc *notification.Service
	auditSvc *audit.Service
}

// NewExecutionResolver creates a new execution resolver.
func NewExecutionResolver(pool *pgxpool.Pool, executor *workflow.Executor, notifSvc *notification.Service) *ExecutionResolver {
	return &ExecutionResolver{
		pool:     pool,
		executor: executor,
		notifSvc: notifSvc,
	}
}

// SetAuditService sets the audit service for audit log queries.
func (r *ExecutionResolver) SetAuditService(svc *audit.Service) {
	r.auditSvc = svc
}

// executionOps lists the operations this resolver handles.
var executionOps = map[string]bool{
	"workflowExecutions":       true,
	"workflowExecution":        true,
	"cancelWorkflowExecution":  true,
	"retryWorkflowExecution":   true,
	"myTasks":                  true,
	"myTasksCount":             true,
	"dismissTask":              true,
	"completeHumanTask":        true,
	"recordApprovals":          true,
	"myNotifications":          true,
	"notificationCount":        true,
	"markNotificationRead":     true,
	"markAllNotificationsRead": true,
	"dashboardMetrics":         true,
	"auditLog":                 true,
}

// IsExecutionOp returns true if the operation name is handled by this resolver.
func IsExecutionOp(op string) bool {
	return executionOps[op]
}

// Resolve dispatches the operation to the appropriate handler.
func (r *ExecutionResolver) Resolve(ctx context.Context, op string, vars map[string]interface{}) (interface{}, error) {
	switch op {
	case "workflowExecutions":
		return r.resolveList(ctx, vars)
	case "workflowExecution":
		return r.resolveGet(ctx, vars)
	case "cancelWorkflowExecution":
		return r.resolveCancel(ctx, vars)
	case "retryWorkflowExecution":
		return r.resolveRetry(ctx, vars)
	case "myTasks":
		return r.resolveMyTasks(ctx, vars)
	case "myTasksCount":
		return r.resolveMyTasksCount(ctx, vars)
	case "dismissTask":
		return r.resolveDismissTask(ctx, vars)
	case "completeHumanTask":
		return r.resolveCompleteHumanTask(ctx, vars)
	case "recordApprovals":
		return r.resolveRecordApprovals(ctx, vars)
	case "myNotifications":
		return r.resolveMyNotifications(ctx, vars)
	case "notificationCount":
		return r.resolveNotificationCount(ctx, vars)
	case "markNotificationRead":
		return r.resolveMarkNotificationRead(ctx, vars)
	case "markAllNotificationsRead":
		return r.resolveMarkAllNotificationsRead(ctx, vars)
	case "dashboardMetrics":
		return r.resolveDashboardMetrics(ctx)
	case "auditLog":
		return r.resolveAuditLog(ctx, vars)
	default:
		return nil, fmt.Errorf("unknown execution operation: %s", op)
	}
}

// resolveList returns workflow executions for a given definition.
func (r *ExecutionResolver) resolveList(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}

	defIDStr, _ := vars["definitionId"].(string)
	if defIDStr == "" {
		return nil, fmt.Errorf("definitionId is required")
	}
	defID, err := uuid.Parse(defIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid definitionId: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, workspace_id, definition_id, trigger_record_id, trigger_object_name,
		       status, current_node_id, error_message, started_at, completed_at, created_at, updated_at
		FROM metadata.workflow_execution
		WHERE definition_id = $1 AND workspace_id = $2
		ORDER BY created_at DESC
		LIMIT 100
	`, defID, wsID)
	if err != nil {
		return nil, fmt.Errorf("query executions: %w", err)
	}
	defer rows.Close()

	var edges []interface{}
	for rows.Next() {
		var (
			id, wID, dID                  uuid.UUID
			triggerRecordID               *uuid.UUID
			triggerObjectName             *string
			status                        string
			currentNodeID, errorMessage   *string
			startedAt, createdAt, updatedAt time.Time
			completedAt                   *time.Time
		)
		if err := rows.Scan(&id, &wID, &dID, &triggerRecordID, &triggerObjectName,
			&status, &currentNodeID, &errorMessage, &startedAt, &completedAt,
			&createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan execution: %w", err)
		}

		node := map[string]interface{}{
			"id":                id.String(),
			"workspaceId":      wID.String(),
			"definitionId":     dID.String(),
			"triggerObjectName": triggerObjectName,
			"status":           status,
			"currentNodeId":    currentNodeID,
			"errorMessage":     errorMessage,
			"startedAt":        startedAt,
			"completedAt":      completedAt,
			"createdAt":        createdAt,
			"updatedAt":        updatedAt,
		}
		if triggerRecordID != nil {
			node["triggerRecordId"] = triggerRecordID.String()
		}
		edges = append(edges, map[string]interface{}{"node": node})
	}

	count := len(edges)
	return map[string]interface{}{
		"workflowExecution": map[string]interface{}{
			"totalCount": count,
			"edges":      edges,
		},
	}, nil
}

// resolveGet returns a single execution with its node states.
func (r *ExecutionResolver) resolveGet(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}

	idStr, _ := vars["id"].(string)
	if idStr == "" {
		return nil, fmt.Errorf("id is required")
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	// Fetch execution
	var (
		execID, wID, dID                uuid.UUID
		triggerRecordID                 *uuid.UUID
		triggerObjectName               *string
		status                          string
		currentNodeID, errorMessage     *string
		startedAt, createdAt, updatedAt time.Time
		completedAt                     *time.Time
	)
	err = r.pool.QueryRow(ctx, `
		SELECT id, workspace_id, definition_id, trigger_record_id, trigger_object_name,
		       status, current_node_id, error_message, started_at, completed_at, created_at, updated_at
		FROM metadata.workflow_execution
		WHERE id = $1 AND workspace_id = $2
	`, id, wsID).Scan(&execID, &wID, &dID, &triggerRecordID, &triggerObjectName,
		&status, &currentNodeID, &errorMessage, &startedAt, &completedAt,
		&createdAt, &updatedAt)
	if err != nil {
		return nil, fmt.Errorf("get execution: %w", err)
	}

	result := map[string]interface{}{
		"id":                execID.String(),
		"workspaceId":      wID.String(),
		"definitionId":     dID.String(),
		"triggerObjectName": triggerObjectName,
		"status":           status,
		"currentNodeId":    currentNodeID,
		"errorMessage":     errorMessage,
		"startedAt":        startedAt,
		"completedAt":      completedAt,
		"createdAt":        createdAt,
		"updatedAt":        updatedAt,
	}
	if triggerRecordID != nil {
		result["triggerRecordId"] = triggerRecordID.String()
	}

	// Fetch node states
	nodeRows, err := r.pool.Query(ctx, `
		SELECT id, node_id, node_type, status, input, output, error_message, started_at, completed_at
		FROM metadata.workflow_node_state
		WHERE execution_id = $1
		ORDER BY started_at ASC NULLS LAST
	`, id)
	if err != nil {
		return nil, fmt.Errorf("query node states: %w", err)
	}
	defer nodeRows.Close()

	var nodeStates []interface{}
	for nodeRows.Next() {
		var (
			nsID                          uuid.UUID
			nodeID, nodeType, nodeStatus  string
			input, output                 []byte
			nsError                       *string
			nsStartedAt                   *time.Time
			nsCompletedAt                 *time.Time
		)
		if err := nodeRows.Scan(&nsID, &nodeID, &nodeType, &nodeStatus,
			&input, &output, &nsError, &nsStartedAt, &nsCompletedAt); err != nil {
			return nil, fmt.Errorf("scan node state: %w", err)
		}

		ns := map[string]interface{}{
			"id":           nsID.String(),
			"nodeId":       nodeID,
			"nodeType":     nodeType,
			"status":       nodeStatus,
			"errorMessage": nsError,
			"startedAt":    nsStartedAt,
			"completedAt":  nsCompletedAt,
		}
		if input != nil {
			ns["input"] = string(input)
		}
		if output != nil {
			ns["output"] = string(output)
		}
		nodeStates = append(nodeStates, ns)
	}

	result["nodeStates"] = nodeStates

	return map[string]interface{}{
		"workflowExecution": result,
	}, nil
}

// resolveCancel cancels a running or paused execution.
func (r *ExecutionResolver) resolveCancel(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}

	idStr, _ := vars["id"].(string)
	if idStr == "" {
		return nil, fmt.Errorf("id is required")
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE metadata.workflow_execution
		SET status = 'cancelled', completed_at = now(), updated_at = now()
		WHERE id = $1 AND workspace_id = $2 AND status IN ('running', 'paused')
	`, id, wsID)
	if err != nil {
		return nil, fmt.Errorf("cancel execution: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("execution not found or not cancellable")
	}

	return map[string]interface{}{
		"workflowExecution": map[string]interface{}{
			"id":     id.String(),
			"status": "cancelled",
		},
	}, nil
}

// resolveRetry retries a failed execution by resetting the failed node and resuming.
func (r *ExecutionResolver) resolveRetry(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}

	idStr, _ := vars["id"].(string)
	if idStr == "" {
		return nil, fmt.Errorf("id is required")
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	// Verify execution is failed
	var status string
	err = r.pool.QueryRow(ctx, `
		SELECT status FROM metadata.workflow_execution
		WHERE id = $1 AND workspace_id = $2
	`, id, wsID).Scan(&status)
	if err != nil {
		return nil, fmt.Errorf("get execution status: %w", err)
	}
	if status != "failed" {
		return nil, fmt.Errorf("execution is not failed (status=%s)", status)
	}

	// Find the failed node and reset it
	var failedNodeID string
	err = r.pool.QueryRow(ctx, `
		SELECT node_id FROM metadata.workflow_node_state
		WHERE execution_id = $1 AND status = 'failed'
		ORDER BY started_at DESC
		LIMIT 1
	`, id).Scan(&failedNodeID)
	if err != nil {
		return nil, fmt.Errorf("find failed node: %w", err)
	}

	// Reset failed node to pending
	_, err = r.pool.Exec(ctx, `
		UPDATE metadata.workflow_node_state
		SET status = 'pending', error_message = NULL, completed_at = NULL
		WHERE execution_id = $1 AND node_id = $2
	`, id, failedNodeID)
	if err != nil {
		return nil, fmt.Errorf("reset failed node: %w", err)
	}

	// Set execution to paused at the failed node so ResumeExecution can pick up from there
	_, err = r.pool.Exec(ctx, `
		UPDATE metadata.workflow_execution
		SET status = 'paused', current_node_id = $2, error_message = NULL, completed_at = NULL, updated_at = now()
		WHERE id = $1
	`, id, failedNodeID)
	if err != nil {
		return nil, fmt.Errorf("set execution for retry: %w", err)
	}

	// Resume from the failed node
	go func() {
		if err := r.executor.ResumeExecution(context.Background(), id); err != nil {
			fmt.Printf("workflow retry failed for %s: %v\n", id, err)
		}
	}()

	return map[string]interface{}{
		"workflowExecution": map[string]interface{}{
			"id":     id.String(),
			"status": "running",
		},
	}, nil
}

// resolveMyTasks returns pending task assignments for the current user.
func (r *ExecutionResolver) resolveMyTasks(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("user context required")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// Build dynamic WHERE clause from optional filters
	query := `SELECT id, source_type, source_id, title, description, record_id, object_name,
	                 module_name, priority, status, due_at, created_at, completed_at
	          FROM metadata.task_assignment
	          WHERE workspace_id = $1 AND assignee_id = $2`
	args := []interface{}{wsID, userID}
	argIdx := 3

	// Default to pending if no status filter
	if statusFilter, ok := vars["status"].(string); ok && statusFilter != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, statusFilter)
		argIdx++
	} else {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, "pending")
		argIdx++
	}

	if sourceType, ok := vars["sourceType"].(string); ok && sourceType != "" {
		query += fmt.Sprintf(" AND source_type = $%d", argIdx)
		args = append(args, sourceType)
		argIdx++
	}
	if moduleName, ok := vars["moduleName"].(string); ok && moduleName != "" {
		query += fmt.Sprintf(" AND module_name = $%d", argIdx)
		args = append(args, moduleName)
		argIdx++
	}
	if priority, ok := vars["priority"].(string); ok && priority != "" {
		query += fmt.Sprintf(" AND priority = $%d", argIdx)
		args = append(args, priority)
		argIdx++
	}

	// Order by
	orderBy := "created_at DESC"
	if ob, ok := vars["orderBy"].(string); ok && ob != "" {
		// Allow safe column names only
		allowed := map[string]bool{"created_at": true, "due_at": true, "priority": true, "title": true}
		parts := strings.SplitN(ob, " ", 2)
		col := parts[0]
		dir := "ASC"
		if len(parts) > 1 && strings.ToUpper(parts[1]) == "DESC" {
			dir = "DESC"
		}
		if allowed[col] {
			orderBy = col + " " + dir
		}
	}
	query += " ORDER BY " + orderBy
	query += " LIMIT 200"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query my tasks: %w", err)
	}
	defer rows.Close()

	var edges []interface{}
	for rows.Next() {
		var (
			id                                     uuid.UUID
			sourceType, title, status               string
			sourceID, recordID                      *uuid.UUID
			description, objectName, moduleName     *string
			priority                                *string
			dueAt, completedAt                      *time.Time
			createdAt                               time.Time
		)
		if err := rows.Scan(&id, &sourceType, &sourceID, &title, &description,
			&recordID, &objectName, &moduleName, &priority, &status,
			&dueAt, &createdAt, &completedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}

		node := map[string]interface{}{
			"id":          id.String(),
			"sourceType":  sourceType,
			"title":       title,
			"description": description,
			"objectName":  objectName,
			"moduleName":  moduleName,
			"priority":    priority,
			"status":      status,
			"dueAt":       dueAt,
			"createdAt":   createdAt,
			"completedAt": completedAt,
		}
		if sourceID != nil {
			node["sourceId"] = sourceID.String()
		}
		if recordID != nil {
			node["recordId"] = recordID.String()
		}
		edges = append(edges, map[string]interface{}{"node": node})
	}

	count := len(edges)
	return map[string]interface{}{
		"myTasks": map[string]interface{}{
			"totalCount": count,
			"edges":      edges,
		},
	}, nil
}

// resolveMyTasksCount returns aggregated counts of pending tasks for the current user.
func (r *ExecutionResolver) resolveMyTasksCount(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("user context required")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	var total, approvals, tasks, overdue int
	err = r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE source_type = 'workflow_approval') AS approvals,
			COUNT(*) FILTER (WHERE source_type = 'workflow_task') AS tasks,
			COUNT(*) FILTER (WHERE due_at < now()) AS overdue
		FROM metadata.task_assignment
		WHERE workspace_id = $1 AND assignee_id = $2 AND status = 'pending'
	`, wsID, userID).Scan(&total, &approvals, &tasks, &overdue)
	if err != nil {
		return nil, fmt.Errorf("count my tasks: %w", err)
	}

	return map[string]interface{}{
		"myTasksCount": map[string]interface{}{
			"total":     total,
			"approvals": approvals,
			"tasks":     tasks,
			"overdue":   overdue,
		},
	}, nil
}

// resolveDismissTask dismisses a task assignment for the current user.
func (r *ExecutionResolver) resolveDismissTask(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("user context required")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	taskIDStr, _ := vars["taskId"].(string)
	if taskIDStr == "" {
		return nil, fmt.Errorf("taskId is required")
	}
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid taskId: %w", err)
	}

	// Dismiss and return the updated task
	var (
		id                                     uuid.UUID
		sourceType, title, status               string
		sourceID, recordID                      *uuid.UUID
		description, objectName, moduleName     *string
		priority                                *string
		dueAt, completedAt                      *time.Time
		createdAt                               time.Time
	)
	err = r.pool.QueryRow(ctx, `
		UPDATE metadata.task_assignment
		SET status = 'dismissed', completed_at = now()
		WHERE id = $1 AND workspace_id = $2 AND assignee_id = $3
		RETURNING id, source_type, source_id, title, description, record_id, object_name,
		          module_name, priority, status, due_at, created_at, completed_at
	`, taskID, wsID, userID).Scan(&id, &sourceType, &sourceID, &title, &description,
		&recordID, &objectName, &moduleName, &priority, &status,
		&dueAt, &createdAt, &completedAt)
	if err != nil {
		return nil, fmt.Errorf("dismiss task: %w", err)
	}

	node := map[string]interface{}{
		"id":          id.String(),
		"sourceType":  sourceType,
		"title":       title,
		"description": description,
		"objectName":  objectName,
		"moduleName":  moduleName,
		"priority":    priority,
		"status":      status,
		"dueAt":       dueAt,
		"createdAt":   createdAt,
		"completedAt": completedAt,
	}
	if sourceID != nil {
		node["sourceId"] = sourceID.String()
	}
	if recordID != nil {
		node["recordId"] = recordID.String()
	}

	return map[string]interface{}{
		"dismissTask": node,
	}, nil
}

// resolveCompleteHumanTask handles approve/reject/complete/request_info actions on a human task.
func (r *ExecutionResolver) resolveCompleteHumanTask(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("user context required")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// Parse input
	input, _ := vars["input"].(map[string]interface{})
	if input == nil {
		input = vars // fallback: fields at top level
	}
	taskIDStr, _ := input["taskId"].(string)
	if taskIDStr == "" {
		return nil, fmt.Errorf("taskId is required")
	}
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid taskId: %w", err)
	}
	action, _ := input["action"].(string)
	if action == "" {
		return nil, fmt.Errorf("action is required")
	}
	comment, _ := input["comment"].(string)
	data, _ := input["data"].(map[string]interface{})

	// Validate action
	validActions := map[string]bool{"approve": true, "reject": true, "complete": true, "request_info": true}
	if !validActions[action] {
		return nil, fmt.Errorf("invalid action: %s (must be approve, reject, complete, or request_info)", action)
	}

	// Step 1: Load the human task
	var (
		htID, htExecID                    uuid.UUID
		htAssigneeID                      uuid.UUID
		htTaskType, htTitle, htStatus     string
		htDescription                     *string
		htRecordID                        *uuid.UUID
		htObjectName                      *string
		htTimeoutAt, htCompletedAt        *time.Time
		htCreatedAt                       time.Time
	)
	err = r.pool.QueryRow(ctx, `
		SELECT id, execution_id, task_type, title, description, assignee_id, record_id,
		       object_name, status, timeout_at, created_at, completed_at
		FROM metadata.workflow_human_task
		WHERE id = $1 AND workspace_id = $2
	`, taskID, wsID).Scan(&htID, &htExecID, &htTaskType, &htTitle, &htDescription,
		&htAssigneeID, &htRecordID, &htObjectName, &htStatus,
		&htTimeoutAt, &htCreatedAt, &htCompletedAt)
	if err != nil {
		return nil, fmt.Errorf("load human task: %w", err)
	}

	// Step 2: Validate assignee matches current user
	if htAssigneeID != userID {
		return nil, fmt.Errorf("you are not the assignee of this task")
	}

	// Check task is still pending
	if htStatus != "pending" {
		return nil, fmt.Errorf("task is already %s", htStatus)
	}

	// Step 3: Determine new status based on action
	var newStatus string
	switch action {
	case "approve":
		newStatus = "approved"
	case "reject":
		newStatus = "rejected"
	case "complete":
		newStatus = "completed"
	case "request_info":
		newStatus = "pending" // stays pending, but we record the request
	}

	// Build decision JSONB
	decision := map[string]interface{}{
		"action":    action,
		"comment":   comment,
		"userId":    userID.String(),
		"timestamp": time.Now().UTC(),
	}
	if data != nil {
		decision["data"] = data
	}
	decisionJSON, err := json.Marshal(decision)
	if err != nil {
		return nil, fmt.Errorf("marshal decision: %w", err)
	}

	// Step 3: Update human task
	if action == "request_info" {
		// For request_info, update decision but keep status pending
		_, err = r.pool.Exec(ctx, `
			UPDATE metadata.workflow_human_task
			SET decision = $2
			WHERE id = $1
		`, htID, decisionJSON)
	} else {
		_, err = r.pool.Exec(ctx, `
			UPDATE metadata.workflow_human_task
			SET status = $2, decision = $3, completed_at = now()
			WHERE id = $1
		`, htID, newStatus, decisionJSON)
	}
	if err != nil {
		return nil, fmt.Errorf("update human task: %w", err)
	}

	// Step 4: Update corresponding task_assignment
	if action != "request_info" {
		_, err = r.pool.Exec(ctx, `
			UPDATE metadata.task_assignment
			SET status = 'completed', completed_at = now()
			WHERE source_id = $1 AND workspace_id = $2
		`, htID, wsID)
		if err != nil {
			return nil, fmt.Errorf("update task assignment: %w", err)
		}
	}

	// Step 5/6: Handle workflow continuation based on action
	switch action {
	case "approve", "complete":
		// Resume workflow execution
		go func() {
			if err := r.executor.ResumeExecution(context.Background(), htExecID); err != nil {
				fmt.Printf("workflow resume after %s failed for execution %s: %v\n", action, htExecID, err)
			}
		}()

	case "reject":
		// Check if the approval node has a rejection branch before failing
		hasRejectionBranch := false
		var defID uuid.UUID
		var defJSON []byte
		err = r.pool.QueryRow(ctx, `
			SELECT we.definition_id, wd.definition
			FROM metadata.workflow_execution we
			JOIN metadata.workflow_definition wd ON we.definition_id = wd.id
			WHERE we.id = $1
		`, htExecID).Scan(&defID, &defJSON)
		if err == nil {
			dag, parseErr := workflow.ParseDAG(defJSON)
			if parseErr == nil {
				// Find the human node and check for labeled outgoing edges
				var humanNodeID string
				r.pool.QueryRow(ctx, `
					SELECT node_id FROM metadata.workflow_human_task WHERE id = $1
				`, htID).Scan(&humanNodeID)

				if humanNodeID != "" {
					nextNodes := dag.NextNodes(humanNodeID)
					if len(nextNodes) > 1 && dag.EdgeLabels[humanNodeID] != nil {
						// Check if there's a "false" or "rejected" labeled edge
						for _, target := range nextNodes {
							label := dag.EdgeLabels[humanNodeID][target]
							if label == "false" || label == "rejected" || label == "reject" {
								hasRejectionBranch = true
								break
							}
						}
					}
				}
			}
		}

		if hasRejectionBranch {
			// Resume execution — the executor will follow the rejection branch
			go func() {
				if err := r.executor.ResumeExecution(context.Background(), htExecID); err != nil {
					fmt.Printf("workflow resume after rejection failed for execution %s: %v\n", htExecID, err)
				}
			}()
		} else {
			// No rejection branch — fail the workflow execution (backward compatible)
			rejectMsg := "Rejected"
			if comment != "" {
				rejectMsg = "Rejected: " + comment
			}
			_, err = r.pool.Exec(ctx, `
				UPDATE metadata.workflow_execution
				SET status = 'failed', error_message = $2, completed_at = now(), updated_at = now()
				WHERE id = $1
			`, htExecID, rejectMsg)
			if err != nil {
				return nil, fmt.Errorf("fail execution on reject: %w", err)
			}
		}

	case "request_info":
		// Insert a new task_assignment for information request
		// Try to get the record creator from the execution's trigger record
		newTaskID := uuid.New()
		_, err = r.pool.Exec(ctx, `
			INSERT INTO metadata.task_assignment (id, workspace_id, source_type, source_id, assignee_id,
				title, description, record_id, object_name, priority, status, created_at)
			VALUES ($1, $2, 'workflow_task', $3, $4,
				$5, $6, $7, $8, 'normal', 'pending', now())
		`, newTaskID, wsID, htID, htAssigneeID,
			"Information requested: "+htTitle, "Additional information requested: "+comment,
			htRecordID, htObjectName)
		if err != nil {
			return nil, fmt.Errorf("create info request task: %w", err)
		}
	}

	// Build response
	result := map[string]interface{}{
		"id":          htID.String(),
		"executionId": htExecID.String(),
		"taskType":    htTaskType,
		"title":       htTitle,
		"description": htDescription,
		"assigneeId":  htAssigneeID.String(),
		"status":      newStatus,
		"decision":    decision,
		"timeoutAt":   htTimeoutAt,
		"createdAt":   htCreatedAt,
	}
	if action != "request_info" {
		result["completedAt"] = time.Now().UTC()
	}
	if htRecordID != nil {
		result["recordId"] = htRecordID.String()
	}
	if htObjectName != nil {
		result["objectName"] = *htObjectName
	}

	return map[string]interface{}{
		"completeHumanTask": result,
	}, nil
}

// resolveRecordApprovals returns human tasks associated with a specific record.
func (r *ExecutionResolver) resolveRecordApprovals(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}

	recordIDStr, _ := vars["recordId"].(string)
	if recordIDStr == "" {
		return nil, fmt.Errorf("recordId is required")
	}
	recordID, err := uuid.Parse(recordIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid recordId: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, task_type, title, description, assignee_id, status, decision,
		       timeout_at, created_at, completed_at
		FROM metadata.workflow_human_task
		WHERE record_id = $1 AND workspace_id = $2
		ORDER BY created_at DESC
	`, recordID, wsID)
	if err != nil {
		return nil, fmt.Errorf("query record approvals: %w", err)
	}
	defer rows.Close()

	var approvals []interface{}
	for rows.Next() {
		var (
			id, assigneeID                   uuid.UUID
			taskType, title, status          string
			description                      *string
			decisionJSON                     []byte
			timeoutAt, completedAt           *time.Time
			createdAt                        time.Time
		)
		if err := rows.Scan(&id, &taskType, &title, &description, &assigneeID,
			&status, &decisionJSON, &timeoutAt, &createdAt, &completedAt); err != nil {
			return nil, fmt.Errorf("scan approval: %w", err)
		}

		node := map[string]interface{}{
			"id":          id.String(),
			"taskType":    taskType,
			"title":       title,
			"description": description,
			"assigneeId":  assigneeID.String(),
			"status":      status,
			"timeoutAt":   timeoutAt,
			"createdAt":   createdAt,
			"completedAt": completedAt,
		}
		if decisionJSON != nil {
			var dec map[string]interface{}
			if json.Unmarshal(decisionJSON, &dec) == nil {
				node["decision"] = dec
			}
		}
		approvals = append(approvals, node)
	}

	return map[string]interface{}{
		"recordApprovals": approvals,
	}, nil
}

// ─── Dashboard Metrics ─────────────────────────────────────────

// resolveDashboardMetrics returns workspace-level metrics for the dashboard.
func (r *ExecutionResolver) resolveDashboardMetrics(ctx context.Context) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("user context required")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// Active workflow count
	var activeWF int
	r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM metadata.workflow_definition WHERE workspace_id = $1 AND status = 'active'", wsID).Scan(&activeWF)

	// Pending task count (for current user)
	var pendingTasks int
	r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM metadata.task_assignment WHERE workspace_id = $1 AND assignee_id = $2 AND status = 'pending'", wsID, userID).Scan(&pendingTasks)

	// Pending approval count
	var pendingApprovals int
	r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM metadata.task_assignment WHERE workspace_id = $1 AND assignee_id = $2 AND status = 'pending' AND source_type = 'workflow_approval'", wsID, userID).Scan(&pendingApprovals)

	// Overdue count
	var overdueCount int
	r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM metadata.task_assignment WHERE workspace_id = $1 AND assignee_id = $2 AND status = 'pending' AND due_at IS NOT NULL AND due_at < now()", wsID, userID).Scan(&overdueCount)

	// Running workflow executions
	var runningExec int
	r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM metadata.workflow_execution WHERE workspace_id = $1 AND status IN ('running', 'paused')", wsID).Scan(&runningExec)

	// Failed workflow executions (last 24h)
	var failedExec int
	r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM metadata.workflow_execution WHERE workspace_id = $1 AND status = 'failed' AND updated_at > now() - interval '24 hours'", wsID).Scan(&failedExec)

	return map[string]interface{}{
		"dashboardMetrics": map[string]interface{}{
			"activeWorkflows":   activeWF,
			"pendingTasks":      pendingTasks,
			"pendingApprovals":  pendingApprovals,
			"overdueItems":      overdueCount,
			"runningExecutions": runningExec,
			"failedExecutions":  failedExec,
		},
	}, nil
}

// ─── Notification Resolvers ────────────────────────────────────

// resolveMyNotifications returns recent notifications for the current user.
func (r *ExecutionResolver) resolveMyNotifications(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("user context required")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	limit := 20
	if l, ok := vars["limit"].(float64); ok && l > 0 {
		limit = int(l)
	}

	notifs, err := r.notifSvc.ListForUser(ctx, wsID, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}

	var items []interface{}
	for _, n := range notifs {
		items = append(items, map[string]interface{}{
			"id":        n.ID.String(),
			"type":      n.Type,
			"title":     n.Title,
			"body":      n.Body,
			"link":      n.Link,
			"isRead":    n.IsRead,
			"createdAt": n.CreatedAt,
		})
	}

	return map[string]interface{}{
		"myNotifications": items,
	}, nil
}

// resolveNotificationCount returns unread notification count.
func (r *ExecutionResolver) resolveNotificationCount(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("user context required")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	count, err := r.notifSvc.CountUnread(ctx, wsID, userID)
	if err != nil {
		return nil, fmt.Errorf("count unread: %w", err)
	}

	return map[string]interface{}{
		"notificationCount": map[string]interface{}{
			"unread": count,
		},
	}, nil
}

// resolveMarkNotificationRead marks a notification as read.
func (r *ExecutionResolver) resolveMarkNotificationRead(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("user context required")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	idStr, _ := vars["id"].(string)
	if idStr == "" {
		return nil, fmt.Errorf("id is required")
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	if err := r.notifSvc.MarkRead(ctx, id, userID); err != nil {
		return nil, fmt.Errorf("mark read: %w", err)
	}

	return map[string]interface{}{
		"markNotificationRead": map[string]interface{}{
			"id":     id.String(),
			"isRead": true,
		},
	}, nil
}

// resolveMarkAllNotificationsRead marks all notifications as read for the user.
func (r *ExecutionResolver) resolveMarkAllNotificationsRead(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("user context required")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	if err := r.notifSvc.MarkAllRead(ctx, wsID, userID); err != nil {
		return nil, fmt.Errorf("mark all read: %w", err)
	}

	return map[string]interface{}{
		"markAllNotificationsRead": map[string]interface{}{
			"success": true,
		},
	}, nil
}

// ─── Audit Log ────────────────────────────────────────────────

// resolveAuditLog returns paginated audit entries. Restricted to admin/manager role.
func (r *ExecutionResolver) resolveAuditLog(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	if r.auditSvc == nil {
		return nil, fmt.Errorf("audit service not available")
	}

	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspace context required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID: %w", err)
	}

	// Restrict to admin/manager role (empty role = backward compat = allow)
	role := auth.RoleFromCtx(ctx)
	if role != "admin" && role != "manager" && role != "" {
		return nil, fmt.Errorf("permission denied: audit log is restricted to admins")
	}

	// Parse pagination
	limit := 50
	offset := 0
	if l, ok := vars["limit"].(float64); ok && l > 0 {
		limit = int(l)
	}
	if o, ok := vars["offset"].(float64); ok && o >= 0 {
		offset = int(o)
	}

	// Parse filters
	filters := make(map[string]interface{})
	if f, ok := vars["filter"].(map[string]interface{}); ok {
		filters = f
	}
	if at, ok := vars["actionType"].(string); ok && at != "" {
		filters["actionType"] = at
	}
	if tt, ok := vars["targetType"].(string); ok && tt != "" {
		filters["targetType"] = tt
	}

	entries, total, err := r.auditSvc.Query(ctx, wsID, filters, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query audit log: %w", err)
	}

	var edges []interface{}
	for _, e := range entries {
		node := map[string]interface{}{
			"id":         e.ID.String(),
			"actorId":    e.ActorID.String(),
			"actorName":  e.ActorName,
			"actionType": e.ActionType,
			"targetType": e.TargetType,
			"targetId":   e.TargetID.String(),
			"targetName": e.TargetName,
			"changes":    e.Changes,
			"createdAt":  e.CreatedAt,
		}
		edges = append(edges, map[string]interface{}{"node": node})
	}

	return map[string]interface{}{
		"auditLog": map[string]interface{}{
			"totalCount": total,
			"edges":      edges,
		},
	}, nil
}
