package workflow

import (
	"encoding/json"
	"fmt"
)

// Node represents a single node in the workflow graph.
type Node struct {
	ID   string                 `json:"id"`
	Type string                 `json:"type"`
	Data map[string]interface{} `json:"data"`
}

// Edge represents a connection between two nodes.
type Edge struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	Target       string `json:"target"`
	SourceHandle string `json:"sourceHandle,omitempty"` // "true" or "false" for condition branches
	Label        string `json:"label,omitempty"`        // alternative branch label
}

// DAG is a parsed workflow definition (directed acyclic graph).
type DAG struct {
	Nodes      map[string]*Node            // keyed by node ID
	Adjacency  map[string][]string         // node ID -> list of successor node IDs
	Incoming   map[string][]string         // node ID -> list of predecessor node IDs
	StartNode  string                      // the trigger node ID
	Order      []string                    // topological execution order (excludes start/trigger node)
	EdgeLabels map[string]map[string]string // sourceID -> targetID -> label ("true"/"false")
}

// BuilderState is the serialized DuraDX builder format.
type BuilderState struct {
	Nodes []json.RawMessage `json:"nodes"`
	Edges []json.RawMessage `json:"edges"`
}

// ParseDAG parses a DuraDX definition JSON blob into a traversable DAG.
func ParseDAG(definitionJSON json.RawMessage) (*DAG, error) {
	var state BuilderState
	if err := json.Unmarshal(definitionJSON, &state); err != nil {
		return nil, fmt.Errorf("parse builder state: %w", err)
	}

	dag := &DAG{
		Nodes:      make(map[string]*Node, len(state.Nodes)),
		Adjacency:  make(map[string][]string),
		Incoming:   make(map[string][]string),
		EdgeLabels: make(map[string]map[string]string),
	}

	// Parse nodes
	for _, raw := range state.Nodes {
		var n Node
		if err := json.Unmarshal(raw, &n); err != nil {
			return nil, fmt.Errorf("parse node: %w", err)
		}
		dag.Nodes[n.ID] = &n
		dag.Adjacency[n.ID] = nil
		dag.Incoming[n.ID] = nil
	}

	// Parse edges and build adjacency
	for _, raw := range state.Edges {
		var e Edge
		if err := json.Unmarshal(raw, &e); err != nil {
			return nil, fmt.Errorf("parse edge: %w", err)
		}
		dag.Adjacency[e.Source] = append(dag.Adjacency[e.Source], e.Target)
		dag.Incoming[e.Target] = append(dag.Incoming[e.Target], e.Source)

		// Store edge labels for condition branching
		if e.SourceHandle != "" || e.Label != "" {
			if dag.EdgeLabels[e.Source] == nil {
				dag.EdgeLabels[e.Source] = make(map[string]string)
			}
			label := e.SourceHandle
			if label == "" {
				label = e.Label
			}
			dag.EdgeLabels[e.Source][e.Target] = label
		}
	}

	// Find start node (trigger category or node with no incoming edges)
	for id, node := range dag.Nodes {
		category := nodeCategory(node.Type)
		if category == "trigger" {
			dag.StartNode = id
			break
		}
	}
	if dag.StartNode == "" {
		// Fallback: find node with no incoming edges
		for id := range dag.Nodes {
			if len(dag.Incoming[id]) == 0 {
				dag.StartNode = id
				break
			}
		}
	}
	if dag.StartNode == "" {
		return nil, fmt.Errorf("no start node found in workflow definition")
	}

	// Topological sort (Kahn's algorithm) starting after the trigger node
	order, err := dag.topologicalSort()
	if err != nil {
		return nil, err
	}
	dag.Order = order

	return dag, nil
}

// topologicalSort returns nodes in execution order, excluding the start/trigger node.
func (d *DAG) topologicalSort() ([]string, error) {
	inDegree := make(map[string]int, len(d.Nodes))
	for id := range d.Nodes {
		inDegree[id] = len(d.Incoming[id])
	}

	// Start with successors of the trigger node
	var queue []string
	for _, succ := range d.Adjacency[d.StartNode] {
		inDegree[succ]--
		if inDegree[succ] == 0 {
			queue = append(queue, succ)
		}
	}

	var order []string
	visited := make(map[string]bool)
	visited[d.StartNode] = true

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if visited[curr] {
			continue
		}
		visited[curr] = true
		order = append(order, curr)

		for _, succ := range d.Adjacency[curr] {
			inDegree[succ]--
			if inDegree[succ] == 0 {
				queue = append(queue, succ)
			}
		}
	}

	return order, nil
}

// NextNodes returns the immediate successors of a given node.
func (d *DAG) NextNodes(nodeID string) []string {
	return d.Adjacency[nodeID]
}

// triggerNodeTypes lists known trigger node type names.
var triggerNodeTypes = map[string]bool{
	"recordCreated": true,
	"recordUpdated": true,
	"recordDeleted": true,
	"fieldChanged":  true,
	"stageChanged":  true,
	"scheduled":     true,
	"manual":        true,
}

func nodeCategory(nodeType string) string {
	if triggerNodeTypes[nodeType] {
		return "trigger"
	}
	if nodeType == "approval" || nodeType == "manualTask" {
		return "human"
	}
	if nodeType == "condition" {
		return "condition"
	}
	if nodeType == "parallel" {
		return "parallel"
	}
	if nodeType == "timer" || nodeType == "wait" {
		return "wait"
	}
	return "action"
}

// Descendants returns all node IDs reachable from startID via BFS.
func (d *DAG) Descendants(startID string) map[string]bool {
	visited := map[string]bool{}
	queue := []string{startID}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if visited[curr] {
			continue
		}
		visited[curr] = true
		for _, succ := range d.Adjacency[curr] {
			if !visited[succ] {
				queue = append(queue, succ)
			}
		}
	}
	return visited
}
