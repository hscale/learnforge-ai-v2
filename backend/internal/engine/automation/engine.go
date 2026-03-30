package automation

import (
	"context"
	"log"

	"bpms/internal/engine/event"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Rule represents a loaded automation rule with its actions.
type Rule struct {
	ID            uuid.UUID
	WorkspaceID   uuid.UUID
	Name          string
	TriggerEvent  string
	TriggerObject *string
	Condition     map[string]interface{}
	Actions       []Action
}

// Action represents a single action in a rule.
type Action struct {
	ID         uuid.UUID
	ActionType string
	Config     map[string]interface{}
	Position   int
}

// Engine evaluates automation rules in response to events.
type Engine struct {
	pool     *pgxpool.Pool
	executor *ActionExecutor
}

// NewEngine creates a new automation engine.
func NewEngine(pool *pgxpool.Pool) *Engine {
	return &Engine{
		pool:     pool,
		executor: NewActionExecutor(pool),
	}
}

// RegisterWithBus subscribes the automation engine to all entity events.
func (e *Engine) RegisterWithBus(bus *event.Bus) {
	for _, evtType := range []event.EventType{
		event.EntityCreated,
		event.EntityUpdated,
		event.EntityDeleted,
		event.EntityRestored,
		event.EntityFieldChanged,
	} {
		et := evtType // capture
		bus.Subscribe(et, func(ctx context.Context, evt event.Event) {
			e.onEvent(ctx, evt)
		})
	}
}

// onEvent handles an incoming event by evaluating matching rules.
func (e *Engine) onEvent(ctx context.Context, evt event.Event) {
	rules, err := e.loadMatchingRules(ctx, evt.WorkspaceID, string(evt.Type), evt.ObjectName)
	if err != nil {
		log.Printf("automation: failed to load rules for %s: %v", evt.Type, err)
		return
	}

	for _, rule := range rules {
		// Evaluate condition
		if !EvaluateCondition(rule.Condition, evt.Data) {
			continue
		}

		log.Printf("automation: rule %q fired for %s on %s.%s",
			rule.Name, evt.Type, evt.ObjectName, evt.RecordID)

		// Execute actions
		for _, action := range rule.Actions {
			if err := e.executor.Execute(ctx, action.ActionType, action.Config, evt); err != nil {
				log.Printf("automation: action %s failed in rule %q: %v",
					action.ActionType, rule.Name, err)
			}
		}
	}
}

// loadMatchingRules finds active rules that match the event.
func (e *Engine) loadMatchingRules(ctx context.Context, workspaceID uuid.UUID, triggerEvent, objectName string) ([]Rule, error) {
	rows, err := e.pool.Query(ctx, `
		SELECT id, workspace_id, name, trigger_event, trigger_object, condition
		FROM metadata.automation_rule
		WHERE workspace_id = $1
		  AND trigger_event = $2
		  AND is_active = true
		  AND (trigger_object IS NULL OR trigger_object = $3)
		ORDER BY name
	`, workspaceID, triggerEvent, objectName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []Rule
	for rows.Next() {
		var r Rule
		if err := rows.Scan(&r.ID, &r.WorkspaceID, &r.Name, &r.TriggerEvent, &r.TriggerObject, &r.Condition); err != nil {
			return nil, err
		}

		// Load actions for this rule
		actionRows, err := e.pool.Query(ctx, `
			SELECT id, action_type, config, position
			FROM metadata.automation_action
			WHERE rule_id = $1
			ORDER BY position
		`, r.ID)
		if err != nil {
			return nil, err
		}

		for actionRows.Next() {
			var a Action
			if err := actionRows.Scan(&a.ID, &a.ActionType, &a.Config, &a.Position); err != nil {
				actionRows.Close()
				return nil, err
			}
			r.Actions = append(r.Actions, a)
		}
		actionRows.Close()

		rules = append(rules, r)
	}

	return rules, rows.Err()
}
