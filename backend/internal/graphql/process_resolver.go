package graphql

import (
	"context"
	"fmt"

	"bpms/internal/engine/process"

	"github.com/google/uuid"
)

// ProcessResolver handles process engine GraphQL operations.
type ProcessResolver struct {
	engine *process.Engine
}

// NewProcessResolver creates a new process resolver.
func NewProcessResolver(engine *process.Engine) *ProcessResolver {
	return &ProcessResolver{engine: engine}
}

// ResolveStartProcess starts a process instance.
func (r *ProcessResolver) ResolveStartProcess(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	defIDStr, _ := vars["processDefinitionId"].(string)
	defID, err := uuid.Parse(defIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid processDefinitionId: %w", err)
	}

	recordIDStr, _ := vars["recordId"].(string)
	recordID, err := uuid.Parse(recordIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid recordId: %w", err)
	}

	wsIDStr, _ := vars["workspaceId"].(string)
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspaceId: %w", err)
	}

	instance, err := r.engine.Start(ctx, wsID, defID, recordID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"startProcess": instanceToMap(instance),
	}, nil
}

// ResolveTransition transitions a process instance.
func (r *ProcessResolver) ResolveTransition(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	instanceIDStr, _ := vars["instanceId"].(string)
	instanceID, err := uuid.Parse(instanceIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid instanceId: %w", err)
	}

	transitionName, _ := vars["transitionName"].(string)
	if transitionName == "" {
		return nil, fmt.Errorf("transitionName required")
	}

	instance, err := r.engine.Transition(ctx, instanceID, transitionName)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"transitionProcess": instanceToMap(instance),
	}, nil
}

// ResolveGetInstance returns a process instance.
func (r *ProcessResolver) ResolveGetInstance(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	instance, err := r.engine.GetInstance(ctx, id)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"processInstance": instanceToMap(instance),
	}, nil
}

// ResolveGetHistory returns transition history for a process instance.
func (r *ProcessResolver) ResolveGetHistory(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	instanceIDStr, _ := vars["instanceId"].(string)
	instanceID, err := uuid.Parse(instanceIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid instanceId: %w", err)
	}

	entries, err := r.engine.GetHistory(ctx, instanceID)
	if err != nil {
		return nil, err
	}

	items := make([]map[string]interface{}, len(entries))
	for i, e := range entries {
		items[i] = map[string]interface{}{
			"id":             e.ID,
			"instanceId":     e.InstanceID,
			"fromState":      e.FromState,
			"toState":        e.ToState,
			"transitionedAt": e.TransitionedAt,
		}
	}

	return map[string]interface{}{
		"processHistory": items,
	}, nil
}

func instanceToMap(inst *process.Instance) map[string]interface{} {
	m := map[string]interface{}{
		"id":                  inst.ID,
		"workspaceId":         inst.WorkspaceID,
		"processDefinitionId": inst.ProcessDefinitionID,
		"recordId":            inst.RecordID,
		"currentStateName":    inst.CurrentStateName,
		"startedAt":           inst.StartedAt,
	}
	if inst.CompletedAt != nil {
		m["completedAt"] = inst.CompletedAt
	}
	return m
}
