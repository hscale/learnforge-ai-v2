package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/engine/entity"

	"github.com/google/uuid"
)

// DeleteRecordExecutor implements the delete_record tool.
type DeleteRecordExecutor struct {
	engine *entity.Engine
}

func NewDeleteRecordExecutor(engine *entity.Engine) *DeleteRecordExecutor {
	return &DeleteRecordExecutor{engine: engine}
}

type deleteRecordInput struct {
	ObjectName string `json:"object_name"`
	RecordID   string `json:"record_id"`
}

func (e *DeleteRecordExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in deleteRecordInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}
	if in.ObjectName == "" || in.RecordID == "" {
		return nil, fmt.Errorf("object_name and record_id are required")
	}

	id, err := uuid.Parse(in.RecordID)
	if err != nil {
		return nil, fmt.Errorf("invalid record_id: %w", err)
	}

	_, err = e.engine.Delete(ctx, tc.Schema, tc.WorkspaceID, in.ObjectName, id)
	if err != nil {
		return nil, fmt.Errorf("delete %s: %w", in.ObjectName, err)
	}

	result := map[string]any{
		"id":      in.RecordID,
		"object":  in.ObjectName,
		"message": fmt.Sprintf("Deleted %s record %s.", in.ObjectName, in.RecordID),
	}
	return json.Marshal(result)
}
