package ai

import (
	"context"
	"encoding/json"
	"time"
)

// GetCurrentTimeExecutor implements the get_current_time tool.
type GetCurrentTimeExecutor struct{}

func NewGetCurrentTimeExecutor() *GetCurrentTimeExecutor {
	return &GetCurrentTimeExecutor{}
}

func (e *GetCurrentTimeExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	now := time.Now()
	result := map[string]any{
		"iso":       now.Format(time.RFC3339),
		"date":      now.Format("2006-01-02"),
		"time":      now.Format("15:04:05"),
		"weekday":   now.Weekday().String(),
		"timezone":  now.Location().String(),
		"unix":      now.Unix(),
	}
	return json.Marshal(result)
}
