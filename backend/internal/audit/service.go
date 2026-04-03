package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"bpms/internal/engine/event"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Entry represents a single audit log entry.
type Entry struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	ActorID     uuid.UUID
	ActorName   string
	ActionType  string // create, update, delete, approve, reject, workflow_start, workflow_complete
	TargetType  string // object name (e.g., "opportunity")
	TargetID    uuid.UUID
	TargetName  string
	Changes     map[string]interface{}
	CreatedAt   time.Time
}

// Service handles audit trail operations.
type Service struct {
	pool *pgxpool.Pool
}

// NewService creates a new audit service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// LogAction writes an audit entry to the database.
func (s *Service) LogAction(ctx context.Context, entry Entry) {
	changesJSON, _ := json.Marshal(entry.Changes)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO metadata.audit_entry
		 (workspace_id, actor_id, actor_name, action_type, target_type, target_id, target_name, changes)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		entry.WorkspaceID, entry.ActorID, entry.ActorName, entry.ActionType,
		entry.TargetType, entry.TargetID, entry.TargetName, changesJSON,
	)
	if err != nil {
		log.Printf("audit: failed to log: %v", err)
	}
}

// RegisterWithBus subscribes to entity events for automatic auditing.
func (s *Service) RegisterWithBus(bus *event.Bus) {
	for _, evtType := range []event.EventType{
		event.EntityCreated,
		event.EntityUpdated,
		event.EntityDeleted,
	} {
		et := evtType
		bus.Subscribe(et, func(ctx context.Context, evt event.Event) {
			actionType := "create"
			if et == event.EntityUpdated {
				actionType = "update"
			}
			if et == event.EntityDeleted {
				actionType = "delete"
			}

			// Extract user info from event data
			var actorUUID uuid.UUID
			if id, ok := evt.Data["__userId"].(string); ok {
				actorUUID, _ = uuid.Parse(id)
			}
			actorName, _ := evt.Data["__userName"].(string)

			// Try to find a display name for the target
			targetName, _ := evt.Data["name"].(string)
			if targetName == "" {
				targetName, _ = evt.Data["title"].(string)
			}

			// Copy data without internal fields for changes
			changes := make(map[string]interface{})
			for k, v := range evt.Data {
				if k != "__userId" && k != "__userName" {
					changes[k] = v
				}
			}

			s.LogAction(ctx, Entry{
				WorkspaceID: evt.WorkspaceID,
				ActorID:     actorUUID,
				ActorName:   actorName,
				ActionType:  actionType,
				TargetType:  evt.ObjectName,
				TargetID:    evt.RecordID,
				TargetName:  targetName,
				Changes:     changes,
			})
		})
	}
}

// Query returns audit entries with pagination and filters.
func (s *Service) Query(ctx context.Context, workspaceID uuid.UUID, filters map[string]interface{}, limit, offset int) ([]Entry, int, error) {
	where := "workspace_id = $1"
	args := []interface{}{workspaceID}
	idx := 2

	if actorID, ok := filters["actorId"].(string); ok && actorID != "" {
		where += fmt.Sprintf(" AND actor_id = $%d", idx)
		args = append(args, actorID)
		idx++
	}
	if actionType, ok := filters["actionType"].(string); ok && actionType != "" {
		where += fmt.Sprintf(" AND action_type = $%d", idx)
		args = append(args, actionType)
		idx++
	}
	if targetType, ok := filters["targetType"].(string); ok && targetType != "" {
		where += fmt.Sprintf(" AND target_type = $%d", idx)
		args = append(args, targetType)
		idx++
	}

	// Count
	var total int
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM metadata.audit_entry WHERE %s", where)
	if err := s.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count audit entries: %w", err)
	}

	// Query with pagination
	querySQL := fmt.Sprintf(
		`SELECT id, workspace_id, actor_id, actor_name, action_type, target_type, target_id, target_name, changes, created_at
		 FROM metadata.audit_entry WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		where, idx, idx+1,
	)
	args = append(args, limit, offset)

	rows, err := s.pool.Query(ctx, querySQL, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query audit entries: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		var changesJSON []byte
		err := rows.Scan(&e.ID, &e.WorkspaceID, &e.ActorID, &e.ActorName, &e.ActionType,
			&e.TargetType, &e.TargetID, &e.TargetName, &changesJSON, &e.CreatedAt)
		if err != nil {
			continue
		}
		if changesJSON != nil {
			json.Unmarshal(changesJSON, &e.Changes)
		}
		entries = append(entries, e)
	}

	return entries, total, nil
}
