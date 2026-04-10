package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// jsonMarshal is a package-level helper used by context.go and actions.go.
func jsonMarshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

// ActionHandler executes a single workflow action node.
type ActionHandler interface {
	Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error)
}

// ActionRegistry maps node types to their handlers.
type ActionRegistry struct {
	handlers map[string]ActionHandler
}

// NewActionRegistry creates a registry with built-in BPMS actions.
// channelsGatewayURL is optional — when set, sendEmail routes through the
// channels gateway instead of falling back to in-app notifications.
func NewActionRegistry(pool *pgxpool.Pool, channelsGatewayURL string) *ActionRegistry {
	r := &ActionRegistry{
		handlers: make(map[string]ActionHandler),
	}
	r.Register("createRecord", &CreateRecordAction{pool: pool})
	r.Register("updateRecord", &UpdateRecordAction{pool: pool})
	r.Register("deleteRecord", &DeleteRecordAction{pool: pool})
	var emailHandler ActionHandler
	if channelsGatewayURL != "" {
		emailHandler = &SendChannelAction{gatewayURL: channelsGatewayURL}
		r.Register("sendChannel", emailHandler)
	} else {
		emailHandler = &NotifyAction{pool: pool} // in-app fallback when gateway absent
	}
	for _, name := range []string{"sendEmail", "email.reply", "email.replyAll", "email.forward", "email.sendTemplate"} {
		r.Register(name, emailHandler)
	}
	r.Register("sendNotification", &NotifyAction{pool: pool})
	r.Register("createTask", &CreateTaskAction{pool: pool})
	r.Register("addNote", &CreateRecordAction{pool: pool})
	r.Register("assignOwner", &UpdateRecordAction{pool: pool})
	// DuraDX infrastructure nodes
	r.Register("activity", &PassthroughAction{name: "activity"})
	r.Register("httpCall", &HttpCallAction{})
	r.Register("transform", &TransformAction{})
	r.Register("validate", &ValidateAction{})
	r.Register("notify", &NotifyAction{pool: pool})
	r.Register("signal", &SignalAction{pool: pool})
	r.Register("compensation", &CompensationAction{pool: pool})
	r.Register("childWorkflow", &ChildWorkflowAction{pool: pool})
	r.Register("loop", &PassthroughAction{name: "loop"})
	return r
}

// Register adds a custom action handler.
func (r *ActionRegistry) Register(nodeType string, handler ActionHandler) {
	r.handlers[nodeType] = handler
}

// Get returns the handler for a node type, or nil if not found.
func (r *ActionRegistry) Get(nodeType string) ActionHandler {
	return r.handlers[nodeType]
}

// --- Built-in action implementations ---

// CreateRecordAction creates a new record in a target object.
type CreateRecordAction struct {
	pool *pgxpool.Pool
}

func (a *CreateRecordAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	objectName, _ := config["objectName"].(string)
	if objectName == "" {
		// Fall back to targetObject for backwards compat
		objectName, _ = config["targetObject"].(string)
	}
	if objectName == "" {
		return nil, fmt.Errorf("createRecord: objectName is required")
	}

	schema, err := getWorkspaceSchema(ctx, a.pool, wfCtx)
	if err != nil {
		return nil, err
	}

	// Build field values from config["fields"] or config["data"]
	fields := extractFields(config)

	// Build INSERT
	if len(fields) == 0 {
		return nil, fmt.Errorf("createRecord: no fields specified")
	}

	id := uuid.New()
	cols := []string{"id"}
	vals := []interface{}{id}
	placeholders := []string{"$1"}
	idx := 2

	for col, val := range fields {
		cols = append(cols, camelToSnake(col))
		vals = append(vals, val)
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx))
		idx++
	}

	tableName := camelToSnake(objectName)
	sql := fmt.Sprintf("INSERT INTO %s.%s (%s) VALUES (%s)",
		schema, tableName,
		joinStrings(cols, ", "),
		joinStrings(placeholders, ", "),
	)

	_, err = a.pool.Exec(ctx, sql, vals...)
	if err != nil {
		return nil, fmt.Errorf("createRecord %s: %w", objectName, err)
	}

	return map[string]interface{}{"id": id.String(), "objectName": objectName}, nil
}

