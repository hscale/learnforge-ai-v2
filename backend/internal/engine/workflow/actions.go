package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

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
func NewActionRegistry(pool *pgxpool.Pool) *ActionRegistry {
	r := &ActionRegistry{
		handlers: make(map[string]ActionHandler),
	}
	r.Register("createRecord", &CreateRecordAction{pool: pool})
	r.Register("updateRecord", &UpdateRecordAction{pool: pool})
	r.Register("deleteRecord", &DeleteRecordAction{pool: pool})
	r.Register("sendEmail", &StubAction{name: "sendEmail"})
	r.Register("sendNotification", &StubAction{name: "sendNotification"})
	r.Register("createTask", &CreateTaskAction{pool: pool})
	r.Register("addNote", &CreateRecordAction{pool: pool})    // reuse generic create
	r.Register("assignOwner", &UpdateRecordAction{pool: pool})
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
