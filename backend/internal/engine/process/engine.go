package process

import (
	"context"
	"fmt"
	"log"
	"time"

	"bpms/internal/engine/event"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Engine executes state machine processes.
type Engine struct {
	pool     *pgxpool.Pool
	eventBus *event.Bus
}

// NewEngine creates a new process engine.
func NewEngine(pool *pgxpool.Pool, eventBus *event.Bus) *Engine {
	return &Engine{pool: pool, eventBus: eventBus}
}

// LoadDefinition loads a complete process definition including states and transitions.
func (e *Engine) LoadDefinition(ctx context.Context, defID uuid.UUID) (*Definition, error) {
	var def Definition
	err := e.pool.QueryRow(ctx, `
		SELECT id, workspace_id, object_metadata_id, name, description, state_field, is_active
		FROM metadata.process_definition WHERE id = $1
	`, defID).Scan(&def.ID, &def.WorkspaceID, &def.ObjectMetadataID,
		&def.Name, &def.Description, &def.StateField, &def.IsActive)
	if err != nil {
		return nil, fmt.Errorf("load process definition %s: %w", defID, err)
	}

	// Load states
	stateRows, err := e.pool.Query(ctx, `
		SELECT id, name, label, color, position, is_initial, is_final
		FROM metadata.process_state WHERE process_definition_id = $1 ORDER BY position
	`, defID)
	if err != nil {
		return nil, fmt.Errorf("load states: %w", err)
	}
	defer stateRows.Close()

	for stateRows.Next() {
		var s State
		if err := stateRows.Scan(&s.ID, &s.Name, &s.Label, &s.Color, &s.Position, &s.IsInitial, &s.IsFinal); err != nil {
			return nil, fmt.Errorf("scan state: %w", err)
		}
		def.States = append(def.States, s)
	}

	// Load transitions
	transRows, err := e.pool.Query(ctx, `
		SELECT id, from_state_id, to_state_id, name, condition
		FROM metadata.process_transition WHERE process_definition_id = $1
	`, defID)
	if err != nil {
		return nil, fmt.Errorf("load transitions: %w", err)
	}
	defer transRows.Close()

	for transRows.Next() {
		var t Transition
		if err := transRows.Scan(&t.ID, &t.FromStateID, &t.ToStateID, &t.Name, &t.Condition); err != nil {
			return nil, fmt.Errorf("scan transition: %w", err)
		}
		def.Transitions = append(def.Transitions, t)
	}

	return &def, nil
}

// LoadDefinitionByObject finds the active process definition for an object type.
func (e *Engine) LoadDefinitionByObject(ctx context.Context, workspaceID, objectMetadataID uuid.UUID) (*Definition, error) {
	var defID uuid.UUID
	err := e.pool.QueryRow(ctx, `
		SELECT id FROM metadata.process_definition
		WHERE workspace_id = $1 AND object_metadata_id = $2 AND is_active = true
		LIMIT 1
	`, workspaceID, objectMetadataID).Scan(&defID)
	if err != nil {
		return nil, fmt.Errorf("no active process for object: %w", err)
	}
	return e.LoadDefinition(ctx, defID)
}

// Start begins a process instance for a record.
func (e *Engine) Start(ctx context.Context, workspaceID uuid.UUID, defID, recordID uuid.UUID) (*Instance, error) {
	def, err := e.LoadDefinition(ctx, defID)
	if err != nil {
		return nil, err
	}

	// Find initial state
	var initialState *State
	for i := range def.States {
		if def.States[i].IsInitial {
			initialState = &def.States[i]
			break
		}
	}
	if initialState == nil {
		return nil, fmt.Errorf("process %s has no initial state", def.Name)
	}

	instance := &Instance{
		ID:                  uuid.New(),
		WorkspaceID:         workspaceID,
		ProcessDefinitionID: defID,
		RecordID:            recordID,
		CurrentStateID:      initialState.ID,
		CurrentStateName:    initialState.Name,
		StartedAt:           time.Now(),
	}

	_, err = e.pool.Exec(ctx, `
		INSERT INTO metadata.process_instance
			(id, workspace_id, process_definition_id, record_id, current_state_id, started_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, now(), now())
	`, instance.ID, instance.WorkspaceID, instance.ProcessDefinitionID,
		instance.RecordID, instance.CurrentStateID, instance.StartedAt)
	if err != nil {
		return nil, fmt.Errorf("create process instance: %w", err)
	}

	// Emit event
	if e.eventBus != nil {
		e.eventBus.Publish(ctx, event.Event{
			Type:        event.ProcessStarted,
			WorkspaceID: workspaceID,
			ObjectName:  def.Name,
			RecordID:    recordID,
			Data: map[string]interface{}{
				"instanceId":   instance.ID,
				"definitionId": defID,
				"stateName":    initialState.Name,
			},
		})
	}

	return instance, nil
}

// Transition moves a process instance to a new state.
func (e *Engine) Transition(ctx context.Context, instanceID uuid.UUID, transitionName string) (*Instance, error) {
	// Load instance
	instance, err := e.GetInstance(ctx, instanceID)
	if err != nil {
		return nil, err
	}

	// Load definition
	def, err := e.LoadDefinition(ctx, instance.ProcessDefinitionID)
	if err != nil {
		return nil, err
	}

	// Find valid transition
	var transition *Transition
	for i := range def.Transitions {
		t := &def.Transitions[i]
		if t.FromStateID == instance.CurrentStateID && t.Name == transitionName {
			transition = t
			break
		}
	}
	if transition == nil {
		return nil, fmt.Errorf("no valid transition %q from current state", transitionName)
	}

	// Find target state name
	var toStateName string
	for _, s := range def.States {
		if s.ID == transition.ToStateID {
			toStateName = s.Name
			break
		}
	}

	// Record history
	_, err = e.pool.Exec(ctx, `
		INSERT INTO metadata.process_history
			(id, instance_id, from_state_id, to_state_id, transitioned_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, now(), now(), now())
	`, uuid.New(), instanceID, instance.CurrentStateID, transition.ToStateID)
	if err != nil {
		return nil, fmt.Errorf("record transition history: %w", err)
	}

	// Update instance
	_, err = e.pool.Exec(ctx, `
		UPDATE metadata.process_instance
		SET current_state_id = $2, updated_at = now()
		WHERE id = $1
	`, instanceID, transition.ToStateID)
	if err != nil {
		return nil, fmt.Errorf("update instance state: %w", err)
	}

	// Check if target state is final
	for _, s := range def.States {
		if s.ID == transition.ToStateID && s.IsFinal {
			_, err = e.pool.Exec(ctx,
				"UPDATE metadata.process_instance SET completed_at = now(), updated_at = now() WHERE id = $1",
				instanceID)
			if err != nil {
				log.Printf("failed to mark instance %s as completed: %v", instanceID, err)
			}
		}
	}

	instance.CurrentStateID = transition.ToStateID
	instance.CurrentStateName = toStateName

	// Emit event
	if e.eventBus != nil {
		e.eventBus.Publish(ctx, event.Event{
			Type:        event.ProcessTransitioned,
			WorkspaceID: instance.WorkspaceID,
			ObjectName:  def.Name,
			RecordID:    instance.RecordID,
			Data: map[string]interface{}{
				"instanceId":     instanceID,
				"transitionName": transitionName,
				"fromState":      instance.CurrentStateName,
				"toState":        toStateName,
			},
		})
	}

	return instance, nil
}

// GetInstance loads a process instance by ID.
func (e *Engine) GetInstance(ctx context.Context, instanceID uuid.UUID) (*Instance, error) {
	var inst Instance
	err := e.pool.QueryRow(ctx, `
		SELECT pi.id, pi.workspace_id, pi.process_definition_id, pi.record_id,
		       pi.current_state_id, ps.name, pi.started_at, pi.completed_at
		FROM metadata.process_instance pi
		JOIN metadata.process_state ps ON ps.id = pi.current_state_id
		WHERE pi.id = $1
	`, instanceID).Scan(
		&inst.ID, &inst.WorkspaceID, &inst.ProcessDefinitionID, &inst.RecordID,
		&inst.CurrentStateID, &inst.CurrentStateName, &inst.StartedAt, &inst.CompletedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get instance %s: %w", instanceID, err)
	}
	return &inst, nil
}

// GetHistory returns the transition history for a process instance.
func (e *Engine) GetHistory(ctx context.Context, instanceID uuid.UUID) ([]HistoryEntry, error) {
	rows, err := e.pool.Query(ctx, `
		SELECT ph.id, ph.instance_id, ph.from_state_id, ph.to_state_id,
		       fs.name AS from_state, ts.name AS to_state, ph.transitioned_at
		FROM metadata.process_history ph
		JOIN metadata.process_state fs ON fs.id = ph.from_state_id
		JOIN metadata.process_state ts ON ts.id = ph.to_state_id
		WHERE ph.instance_id = $1
		ORDER BY ph.transitioned_at ASC
	`, instanceID)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}
	defer rows.Close()

	var entries []HistoryEntry
	for rows.Next() {
		var h HistoryEntry
		if err := rows.Scan(&h.ID, &h.InstanceID, &h.FromStateID, &h.ToStateID,
			&h.FromState, &h.ToState, &h.TransitionedAt); err != nil {
			return nil, fmt.Errorf("scan history: %w", err)
		}
		entries = append(entries, h)
	}
	return entries, rows.Err()
}

// Cancel terminates a process instance.
func (e *Engine) Cancel(ctx context.Context, instanceID uuid.UUID) error {
	_, err := e.pool.Exec(ctx,
		"UPDATE metadata.process_instance SET completed_at = now(), updated_at = now() WHERE id = $1",
		instanceID)
	return err
}
