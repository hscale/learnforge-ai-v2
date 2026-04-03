package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/engine/entity"

	"github.com/google/uuid"
)

// UpdateRecordExecutor implements the update_record tool.
type UpdateRecordExecutor struct {
	engine *entity.Engine
}

func NewUpdateRecordExecutor(engine *entity.Engine) *UpdateRecordExecutor {
	return &UpdateRecordExecutor{engine: engine}
}

type updateRecordInput struct {
	ObjectName string         `json:"object_name"`
	RecordID   string         `json:"record_id"`
	Data       map[string]any `json:"data"`
}

func (e *UpdateRecordExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in updateRecordInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}
	if in.ObjectName == "" || in.RecordID == "" || len(in.Data) == 0 {
		return nil, fmt.Errorf("object_name, record_id, and data are required")
	}

	id, err := uuid.Parse(in.RecordID)
	if err != nil {
		return nil, fmt.Errorf("invalid record_id: %w", err)
	}

	record, err := e.engine.Update(ctx, tc.Schema, tc.WorkspaceID, in.ObjectName, id, in.Data)
	if err != nil {
		return nil, fmt.Errorf("update %s: %w", in.ObjectName, err)
	}

	result := map[string]any{
		"id":      in.RecordID,
		"object":  in.ObjectName,
		"data":    record,
		"message": fmt.Sprintf("Updated %s record %s.", in.ObjectName, in.RecordID),
	}
	return json.Marshal(result)
}
