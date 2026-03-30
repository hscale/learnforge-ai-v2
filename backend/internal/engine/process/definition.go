package process

import (
	"time"

	"github.com/google/uuid"
)

// Definition is a fully loaded process definition with states and transitions.
type Definition struct {
	ID               uuid.UUID
	WorkspaceID      uuid.UUID
	ObjectMetadataID uuid.UUID
	Name             string
	Description      *string
	StateField       string
	IsActive         bool
	States           []State
	Transitions      []Transition
}

// State represents a state in a process.
type State struct {
	ID        uuid.UUID
	Name      string
	Label     string
	Color     *string
	Position  int
	IsInitial bool
	IsFinal   bool
}

// Transition represents an allowed state change.
type Transition struct {
	ID          uuid.UUID
	FromStateID uuid.UUID
	ToStateID   uuid.UUID
	Name        string
	Condition   map[string]interface{}
	Actions     []TransitionAction
}

// TransitionAction is a side effect that runs on a transition.
type TransitionAction struct {
	ID         uuid.UUID
	ActionType string
	Config     map[string]interface{}
	Position   int
}

// Instance tracks a record's progress through a process.
type Instance struct {
	ID                  uuid.UUID
	WorkspaceID         uuid.UUID
	ProcessDefinitionID uuid.UUID
	RecordID            uuid.UUID
	CurrentStateID      uuid.UUID
	CurrentStateName    string
	StartedAt           time.Time
	CompletedAt         *time.Time
}

// HistoryEntry records a transition that occurred.
type HistoryEntry struct {
	ID          uuid.UUID
	InstanceID  uuid.UUID
	FromStateID uuid.UUID
	ToStateID   uuid.UUID
	FromState   string
	ToState     string
	TransitionedAt time.Time
	TransitionedBy *uuid.UUID
}
