package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/workflow"
)

// CreateWorkflowExecutor implements the create_workflow tool.
type CreateWorkflowExecutor struct {
	workflowSvc *workflow.Service
}

// NewCreateWorkflowExecutor creates a create_workflow tool executor.
func NewCreateWorkflowExecutor(svc *workflow.Service) *CreateWorkflowExecutor {
	return &CreateWorkflowExecutor{workflowSvc: svc}
}

type createWorkflowInput struct {
	Name          string          `json:"name"`
	Description   string          `json:"description,omitempty"`
	TriggerType   string          `json:"trigger_type"`
	TriggerObject string          `json:"trigger_object"`
	TriggerConfig json.RawMessage `json:"trigger_config,omitempty"`
	Nodes         []nodeSpec      `json:"nodes"`
	Edges         []edgeSpec      `json:"edges"`
}

type nodeSpec struct {
	ID     string          `json:"id"`
	Type   string          `json:"type"`
	Label  string          `json:"label"`
	Config json.RawMessage `json:"config,omitempty"`
}

type edgeSpec struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Label  string `json:"label,omitempty"`
}

func (e *CreateWorkflowExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in createWorkflowInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	if in.Name == "" {
		return nil, fmt.Errorf("workflow name is required")
	}

	// Build ReactFlow-format definition
	rfNodes := layoutNodes(in.Nodes, in.Edges)
	rfEdges := make([]map[string]any, 0, len(in.Edges))
	for _, edge := range in.Edges {
		rfEdge := map[string]any{
			"id":     fmt.Sprintf("e-%s-%s", edge.Source, edge.Target),
			"source": edge.Source,
			"target": edge.Target,
		}
		if edge.Label != "" {
			rfEdge["label"] = edge.Label
		}
		rfEdges = append(rfEdges, rfEdge)
	}

	definition := map[string]any{
		"nodes": rfNodes,
		"edges": rfEdges,
	}
	defJSON, _ := json.Marshal(definition)

	// Build trigger config
	triggerConfig := in.TriggerConfig
	if triggerConfig == nil || string(triggerConfig) == "" {
		tc, _ := json.Marshal(map[string]any{
			"objectName": in.TriggerObject,
		})
		triggerConfig = tc
	}

	var desc *string
	if in.Description != "" {
		desc = &in.Description
	}

	wf, err := e.workflowSvc.CreateWorkflow(ctx, tc.WorkspaceID, workflow.CreateWorkflowInput{
		Name:          in.Name,
		Description:   desc,
		TriggerType:   &in.TriggerType,
		TriggerConfig: triggerConfig,
		Definition:    defJSON,
	})
	if err != nil {
		return nil, fmt.Errorf("create workflow: %w", err)
	}

	result := map[string]any{
		"workflow_id": wf.ID.String(),
		"name":       wf.Name,
		"status":     wf.Status,
		"message":    fmt.Sprintf("Created workflow '%s' as draft. Open in the workflow editor to review and activate.", wf.Name),
	}
	return json.Marshal(result)
}

// layoutNodes assigns positions to nodes in a top-down DAG layout.
func layoutNodes(nodes []nodeSpec, edges []edgeSpec) []map[string]any {
	// Build adjacency: which nodes follow which
	children := make(map[string][]string)
	hasParent := make(map[string]bool)
	for _, e := range edges {
		children[e.Source] = append(children[e.Source], e.Target)
		hasParent[e.Target] = true
	}

	// Find root nodes (no parent)
	var roots []string
	for _, n := range nodes {
		if !hasParent[n.ID] {
			roots = append(roots, n.ID)
		}
	}
	if len(roots) == 0 && len(nodes) > 0 {
		roots = []string{nodes[0].ID}
	}

	// BFS to assign levels
	levels := make(map[string]int)
	queue := make([]string, 0)
	for _, r := range roots {
		levels[r] = 0
		queue = append(queue, r)
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, child := range children[current] {
			if _, ok := levels[child]; !ok {
				levels[child] = levels[current] + 1
				queue = append(queue, child)
			}
		}
	}
	// Any unvisited nodes
	for _, n := range nodes {
		if _, ok := levels[n.ID]; !ok {
			levels[n.ID] = len(nodes)
		}
	}

	// Group by level
	levelGroups := make(map[int][]string)
	for id, lvl := range levels {
		levelGroups[lvl] = append(levelGroups[lvl], id)
	}

	// Build positioned nodes
	nodeMap := make(map[string]nodeSpec)
	for _, n := range nodes {
		nodeMap[n.ID] = n
	}

	result := make([]map[string]any, 0, len(nodes))
	for _, n := range nodes {
		lvl := levels[n.ID]
		siblings := levelGroups[lvl]
		idx := 0
		for i, s := range siblings {
			if s == n.ID {
				idx = i
				break
			}
		}

		rfNode := map[string]any{
			"id":   n.ID,
			"type": n.Type,
			"position": map[string]any{
				"x": float64(idx)*250 - float64(len(siblings)-1)*125,
				"y": float64(lvl) * 150,
			},
			"data": map[string]any{
				"label":  n.Label,
				"type":   n.Type,
				"config": n.Config,
			},
		}
		result = append(result, rfNode)
	}

	return result
}
