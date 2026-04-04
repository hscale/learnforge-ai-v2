package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// NavigateUIExecutor implements the navigate_ui tool.
// The AI model determines the correct route from its system prompt context
// (which lists all objects, modules, and available pages).
// This executor just validates the route format and passes it to the frontend.
type NavigateUIExecutor struct{}

func NewNavigateUIExecutor() *NavigateUIExecutor {
	return &NavigateUIExecutor{}
}

type navigateInput struct {
	Route string `json:"route"`
	Label string `json:"label"`
}

func (e *NavigateUIExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var inp navigateInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	route := strings.TrimSpace(inp.Route)
	if route == "" {
		return nil, fmt.Errorf("route is required")
	}

	// Ensure route starts with /
	if !strings.HasPrefix(route, "/") {
		route = "/" + route
	}

	label := strings.TrimSpace(inp.Label)
	if label == "" {
		label = route
	}

	return json.Marshal(map[string]string{
		"route": route,
		"label": label,
	})
}
