package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/metadata"
)

// ManageTranslationsExecutor implements the manage_translations tool.
type ManageTranslationsExecutor struct {
	metaSvc *metadata.Service
}

// NewManageTranslationsExecutor creates a manage_translations tool executor.
func NewManageTranslationsExecutor(metaSvc *metadata.Service) *ManageTranslationsExecutor {
	return &ManageTranslationsExecutor{metaSvc: metaSvc}
}

type manageTranslationsInput struct {
	Scope          string            `json:"scope"`
	ObjectName     string            `json:"object_name"`
	TargetLanguage string            `json:"target_language"`
	Translations   map[string]string `json:"translations,omitempty"`
}

func (e *ManageTranslationsExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in manageTranslationsInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	if in.ObjectName == "" || in.TargetLanguage == "" {
		return nil, fmt.Errorf("object_name and target_language are required")
	}

	// If no translations provided, return the current labels so Claude can generate translations
	if len(in.Translations) == 0 {
		objects, err := e.metaSvc.ListObjects(ctx, tc.WorkspaceID)
		if err != nil {
			return nil, fmt.Errorf("list objects: %w", err)
		}

		var currentLabels map[string]any
		for _, o := range objects {
			if o.NameSingular == in.ObjectName {
				fields, _ := e.metaSvc.ListFields(ctx, o.ID)
				fieldLabels := make([]map[string]string, 0)
				for _, f := range fields {
					fieldLabels = append(fieldLabels, map[string]string{"name": f.Name, "label": f.Label})
				}
				currentLabels = map[string]any{
					"object_singular": o.LabelSingular,
					"object_plural":   o.LabelPlural,
					"fields":          fieldLabels,
				}
				break
			}
		}

		if currentLabels == nil {
			return nil, fmt.Errorf("object '%s' not found", in.ObjectName)
		}

		result := map[string]any{
			"status":         "need_translations",
			"object":         in.ObjectName,
			"message":        fmt.Sprintf("Please provide translations for the following labels to %s. Call this tool again with the translations map.", in.TargetLanguage),
			"current_labels": currentLabels,
		}
		return json.Marshal(result)
	}

	// Apply translations by updating field labels
	// In a full implementation, this would update i18n-specific columns.
	// For now, we update the label directly (suitable for v1).
	objects, err := e.metaSvc.ListObjects(ctx, tc.WorkspaceID)
	if err != nil {
		return nil, fmt.Errorf("list objects: %w", err)
	}

	updated := 0
	for _, o := range objects {
		if o.NameSingular != in.ObjectName {
			continue
		}

		fields, err := e.metaSvc.ListFields(ctx, o.ID)
		if err != nil {
			continue
		}

		for _, f := range fields {
			if trans, ok := in.Translations[f.Name]; ok {
				// Update field label via metadata service
				pool := e.metaSvc.Pool()
				_, err := pool.Exec(ctx,
					"UPDATE metadata.field_metadata SET label = $1, updated_at = now() WHERE id = $2",
					trans, f.ID)
				if err == nil {
					updated++
				}
			}
		}

		// Update object labels if provided
		if singularTrans, ok := in.Translations["_singular"]; ok {
			pool := e.metaSvc.Pool()
			pool.Exec(ctx,
				"UPDATE metadata.object_metadata SET label_singular = $1, updated_at = now() WHERE id = $2",
				singularTrans, o.ID)
			updated++
		}
		if pluralTrans, ok := in.Translations["_plural"]; ok {
			pool := e.metaSvc.Pool()
			pool.Exec(ctx,
				"UPDATE metadata.object_metadata SET label_plural = $1, updated_at = now() WHERE id = $2",
				pluralTrans, o.ID)
			updated++
		}
	}

	result := map[string]any{
		"updated_count":   updated,
		"target_language": in.TargetLanguage,
		"object":          in.ObjectName,
		"message":         fmt.Sprintf("Updated %d labels to %s for %s.", updated, in.TargetLanguage, in.ObjectName),
	}
	return json.Marshal(result)
}
