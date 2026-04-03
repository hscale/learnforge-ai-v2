package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/engine/entity"

	"github.com/google/uuid"
)

// CreateRecordExecutor implements the create_record tool.
type CreateRecordExecutor struct {
	engine *entity.Engine
}

func NewCreateRecordExecutor(engine *entity.Engine) *CreateRecordExecutor {
	return &CreateRecordExecutor{engine: engine}
}

type createRecordInput struct {
	ObjectName string         `json:"object_name"`
	Data       map[string]any `json:"data"`
}

func (e *CreateRecordExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in createRecordInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	if in.ObjectName == "" {
		return nil, fmt.Errorf("object_name is required")
	}
	if len(in.Data) == 0 {
		return nil, fmt.Errorf("data is required (at least one field)")
	}

	record, err := e.engine.Create(ctx, tc.Schema, tc.WorkspaceID, in.ObjectName, in.Data)
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", in.ObjectName, err)
	}

	// Extract ID
	recordID := ""
	if id, ok := record["id"]; ok {
		if uid, ok := id.(uuid.UUID); ok {
			recordID = uid.String()
		} else if s, ok := id.(string); ok {
			recordID = s
		}
	}

	result := map[string]any{
		"id":      recordID,
		"object":  in.ObjectName,
		"data":    record,
		"message": fmt.Sprintf("Created new %s record.", in.ObjectName),
	}
	return json.Marshal(result)
}