// UpdateRecordAction updates fields on a record.
type UpdateRecordAction struct {
	pool *pgxpool.Pool
}

func (a *UpdateRecordAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	// Determine target record
	target, _ := config["target"].(string)
	var recordID string
	switch target {
	case "specific_record":
		recordID, _ = config["recordId"].(string)
	default: // "trigger_record" or empty
		if v, ok := wfCtx.Record["id"]; ok {
			recordID = toString(v)
		}
	}
	if recordID == "" {
		return nil, fmt.Errorf("updateRecord: no target record ID")
	}

	objectName, _ := config["objectName"].(string)
	if objectName == "" {
		objectName = toString(wfCtx.Record["__objectName"])
	}
	if objectName == "" {
		return nil, fmt.Errorf("updateRecord: objectName is required")
	}

	schema, err := getWorkspaceSchema(ctx, a.pool, wfCtx)
	if err != nil {
		return nil, err
	}

	fields := extractFields(config)
	if len(fields) == 0 {
		return nil, fmt.Errorf("updateRecord: no fields specified")
	}

	sets := make([]string, 0, len(fields))
	vals := make([]interface{}, 0, len(fields)+1)
	idx := 1
	for col, val := range fields {
		sets = append(sets, fmt.Sprintf("%s = $%d", camelToSnake(col), idx))
		vals = append(vals, val)
		idx++
	}
	vals = append(vals, recordID)

	tableName := camelToSnake(objectName)
	sql := fmt.Sprintf("UPDATE %s.%s SET %s, updated_at = now() WHERE id = $%d",
		schema, tableName,
		joinStrings(sets, ", "),
		idx,
	)

	_, err = a.pool.Exec(ctx, sql, vals...)
	if err != nil {
		return nil, fmt.Errorf("updateRecord %s: %w", objectName, err)
	}

	return map[string]interface{}{"recordId": recordID, "objectName": objectName}, nil
}

// DeleteRecordAction soft-deletes a record.
type DeleteRecordAction struct {
	pool *pgxpool.Pool
}

func (a *DeleteRecordAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	target, _ := config["target"].(string)
	var recordID string
	switch target {
	case "specific_record":
		recordID, _ = config["recordId"].(string)
	default:
		if v, ok := wfCtx.Record["id"]; ok {
			recordID = toString(v)
		}
	}
	if recordID == "" {
		return nil, fmt.Errorf("deleteRecord: no target record ID")
	}

	objectName, _ := config["objectName"].(string)
	if objectName == "" {
		objectName = toString(wfCtx.Record["__objectName"])
	}

	schema, err := getWorkspaceSchema(ctx, a.pool, wfCtx)
	if err != nil {
		return nil, err
	}

	tableName := camelToSnake(objectName)
	sql := fmt.Sprintf("UPDATE %s.%s SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL",
		schema, tableName)

	_, err = a.pool.Exec(ctx, sql, recordID)
	if err != nil {
		return nil, fmt.Errorf("deleteRecord %s: %w", objectName, err)
	}

	return map[string]interface{}{"recordId": recordID, "deleted": true}, nil
}

// StubAction is a placeholder for unimplemented actions (e.g., sendEmail).
type StubAction struct {
	name string
}

func (a *StubAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	log.Printf("workflow: stub action %s executed (not implemented)", a.name)
	return map[string]interface{}{"stub": true, "action": a.name}, nil
}

// CreateTaskAction creates a task_assignment (inbox task) instead of a CRM record.
type CreateTaskAction struct {
	pool *pgxpool.Pool
}

