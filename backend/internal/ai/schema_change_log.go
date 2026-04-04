package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SchemaChangeLog manages AI schema change tracking and rollback.
type SchemaChangeLog struct {
	pool *pgxpool.Pool
}

// NewSchemaChangeLog creates a new schema change log.
func NewSchemaChangeLog(pool *pgxpool.Pool) *SchemaChangeLog {
	return &SchemaChangeLog{pool: pool}
}

// LogChange records a schema change with rollback SQL.
func (l *SchemaChangeLog) LogChange(ctx context.Context, wsID uuid.UUID, changeType, targetObject, targetField string, detail map[string]any, rollbackSQL, sessionID string) (uuid.UUID, error) {
	id := uuid.New()
	detailJSON, _ := json.Marshal(detail)
	_, err := l.pool.Exec(ctx, `
		INSERT INTO metadata.schema_change_log
			(id, workspace_id, change_type, target_object, target_field, change_detail, rollback_sql, session_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, wsID, changeType, nilStr(targetObject), nilStr(targetField), detailJSON, rollbackSQL, nilStr(sessionID))
	if err != nil {
		return uuid.Nil, fmt.Errorf("log schema change: %w", err)
	}
	return id, nil
}

// RollbackChange executes the rollback SQL for a specific change.
func (l *SchemaChangeLog) RollbackChange(ctx context.Context, changeID uuid.UUID) (string, error) {
	var rollbackSQL string
	var changeType string
	var targetObject *string
	err := l.pool.QueryRow(ctx, `
		SELECT rollback_sql, change_type, target_object FROM metadata.schema_change_log
		WHERE id = $1 AND rolled_back_at IS NULL`, changeID).
		Scan(&rollbackSQL, &changeType, &targetObject)
	if err != nil {
		return "", fmt.Errorf("find change to rollback: %w", err)
	}

	// Execute rollback in a transaction
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("begin rollback tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, rollbackSQL); err != nil {
		return "", fmt.Errorf("execute rollback SQL: %w", err)
	}

	if _, err := tx.Exec(ctx, `UPDATE metadata.schema_change_log SET rolled_back_at = now() WHERE id = $1`, changeID); err != nil {
		return "", fmt.Errorf("mark rollback: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit rollback: %w", err)
	}

	obj := ""
	if targetObject != nil {
		obj = *targetObject
	}
	return fmt.Sprintf("Rolled back %s on %s", changeType, obj), nil
}

// GetLatestUnrolledBack returns the most recent change that hasn't been rolled back.
func (l *SchemaChangeLog) GetLatestUnrolledBack(ctx context.Context, wsID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := l.pool.QueryRow(ctx, `
		SELECT id FROM metadata.schema_change_log
		WHERE workspace_id = $1 AND rolled_back_at IS NULL
		ORDER BY applied_at DESC LIMIT 1`, wsID).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("no recent schema changes to rollback")
	}
	return id, nil
}

func nilStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
