package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/metadata"

	"github.com/google/uuid"
)

// CreateObjectsExecutor implements the create_objects tool.
type CreateObjectsExecutor struct {
	metaSvc *metadata.Service
}

// NewCreateObjectsExecutor creates a create_objects tool executor.
func NewCreateObjectsExecutor(metaSvc *metadata.Service) *CreateObjectsExecutor {
	return &CreateObjectsExecutor{metaSvc: metaSvc}
}

type createObjectsInput struct {
	Objects   []objectSpec   `json:"objects"`
	Relations []relationSpec `json:"relations,omitempty"`
}

type objectSpec struct {
	NameSingular  string      `json:"name_singular"`
	NamePlural    string      `json:"name_plural"`
	LabelSingular string      `json:"label_singular"`
	LabelPlural   string      `json:"label_plural"`
	Icon          string      `json:"icon,omitempty"`
	Fields        []fieldSpec `json:"fields,omitempty"`
}

type fieldSpec struct {
	Name     string   `json:"name"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Options  []string `json:"options,omitempty"`
	Required bool     `json:"required,omitempty"`
}

type relationSpec struct {
	FromObject string `json:"from_object"`
	ToObject   string `json:"to_object"`
	Type       string `json:"type"`
}

func (e *CreateObjectsExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in createObjectsInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	if len(in.Objects) == 0 {
		return nil, fmt.Errorf("at least one object is required")
	}

	wsSchema := tc.Schema
	var created []map[string]any

	for _, obj := range in.Objects {
		// Check if object already exists
		existing, _ := e.metaSvc.ListObjects(ctx, tc.WorkspaceID)
		for _, ex := range existing {
			if ex.NameSingular == obj.NameSingular {
				return nil, fmt.Errorf("object '%s' already exists — use the metadata API to modify it instead", obj.NameSingular)
			}
		}

		// Create object
		var icon *string
		if obj.Icon != "" {
			icon = &obj.Icon
		}
		newObj, err := e.metaSvc.CreateObject(ctx, tc.WorkspaceID, wsSchema, metadata.CreateObjectInput{
			NameSingular: obj.NameSingular,
			NamePlural:   obj.NamePlural,
			LabelSingular: obj.LabelSingular,
			LabelPlural:   obj.LabelPlural,
			Icon:          icon,
		})
		if err != nil {
			return nil, fmt.Errorf("create object %s: %w", obj.NameSingular, err)
		}

		// Create fields
		fieldCount := 0
		for _, field := range obj.Fields {
			nullable := !field.Required
			var options map[string]interface{}
			if len(field.Options) > 0 {
				options = map[string]interface{}{
					"options": field.Options,
				}
			}
			_, err := e.metaSvc.CreateField(ctx, tc.WorkspaceID, wsSchema, metadata.CreateFieldInput{
				ObjectMetadataID: newObj.ID,
				Name:             field.Name,
				Label:            field.Label,
				Type:             field.Type,
				IsNullable:       &nullable,
				Options:          options,
			})
			if err != nil {
				// Log but continue — partial creation is better than total failure
				fmt.Printf("ai: warning: failed to create field %s.%s: %v\n", obj.NameSingular, field.Name, err)
				continue
			}
			fieldCount++
		}

		created = append(created, map[string]any{
			"id":            newObj.ID.String(),
			"name_singular": newObj.NameSingular,
			"name_plural":   newObj.NamePlural,
			"label":         newObj.LabelPlural,
			"field_count":   fieldCount,
		})
	}

	// Handle relations
	for _, rel := range in.Relations {
		// Find object IDs
		fromObjID := findObjectID(ctx, e.metaSvc, tc.WorkspaceID, rel.FromObject)
		toObjID := findObjectID(ctx, e.metaSvc, tc.WorkspaceID, rel.ToObject)
		if fromObjID == uuid.Nil || toObjID == uuid.Nil {
			continue
		}
		// Create a RELATION field on the from object
		nullable := true
		_, err := e.metaSvc.CreateField(ctx, tc.WorkspaceID, wsSchema, metadata.CreateFieldInput{
			ObjectMetadataID: fromObjID,
			Name:             rel.ToObject + "Id",
			Label:            rel.ToObject,
			Type:             "RELATION",
			IsNullable:       &nullable,
			Settings: map[string]interface{}{
				"relationType":       rel.Type,
				"targetObjectId":     toObjID.String(),
				"targetObjectName":   rel.ToObject,
			},
		})
		if err != nil {
			fmt.Printf("ai: warning: failed to create relation %s→%s: %v\n", rel.FromObject, rel.ToObject, err)
		}
	}

	// Refresh session metadata snapshot
	if tc.Session != nil && tc.Session.MetadataSnapshot.Objects != nil {
		snapshot, err := LoadMetadataSnapshot(ctx, e.metaSvc, tc.WorkspaceID)
		if err == nil {
			tc.Session.MetadataSnapshot = snapshot
		}
	}

	result := map[string]any{
		"created_objects": created,
		"message":         fmt.Sprintf("Successfully created %d object(s)", len(created)),
	}
	return json.Marshal(result)
}

func findObjectID(ctx context.Context, metaSvc *metadata.Service, wsID uuid.UUID, objectName string) uuid.UUID {
	objects, err := metaSvc.ListObjects(ctx, wsID)
	if err != nil {
		return uuid.Nil
	}
	for _, o := range objects {
		if o.NameSingular == objectName {
			return o.ID
		}
	}
	return uuid.Nil
}

// LoadMetadataSnapshot builds a MetadataSnapshot from the metadata service.
func LoadMetadataSnapshot(ctx context.Context, metaSvc *metadata.Service, wsID uuid.UUID) (MetadataSnapshot, error) {
	objects, err := metaSvc.ListObjects(ctx, wsID)
	if err != nil {
		return MetadataSnapshot{}, err
	}

	var snapshot MetadataSnapshot
	for _, obj := range objects {
		if !obj.IsActive {
			continue
		}
		// Skip system-only objects that don't have workspace tables
		if obj.NameSingular == "member" {
			continue
		}

		moduleName := ""
		if obj.ModuleName != nil {
			moduleName = *obj.ModuleName
		}
		objInfo := ObjectInfo{
			NameSingular: obj.NameSingular,
			NamePlural:   obj.NamePlural,
			Label:        obj.LabelPlural,
			Module:       moduleName,
			IsSystem:     obj.IsSystem,
			IsCustom:     obj.IsCustom,
		}

		fields, err := metaSvc.ListFields(ctx, obj.ID)
		if err == nil {
			for _, f := range fields {
				if !f.IsActive {
					continue
				}
				fi := FieldInfo{
					Name:     f.Name,
					Label:    f.Label,
					Type:     f.Type,
					IsSystem: f.IsSystem,
				}
				if f.Options != nil {
					if opts, ok := f.Options["options"]; ok {
						if optSlice, ok := opts.([]interface{}); ok {
							for _, o := range optSlice {
								if s, ok := o.(string); ok {
									fi.Options = append(fi.Options, s)
								}
							}
						}
					}
				}
				// Extract relation info from RELATION fields
				if f.Type == "RELATION" && f.Settings != nil {
					targetName, _ := f.Settings["targetObjectName"].(string)
					relType, _ := f.Settings["relationType"].(string)
					if targetName != "" {
						objInfo.Relations = append(objInfo.Relations, RelInfo{
							FieldName:    f.Name,
							TargetObject: targetName,
							Type:         relType,
						})
					}
				}
				objInfo.Fields = append(objInfo.Fields, fi)
			}
		}
		snapshot.Objects = append(snapshot.Objects, objInfo)
	}

	return snapshot, nil
}
