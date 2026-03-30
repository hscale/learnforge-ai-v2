package graphql

import (
	"context"
	"encoding/json"
	"net/http"

	"bpms/internal/workflow"

	"github.com/google/uuid"
)

// WorkflowHandler serves workflow CRUD and node type registry via GraphQL operations.
type WorkflowHandler struct {
	svc *workflow.Service
}

// NewWorkflowHandler creates a new workflow handler.
func NewWorkflowHandler(svc *workflow.Service) *WorkflowHandler {
	return &WorkflowHandler{svc: svc}
}

// ServeHTTP handles workflow GraphQL requests on the /metadata endpoint.
func (h *WorkflowHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result, err := h.execute(r.Context(), &req)
	if err != nil {
		writeResponse(w, &Response{
			Errors: []GraphQLError{{
				Message:    err.Error(),
				Extensions: map[string]interface{}{"code": "INTERNAL_SERVER_ERROR"},
			}},
		})
		return
	}

	writeResponse(w, &Response{Data: result})
}

// Execute routes operation names to resolver methods.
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
		return h.resolveGetWorkflow(ctx, req.Variables)
	case "createWorkflow":
		return h.resolveCreateWorkflow(ctx, wsID, req.Variables)
	case "updateWorkflow":
		return h.resolveUpdateWorkflow(ctx, req.Variables)
	case "deleteWorkflow":
		return h.resolveDeleteWorkflow(ctx, req.Variables)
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
	defs, err := h.svc.ListWorkflows(ctx, wsID)
	if err != nil {
		return nil, err
	}

	items := make([]map[string]interface{}, len(defs))
	for i, d := range defs {
		items[i] = workflowToMap(&d)
	}

	return map[string]interface{}{
		"workflows": items,
	}, nil
}

func (h *WorkflowHandler) resolveGetWorkflow(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	def, err := h.svc.GetWorkflow(ctx, id)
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

func (h *WorkflowHandler) resolveUpdateWorkflow(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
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

	result, err := h.svc.UpdateWorkflow(ctx, id, updateInput)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"updateWorkflow": workflowToMap(result),
	}, nil
}

func (h *WorkflowHandler) resolveDeleteWorkflow(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	if err := h.svc.DeleteWorkflow(ctx, id); err != nil {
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
	return map[string]interface{}{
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
}