func (a *CreateTaskAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	title, _ := config["title"].(string)
	if title == "" {
		title = "New Task"
	}

	wsID, _ := wfCtx.Variables["__workspaceId"].(string)
	if wsID == "" {
		return nil, fmt.Errorf("createTask: workspace ID not found")
	}

	objectName := toString(wfCtx.Record["__objectName"])
	recordID := toString(wfCtx.Record["id"])

	// Determine assignee
	assignTo, _ := config["assignTo"].(string)
	var assigneeID string
	switch assignTo {
	case "specific_user":
		assigneeID, _ = config["userId"].(string)
	case "record_owner":
		assigneeID = toString(wfCtx.Record["owner_id"])
	default: // "creator" or empty
		assigneeID = toString(wfCtx.Record["created_by"])
		if assigneeID == "" {
			assigneeID, _ = wfCtx.Variables["__userId"].(string)
		}
	}
	if assigneeID == "" {
		assigneeID = wsID // fallback
	}

	body, _ := config["description"].(string)
	priority, _ := config["priority"].(string)
	if priority == "" {
		priority = "normal"
	}

	moduleName := toString(wfCtx.Variables["__moduleName"])

	id := uuid.New()

	dueInDays, _ := config["dueInDays"].(float64)

	var err error
	if dueInDays > 0 {
		_, err = a.pool.Exec(ctx,
			`INSERT INTO metadata.task_assignment
			 (id, workspace_id, assignee_id, source_type, source_id, title, description, body, record_id, object_name, module_name, priority, status, due_at)
			 VALUES ($1, $2, $3, 'workflow_task', $4, $5, $6, $7, $8, $9, $10, $11, 'pending', now() + make_interval(days => $12))`,
			id, wsID, assigneeID, id, title, body, body, recordID, objectName, moduleName, priority, int(dueInDays),
		)
	} else {
		_, err = a.pool.Exec(ctx,
			`INSERT INTO metadata.task_assignment
			 (id, workspace_id, assignee_id, source_type, source_id, title, description, body, record_id, object_name, module_name, priority, status)
			 VALUES ($1, $2, $3, 'workflow_task', $4, $5, $6, $7, $8, $9, $10, $11, 'pending')`,
			id, wsID, assigneeID, id, title, body, body, recordID, objectName, moduleName, priority,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("createTask: %w", err)
	}

	return map[string]interface{}{"id": id.String(), "title": title, "assigneeId": assigneeID}, nil
}

// PassthroughAction completes immediately, passing input config as output.
type PassthroughAction struct {
	name string
}

func (a *PassthroughAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	return map[string]interface{}{"passthrough": true, "type": a.name}, nil
}

// HttpCallAction makes an HTTP request.
type HttpCallAction struct{}

func (a *HttpCallAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	url, _ := config["url"].(string)
	method, _ := config["method"].(string)
	if method == "" {
		method = "GET"
	}
	if url == "" {
		return nil, fmt.Errorf("httpCall: url is required")
	}

	// Build request body if provided
	var bodyReader io.Reader
	if bodyStr, ok := config["body"].(string); ok && bodyStr != "" {
		bodyReader = strings.NewReader(bodyStr)
	} else if bodyMap, ok := config["body"].(map[string]interface{}); ok {
		bodyJSON, _ := json.Marshal(bodyMap)
		bodyReader = strings.NewReader(string(bodyJSON))
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("httpCall: %w", err)
	}

	// Add headers from config
	if headers, ok := config["headers"].(map[string]interface{}); ok {
		for k, v := range headers {
			req.Header.Set(k, fmt.Sprint(v))
		}
	}

	// Default content-type for POST/PUT/PATCH with body
	if bodyReader != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{Timeout: 30 * 1e9} // 30 seconds
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("httpCall: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1MB limit

	return map[string]interface{}{
		"statusCode": resp.StatusCode,
		"body":       string(body),
	}, nil
}

// TransformAction maps/transforms data using field mappings.
type TransformAction struct{}

func (a *TransformAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	// Config: { "mappings": { "targetField": "{{record.sourceField}}", ... } }
	mappings, _ := config["mappings"].(map[string]interface{})
	if mappings == nil {
		mappings, _ = config["fields"].(map[string]interface{})
	}

	result := make(map[string]interface{})
	for key, val := range mappings {
		if strVal, ok := val.(string); ok {
			result[key] = wfCtx.ResolveTemplate(strVal)
		} else {
			result[key] = val
		}
	}

	// Store in context variables for downstream access
	wfCtx.Variables["__transform_result"] = result

	return result, nil
}

// ValidateAction checks conditions and fails if any are not met.
type ValidateAction struct{}

func (a *ValidateAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	// Config: { "rules": [{"field": "amount", "operator": "gt", "value": "0"}] }
	rules, ok := config["rules"].([]interface{})
	if !ok {
		// Single rule — wrap config itself
		if config["field"] != nil {
			rules = []interface{}{config}
		}
	}

	var errors []string
	for _, rule := range rules {
		ruleMap, ok := rule.(map[string]interface{})
		if !ok {
			continue
		}

		if !EvalCondition(ruleMap, wfCtx) {
			field, _ := ruleMap["field"].(string)
			operator, _ := ruleMap["operator"].(string)
			value, _ := ruleMap["value"].(string)
			errors = append(errors, fmt.Sprintf("validation failed: %s %s %s", field, operator, value))
		}
	}

	if len(errors) > 0 {
		return nil, fmt.Errorf(joinStrings(errors, "; "))
	}

	return map[string]interface{}{"valid": true}, nil
}

// SendChannelAction sends a message through the channels-gateway.
type SendChannelAction struct {
	gatewayURL string
}

func (a *SendChannelAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	if a.gatewayURL == "" {
		return nil, fmt.Errorf("sendChannel: channels gateway not configured (set CHANNELS_GATEWAY_URL)")
	}

	channelType, _ := config["channelType"].(string)
	if channelType == "" {
		channelType, _ = config["channel"].(string)
	}
	if channelType == "" {
		return nil, fmt.Errorf("sendChannel: channelType is required")
	}

	recipient, _ := config["recipient"].(string)
	if recipient == "" {
		return nil, fmt.Errorf("sendChannel: recipient is required")
	}

	message, _ := config["message"].(string)
	if message == "" {
		message = "Notification from workflow"
	}

	subject, _ := config["subject"].(string)

	wsID, _ := wfCtx.Variables["__workspaceId"].(string)

	payload := map[string]interface{}{
		"channel_type": channelType,
		"tenant_id":    wsID,
		"message": map[string]interface{}{
			"content":   message,
			"recipient": recipient,
			"subject":   subject,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("sendChannel: marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", a.gatewayURL+"/internal/send", strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("sendChannel: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * 1e9}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sendChannel: gateway request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sendChannel: gateway returned %d: %s", resp.StatusCode, string(respBody))
	}

	log.Printf("workflow executor: sendChannel %s to %s via gateway", channelType, recipient)
	return map[string]interface{}{
		"channel":   channelType,
		"recipient": recipient,
		"status":    "sent",
	}, nil
}

// --- Helpers ---

func extractFields(config map[string]interface{}) map[string]interface{} {
	if fields, ok := config["fields"].(map[string]interface{}); ok {
		return fields
	}
	if data, ok := config["data"].(map[string]interface{}); ok {
		return data
	}
	return nil
}

func getWorkspaceSchema(ctx context.Context, pool *pgxpool.Pool, wfCtx *ExecutionContext) (string, error) {
	// Try to get workspace schema from context variables
	if schema, ok := wfCtx.Variables["__schema"].(string); ok && schema != "" {
		return schema, nil
	}

	wsID, ok := wfCtx.Variables["__workspaceId"].(string)
	if !ok || wsID == "" {
		return "", fmt.Errorf("workspace ID not found in context")
	}

	var schema string
	err := pool.QueryRow(ctx,
		"SELECT database_schema FROM core.workspace WHERE id = $1", wsID,
	).Scan(&schema)
	if err != nil {
		return "", fmt.Errorf("lookup workspace schema: %w", err)
	}

	wfCtx.Variables["__schema"] = schema
	return schema, nil
}

func joinStrings(ss []string, sep string) string {
	if len(ss) == 0 {
		return ""
	}
	result := ss[0]
	for _, s := range ss[1:] {
		result += sep + s
	}
	return result
}

// NotifyAction creates an in-app notification via the notification table.
type NotifyAction struct {
	pool *pgxpool.Pool
}

func (a *NotifyAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	wsID, _ := wfCtx.Variables["__workspaceId"].(string)
	if wsID == "" {
		return nil, fmt.Errorf("notify: workspace ID not found")
	}

	message, _ := config["message"].(string)
	if message == "" {
		message = "Notification from workflow"
	}

	// Determine recipient
	target, _ := config["target"].(string)
	var recipientID string
	switch target {
	case "record_owner":
		recipientID = toString(wfCtx.Record["owner_id"])
	case "creator":
		recipientID = toString(wfCtx.Record["created_by"])
	case "specific_user":
		recipientID, _ = config["userId"].(string)
	default:
		recipientID, _ = wfCtx.Variables["__userId"].(string)
	}
	if recipientID == "" {
		recipientID = wsID // fallback
	}

	objectName := toString(wfCtx.Record["__objectName"])
	recordID := toString(wfCtx.Record["id"])
	link := ""
	if objectName != "" && recordID != "" {
		link = fmt.Sprintf("/object/%s/%s", objectName, recordID)
	}

	id := uuid.New()
	_, err := a.pool.Exec(ctx, `
		INSERT INTO metadata.notification (id, workspace_id, recipient_id, type, title, body, link)
		VALUES ($1, $2, $3, 'workflow_notification', $4, $5, $6)
	`, id, wsID, recipientID, message, message, link)
	if err != nil {
		return nil, fmt.Errorf("notify: %w", err)
	}

	return map[string]interface{}{"id": id.String(), "recipient": recipientID, "message": message}, nil
}

// ChildWorkflowAction triggers another workflow definition by name.
type ChildWorkflowAction struct {
	pool *pgxpool.Pool
}

func (a *ChildWorkflowAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	workflowName, _ := config["workflowName"].(string)
	workflowID, _ := config["workflowId"].(string)
	wsID, _ := wfCtx.Variables["__workspaceId"].(string)
	if wsID == "" {
		return nil, fmt.Errorf("childWorkflow: workspace ID not found")
	}

	// Find the child workflow by name or ID
	var childDefID string
	if workflowID != "" {
		childDefID = workflowID
	} else if workflowName != "" {
		err := a.pool.QueryRow(ctx, `
			SELECT id FROM metadata.workflow_definition
			WHERE workspace_id = $1 AND name = $2 AND status = 'active'
			LIMIT 1
		`, wsID, workflowName).Scan(&childDefID)
		if err != nil {
			return nil, fmt.Errorf("childWorkflow: workflow '%s' not found: %w", workflowName, err)
		}
	} else {
		return nil, fmt.Errorf("childWorkflow: workflowName or workflowId required")
	}

	// Create a child execution record
	childExecID := uuid.New()
	recordID := toString(wfCtx.Record["id"])
	objectName := toString(wfCtx.Record["__objectName"])
	ctxJSON, _ := json.Marshal(wfCtx)

	_, err := a.pool.Exec(ctx, `
		INSERT INTO metadata.workflow_execution
			(id, workspace_id, definition_id, trigger_record_id, trigger_object_name, status, context, started_at)
		VALUES ($1, $2, $3, $4, $5, 'running', $6, now())
	`, childExecID, wsID, childDefID, recordID, objectName, ctxJSON)
	if err != nil {
		return nil, fmt.Errorf("childWorkflow: create execution: %w", err)
	}

	log.Printf("workflow executor: childWorkflow started execution %s for definition %s", childExecID, childDefID)

	return map[string]interface{}{
		"childExecutionId": childExecID.String(),
		"childWorkflowId":  childDefID,
		"status":           "started",
	}, nil
}

// SignalAction emits a signal event via pg_notify that other workflows can listen for.
// Use case: one workflow signals another to proceed (inter-process communication).
type SignalAction struct {
	pool *pgxpool.Pool
}

func (a *SignalAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	signalName, _ := config["signal"].(string)
	if signalName == "" {
		signalName, _ = config["name"].(string)
	}
	if signalName == "" {
		return nil, fmt.Errorf("signal: signal name is required")
	}

	wsID, _ := wfCtx.Variables["__workspaceId"].(string)
	payload := map[string]interface{}{
		"signal":      signalName,
		"workspaceId": wsID,
		"recordId":    toString(wfCtx.Record["id"]),
		"objectName":  toString(wfCtx.Record["__objectName"]),
	}
	if data, ok := config["data"].(map[string]interface{}); ok {
		payload["data"] = data
	}

	payloadJSON, _ := json.Marshal(payload)

	// Emit via pg_notify so SSE listeners and other services can react
	_, err := a.pool.Exec(ctx,
		"SELECT pg_notify('bpms_signals', $1)", string(payloadJSON))
	if err != nil {
		return nil, fmt.Errorf("signal: pg_notify failed: %w", err)
	}

	log.Printf("workflow executor: signal '%s' emitted for workspace %s", signalName, wsID)
	return map[string]interface{}{"signal": signalName, "emitted": true}, nil
}

// CompensationAction rolls back a previous action's effect.
// It looks up a target node's output and performs the inverse operation.
type CompensationAction struct {
	pool *pgxpool.Pool
}

func (a *CompensationAction) Execute(ctx context.Context, config map[string]interface{}, wfCtx *ExecutionContext) (map[string]interface{}, error) {
	targetNodeID, _ := config["targetNode"].(string)
	action, _ := config["action"].(string)

	if targetNodeID == "" {
		return nil, fmt.Errorf("compensation: targetNode is required")
	}

	// Get the target node's output from context
	targetOutput, _ := wfCtx.Variables[targetNodeID].(map[string]interface{})

	switch action {
	case "deleteRecord", "delete":
		// Undo a createRecord by soft-deleting the created record
		recordID, _ := targetOutput["id"].(string)
		objectName, _ := targetOutput["objectName"].(string)
		if recordID == "" || objectName == "" {
			return nil, fmt.Errorf("compensation: target node output missing id or objectName")
		}
		schema, err := getWorkspaceSchema(ctx, a.pool, wfCtx)
		if err != nil {
			return nil, err
		}
		tableName := camelToSnake(objectName)
		_, err = a.pool.Exec(ctx,
			fmt.Sprintf("UPDATE %s.%s SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL", schema, tableName),
			recordID)
		if err != nil {
			return nil, fmt.Errorf("compensation delete %s: %w", objectName, err)
		}
		log.Printf("workflow executor: compensation deleted record %s from %s", recordID, objectName)
		return map[string]interface{}{"compensated": true, "action": "delete", "recordId": recordID}, nil

	case "restoreRecord", "restore":
		// Undo a deleteRecord by restoring
		recordID, _ := targetOutput["recordId"].(string)
		objectName, _ := targetOutput["objectName"].(string)
		if recordID == "" {
			return nil, fmt.Errorf("compensation: target node output missing recordId")
		}
		schema, err := getWorkspaceSchema(ctx, a.pool, wfCtx)
		if err != nil {
			return nil, err
		}
		tableName := camelToSnake(objectName)
		_, err = a.pool.Exec(ctx,
			fmt.Sprintf("UPDATE %s.%s SET deleted_at = NULL WHERE id = $1", schema, tableName),
			recordID)
		if err != nil {
			return nil, fmt.Errorf("compensation restore %s: %w", objectName, err)
		}
		log.Printf("workflow executor: compensation restored record %s in %s", recordID, objectName)
		return map[string]interface{}{"compensated": true, "action": "restore", "recordId": recordID}, nil

	case "revertFields", "revert":
		// Undo an updateRecord by reverting to previous values
		recordID, _ := targetOutput["recordId"].(string)
		objectName, _ := targetOutput["objectName"].(string)
		previousValues, _ := config["previousValues"].(map[string]interface{})
		if recordID == "" || len(previousValues) == 0 {
			return nil, fmt.Errorf("compensation: need recordId and previousValues")
		}
		schema, err := getWorkspaceSchema(ctx, a.pool, wfCtx)
		if err != nil {
			return nil, err
		}
		sets := make([]string, 0, len(previousValues))
		vals := make([]interface{}, 0, len(previousValues)+1)
		idx := 1
		for col, val := range previousValues {
			sets = append(sets, fmt.Sprintf("%s = $%d", camelToSnake(col), idx))
			vals = append(vals, val)
			idx++
		}
		vals = append(vals, recordID)
		tableName := camelToSnake(objectName)
		_, err = a.pool.Exec(ctx,
			fmt.Sprintf("UPDATE %s.%s SET %s WHERE id = $%d", schema, tableName, joinStrings(sets, ", "), idx),
			vals...)
		if err != nil {
			return nil, fmt.Errorf("compensation revert %s: %w", objectName, err)
		}
		log.Printf("workflow executor: compensation reverted fields on %s/%s", objectName, recordID)
		return map[string]interface{}{"compensated": true, "action": "revert", "recordId": recordID}, nil

	default:
		log.Printf("workflow executor: compensation action '%s' not recognized, skipping", action)
		return map[string]interface{}{"compensated": false, "reason": "unknown action: " + action}, nil
	}
}
