package graphql

import (
	"context"
	"encoding/json"

	"bpms/internal/workflow"

	"github.com/google/uuid"
)

// WorkflowHandler serves workflow CRUD and node type registry via GraphQL operations.
type WorkflowHandler struct {
	svc *workflow.Service
}

func NewWorkflowHandler(svc *workflow.Service) *WorkflowHandler {
	return &WorkflowHandler{svc: svc}
}

func (h *WorkflowHandler) execute(ctx context.Context, req *Request) (interface{}, error) {
	op := extractOperation(req.Query, req.OperationName)

	wsID, err := workspaceUUID(ctx)
	if err != nil {
		return nil, err
	}

	switch op {
	case "workflowNodeTypes":
		return h.resolveListNodeTypes(ctx, wsID)
	case "workflows":
		return h.resolveListWorkflows(ctx, wsID)
	case "workflow":
		return h.resolveGetWorkflow(ctx, wsID, req.Variables)
	case "createWorkflow":
		return h.resolveCreateWorkflow(ctx, wsID, req.Variables)
	case "updateWorkflow":
		return h.resolveUpdateWorkflow(ctx, wsID, req.Variables)
	case "deleteWorkflow":
		return h.resolveDeleteWorkflow(ctx, wsID, req.Variables)
	default:
		return nil, nil
	}
}

func (h *WorkflowHandler) resolveListNodeTypes(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	types, err := h.svc.ListNodeTypes(ctx, wsID)
	if err != nil {
		return nil, err
	}

	items := make([]map[string]interface{}, len(types))
	for i, nt := range types {
		items[i] = nodeTypeToMap(&nt)
	}

	return map[string]interface{}{
		"workflowNodeTypes": items,
	}, nil
}

func (h *WorkflowHandler) resolveListWorkflows(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	summaries, err := h.svc.ListWorkflows(ctx, wsID)
	if err != nil {
		return nil, err
	}

	items := make([]map[string]interface{}, len(summaries))
	for i, s := range summaries {
		items[i] = summaryToMap(&s)
	}

	return map[string]interface{}{
		"workflows": items,
	}, nil
}

func (h *WorkflowHandler) resolveGetWorkflow(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	def, err := h.svc.GetWorkflow(ctx, id, wsID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"workflow": workflowToMap(def),
	}, nil
}

func (h *WorkflowHandler) resolveCreateWorkflow(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})

	createInput := workflow.CreateWorkflowInput{
		Name:        strVal(input, "name"),
		Description: strPtrVal(input, "description"),
		TriggerType: strPtrVal(input, "triggerType"),
		ModuleName:  strPtrVal(input, "moduleName"),
	}

	if tc, ok := input["triggerConfig"]; ok {
		if b, err := json.Marshal(tc); err == nil {
			createInput.TriggerConfig = b
		}
	}
	if def, ok := input["definition"]; ok {
		if b, err := json.Marshal(def); err == nil {
			createInput.Definition = b
		}
	}

	result, err := h.svc.CreateWorkflow(ctx, wsID, createInput)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"createWorkflow": workflowToMap(result),
	}, nil
}

func (h *WorkflowHandler) resolveUpdateWorkflow(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	input, _ := vars["input"].(map[string]interface{})

	updateInput := workflow.UpdateWorkflowInput{
		Name:        strPtrVal(input, "name"),
		Description: strPtrVal(input, "description"),
		Status:      strPtrVal(input, "status"),
		TriggerType: strPtrVal(input, "triggerType"),
	}

	if tc, ok := input["triggerConfig"]; ok {
		if b, err := json.Marshal(tc); err == nil {
			updateInput.TriggerConfig = b
		}
	}
	if def, ok := input["definition"]; ok {
		if b, err := json.Marshal(def); err == nil {
			updateInput.Definition = b
		}
	}

	result, err := h.svc.UpdateWorkflow(ctx, id, wsID, updateInput)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"updateWorkflow": workflowToMap(result),
	}, nil
}

func (h *WorkflowHandler) resolveDeleteWorkflow(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	if err := h.svc.DeleteWorkflow(ctx, id, wsID); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"deleteWorkflow": map[string]interface{}{"id": id},
	}, nil
}

func nodeTypeToMap(nt *workflow.NodeType) map[string]interface{} {
	m := map[string]interface{}{
		"id":           nt.ID,
		"type":         nt.Type,
		"category":     nt.Category,
		"label":        nt.Label,
		"description":  nt.Description,
		"icon":         nt.Icon,
		"color":        nt.Color,
		"colorHex":     nt.ColorHex,
		"configSchema": nt.ConfigSchema,
		"isActive":     nt.IsActive,
	}
	if nt.ModuleName != nil {
		m["moduleName"] = *nt.ModuleName
	}
	return m
}

func workflowToMap(d *workflow.Definition) map[string]interface{} {
	m := map[string]interface{}{
		"id":            d.ID,
		"workspaceId":   d.WorkspaceID,
		"name":          d.Name,
		"description":   d.Description,
		"status":        d.Status,
		"triggerType":   d.TriggerType,
		"triggerConfig": d.TriggerConfig,
		"definition":    d.Definition,
		"version":       d.Version,
		"createdBy":     d.CreatedBy,
		"createdAt":     d.CreatedAt,
		"updatedAt":     d.UpdatedAt,
	}
	if d.ModuleName != nil {
		m["moduleName"] = *d.ModuleName
	}
	return m
}

func summaryToMap(s *workflow.WorkflowSummary) map[string]interface{} {
	m := map[string]interface{}{
		"id":          s.ID,
		"workspaceId": s.WorkspaceID,
		"name":        s.Name,
		"description": s.Description,
		"status":      s.Status,
		"triggerType": s.TriggerType,
		"version":     s.Version,
		"createdBy":   s.CreatedBy,
		"createdAt":   s.CreatedAt,
		"updatedAt":   s.UpdatedAt,
	}
	if s.ModuleName != nil {
		m["moduleName"] = *s.ModuleName
	}
	return m
}
