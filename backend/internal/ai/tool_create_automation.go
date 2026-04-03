package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/engine/entity"

	"github.com/google/uuid"
)

// CreateAutomationExecutor implements the create_automation tool.
type CreateAutomationExecutor struct {
	engine *entity.Engine
}

// NewCreateAutomationExecutor creates a create_automation tool executor.
func NewCreateAutomationExecutor(engine *entity.Engine) *CreateAutomationExecutor {
	return &CreateAutomationExecutor{engine: engine}
}

type createAutomationInput struct {
	Name         string          `json:"name"`
	ObjectName   string          `json:"object_name"`
	TriggerEvent string          `json:"trigger_event"`
	Conditions   json.RawMessage `json:"conditions,omitempty"`
	Actions      json.RawMessage `json:"actions"`
}

func (e *CreateAutomationExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in createAutomationInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	if in.Name == "" || in.ObjectName == "" || in.TriggerEvent == "" {
		return nil, fmt.Errorf("name, object_name, and trigger_event are required")
	}

	// Map trigger event to internal event type
	eventType := ""
	switch in.TriggerEvent {
	case "created":
		eventType = "EntityCreated"
	case "updated":
		eventType = "EntityUpdated"
	case "deleted":
		eventType = "EntityDeleted"
	case "field_changed":
		eventType = "EntityFieldChanged"
	default:
		return nil, fmt.Errorf("unknown trigger_event: %s", in.TriggerEvent)
	}

	// Build conditions JSON
	conditions := json.RawMessage("[]")
	if in.Conditions != nil {
		conditions = in.Conditions
	}

	// Build rule data
	ruleData := map[string]interface{}{
		"name":       in.Name,
		"objectName": in.ObjectName,
		"eventType":  eventType,
		"conditions": string(conditions),
		"actions":    string(in.Actions),
		"isActive":   true,
	}

	// Insert into automation.rule table
	record, err := e.engine.Create(ctx, "automation", tc.WorkspaceID, "rule", ruleData)
	if err != nil {
		return nil, fmt.Errorf("create automation rule: %w", err)
	}

	ruleID := ""
	if id, ok := record["id"]; ok {
		if uid, ok := id.(uuid.UUID); ok {
			ruleID = uid.String()
		} else if s, ok := id.(string); ok {
			ruleID = s
		}
	}

	result := map[string]any{
		"rule_id": ruleID,
		"name":    in.Name,
		"event":   eventType,
		"object":  in.ObjectName,
		"message": fmt.Sprintf("Created automation rule '%s'. It is now active and will fire when %s events occur on %s.", in.Name, in.TriggerEvent, in.ObjectName),
	}
	return json.Marshal(result)
}
