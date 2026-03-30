package automation

import (
	"context"
	"fmt"
	"log"

	"bpms/internal/engine/event"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ActionExecutor executes automation actions.
type ActionExecutor struct {
	pool *pgxpool.Pool
}

// NewActionExecutor creates a new action executor.
func NewActionExecutor(pool *pgxpool.Pool) *ActionExecutor {
	return &ActionExecutor{pool: pool}
}

// Execute runs an action based on its type and config.
func (ae *ActionExecutor) Execute(ctx context.Context, actionType string, config map[string]interface{}, evt event.Event) error {
	switch actionType {
	case "UPDATE_FIELD":
		return ae.executeUpdateField(ctx, config, evt)
	case "CREATE_RECORD":
		return ae.executeCreateRecord(ctx, config, evt)
	case "SEND_WEBHOOK":
		return ae.executeSendWebhook(ctx, config, evt)
	default:
		log.Printf("unknown action type: %s", actionType)
		return nil
	}
}

// executeUpdateField updates a field on the triggering record.
func (ae *ActionExecutor) executeUpdateField(ctx context.Context, config map[string]interface{}, evt event.Event) error {
	field, _ := config["field"].(string)
	value := config["value"]
	if field == "" {
		return fmt.Errorf("UPDATE_FIELD: field required")
	}

	// Get workspace schema
	schema, err := ae.getSchema(ctx, evt.WorkspaceID)
	if err != nil {
		return err
	}

	sql := fmt.Sprintf("UPDATE %q.%q SET %q = $1, updated_at = now() WHERE id = $2",
		schema, evt.ObjectName, camelToSnake(field))

	_, err = ae.pool.Exec(ctx, sql, value, evt.RecordID)
	if err != nil {
		return fmt.Errorf("UPDATE_FIELD %s.%s: %w", evt.ObjectName, field, err)
	}

	log.Printf("automation: updated %s.%s on record %s", evt.ObjectName, field, evt.RecordID)
	return nil
}

// executeCreateRecord creates a new record in a target object.
func (ae *ActionExecutor) executeCreateRecord(ctx context.Context, config map[string]interface{}, evt event.Event) error {
	targetObject, _ := config["targetObject"].(string)
	data, _ := config["data"].(map[string]interface{})
	if targetObject == "" {
		return fmt.Errorf("CREATE_RECORD: targetObject required")
	}

	schema, err := ae.getSchema(ctx, evt.WorkspaceID)
	if err != nil {
		return err
	}

	// Build simple INSERT
	id := uuid.New()
	columns := []string{"id"}
	values := []string{"$1"}
	args := []interface{}{id}
	idx := 2

	for field, val := range data {
		columns = append(columns, fmt.Sprintf("%q", camelToSnake(field)))
		values = append(values, fmt.Sprintf("$%d", idx))
		args = append(args, val)
		idx++
	}

	sql := fmt.Sprintf("INSERT INTO %q.%q (%s) VALUES (%s)",
		schema, targetObject,
		joinStrings(columns, ", "),
		joinStrings(values, ", "))

	_, err = ae.pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("CREATE_RECORD %s: %w", targetObject, err)
	}

	log.Printf("automation: created %s record %s", targetObject, id)
	return nil
}

// executeSendWebhook sends an HTTP webhook (placeholder for now).
func (ae *ActionExecutor) executeSendWebhook(ctx context.Context, config map[string]interface{}, evt event.Event) error {
	url, _ := config["url"].(string)
	if url == "" {
		return fmt.Errorf("SEND_WEBHOOK: url required")
	}

	// TODO: implement actual HTTP call
	log.Printf("automation: webhook to %s for %s.%s (not implemented)", url, evt.ObjectName, evt.RecordID)
	return nil
}

func (ae *ActionExecutor) getSchema(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	var schema string
	err := ae.pool.QueryRow(ctx,
		"SELECT database_schema FROM core.workspace WHERE id = $1",
		workspaceID).Scan(&schema)
	if err != nil {
		return "", fmt.Errorf("get workspace schema: %w", err)
	}
	return schema, nil
}

func camelToSnake(s string) string {
	var result []byte
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, byte(c+32))
		} else {
			result = append(result, byte(c))
		}
	}
	return string(result)
}

func joinStrings(ss []string, sep string) string {
	result := ""
	for i, s := range ss {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
