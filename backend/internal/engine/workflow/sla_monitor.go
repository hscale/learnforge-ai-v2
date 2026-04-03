package workflow

import (
	"context"
	"log"
	"time"

	"bpms/internal/engine/event"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SLAMonitor periodically checks for timed-out human tasks and creates
// escalation assignments when SLA deadlines are breached.
type SLAMonitor struct {
	pool *pgxpool.Pool
	bus  *event.Bus
}

// NewSLAMonitor creates a new SLA monitor.
func NewSLAMonitor(pool *pgxpool.Pool, bus *event.Bus) *SLAMonitor {
	return &SLAMonitor{pool: pool, bus: bus}
}

// Start begins the SLA monitoring loop. It checks every 60 seconds for
// pending human tasks whose timeout has expired, marks them as timed out,
// and creates escalation task assignments.
func (m *SLAMonitor) Start(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	log.Println("sla_monitor: started")

	for {
		select {
		case <-ctx.Done():
			log.Println("sla_monitor: stopped")
			return
		case <-ticker.C:
			m.processTimeouts(ctx)
		}
	}
}

type timedOutTask struct {
	ID                 uuid.UUID
	WorkspaceID        uuid.UUID
	ExecutionID        uuid.UUID
	AssigneeID         uuid.UUID
	Title              string
	RecordID           uuid.UUID
	ObjectName         string
	EscalationTargetID *uuid.UUID
}

func (m *SLAMonitor) processTimeouts(ctx context.Context) {
	rows, err := m.pool.Query(ctx, `
		SELECT id, workspace_id, execution_id, assignee_id, title, record_id, object_name, escalation_target_id
		FROM metadata.workflow_human_task
		WHERE status = 'pending' AND timeout_at IS NOT NULL AND timeout_at < now()
	`)
	if err != nil {
		log.Printf("sla_monitor: query error: %v", err)
		return
	}
	defer rows.Close()

	var tasks []timedOutTask
	for rows.Next() {
		var t timedOutTask
		if err := rows.Scan(&t.ID, &t.WorkspaceID, &t.ExecutionID, &t.AssigneeID, &t.Title, &t.RecordID, &t.ObjectName, &t.EscalationTargetID); err != nil {
			log.Printf("sla_monitor: scan error: %v", err)
			continue
		}
		tasks = append(tasks, t)
	}

	if len(tasks) == 0 {
		return
	}

	count := 0
	for _, t := range tasks {
		if err := m.escalateTask(ctx, t); err != nil {
			log.Printf("sla_monitor: escalate error for task %s: %v", t.ID, err)
			continue
		}
		count++
	}

	log.Printf("sla_monitor: processed %d timed-out tasks", count)
}

func (m *SLAMonitor) escalateTask(ctx context.Context, t timedOutTask) error {
	// Mark the human task as timed out
	_, err := m.pool.Exec(ctx, `
		UPDATE metadata.workflow_human_task SET status = 'timeout', completed_at = now() WHERE id = $1
	`, t.ID)
	if err != nil {
		return err
	}

	// Determine escalation target: use escalation_target_id if set, otherwise fall back to assignee
	escalateTo := t.AssigneeID
	if t.EscalationTargetID != nil {
		escalateTo = *t.EscalationTargetID
	}

	// Create escalation task assignment
	_, err = m.pool.Exec(ctx, `
		INSERT INTO metadata.task_assignment
			(workspace_id, assignee_id, source_type, source_id, title, record_id, object_name, priority, status)
		VALUES ($1, $2, 'sla_breach', $3, $4, $5, $6, 'urgent', 'pending')
	`, t.WorkspaceID, escalateTo, t.ID, "SLA Breach: "+t.Title, t.RecordID, t.ObjectName)
	if err != nil {
		return err
	}

	// Complete the original task assignment linked to this human task
	_, _ = m.pool.Exec(ctx, `
		UPDATE metadata.task_assignment SET status = 'completed', completed_at = now()
		WHERE source_id = $1 AND status = 'pending'
	`, t.ID)

	// Publish event
	_ = m.bus.Publish(ctx, event.Event{
		Type:        event.EntityCreated,
		WorkspaceID: t.WorkspaceID,
		ObjectName:  "task_assignment",
		RecordID:    t.ID,
		Data: map[string]interface{}{
			"source_type": "sla_breach",
			"title":       "SLA Breach: " + t.Title,
			"record_id":   t.RecordID.String(),
			"object_name": t.ObjectName,
		},
	})

	return nil
}
