package graphql

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"bpms/internal/auth"
	"bpms/internal/engine/view"
	"bpms/internal/graphql/middleware"
	metasvc "bpms/internal/metadata"
	"bpms/internal/module"

	"github.com/google/uuid"
)

// MetadataHandler serves the /metadata GraphQL endpoint.
type MetadataHandler struct {
	meta            *metasvc.Service
	viewEngine      *view.Engine
	workflowHandler *WorkflowHandler
	registry        *module.Registry
}

// NewMetadataHandler creates a new metadata handler.
func NewMetadataHandler(meta *metasvc.Service, viewEngine *view.Engine) *MetadataHandler {
	return &MetadataHandler{meta: meta, viewEngine: viewEngine}
}

// SetRegistry sets the module registry for install operations.
func (h *MetadataHandler) SetRegistry(r *module.Registry) {
	h.registry = r
}

// SetWorkflowHandler sets the workflow handler for delegating workflow operations.
func (h *MetadataHandler) SetWorkflowHandler(wh *WorkflowHandler) {
	h.workflowHandler = wh
}

// ServeHTTP handles metadata GraphQL requests.
func (h *MetadataHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	result, err := h.execute(ctx, &req)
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

func (h *MetadataHandler) execute(ctx context.Context, req *Request) (interface{}, error) {
	op := extractOperation(req.Query, req.OperationName)

	wsID, err := workspaceUUID(ctx)
	if err != nil {
		return nil, err
	}

	wsSchema := resolveSchema(ctx)

	// Delegate workflow operations to workflow handler
	if h.workflowHandler != nil {
		switch op {
		case "workflowNodeTypes", "workflows", "workflow",
			"createWorkflow", "updateWorkflow", "deleteWorkflow":
			return h.workflowHandler.execute(ctx, req)
		}
	}

	switch op {
	case "objects":
		return h.resolveListObjects(ctx, wsID)
	case "object":
		return h.resolveGetObject(ctx, req.Variables)

	case "createOneObject":
		return h.resolveCreateObject(ctx, wsID, wsSchema, req.Variables)
	case "updateOneObject":
		return h.resolveUpdateObject(ctx, req.Variables)
	case "deleteOneObject":
		return h.resolveDeleteObject(ctx, wsSchema, req.Variables)

	case "createOneField":
		return h.resolveCreateField(ctx, wsID, wsSchema, req.Variables)

	// View CRUD
	case "views":
		return h.resolveListViews(ctx, wsID, req.Variables)
	case "view":
		return h.resolveGetView(ctx, req.Variables)
	case "createOneView":
		return h.resolveCreateView(ctx, wsID, req.Variables)
	case "updateOneView":
		return h.resolveUpdateView(ctx, req.Variables)
	case "deleteOneView":
		return h.resolveDeleteView(ctx, req.Variables)

	case "installModule":
		return h.resolveInstallModule(ctx, wsID, wsSchema, req.Variables)

	case "deactivateModule":
		return h.resolveDeactivateModule(ctx, wsID, req.Variables)
	case "reactivateModule":
		return h.resolveReactivateModule(ctx, wsID, req.Variables)
	case "availableModules":
		return h.resolveAvailableModules(ctx, wsID)

	default:
		return nil, nil
	}
}

func (h *MetadataHandler) resolveDeactivateModule(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	moduleName, _ := vars["module"].(string)
	if moduleName == "" {
		return nil, fmt.Errorf("module name is required")
	}
	_, err := h.meta.Pool().Exec(ctx,
		`UPDATE metadata.object_metadata SET is_active = false, updated_at = now() WHERE workspace_id = $1 AND module_name = $2`,
		wsID, moduleName)
	if err != nil {
		return nil, err
	}
	// Also update module_installation.is_active
	h.meta.Pool().Exec(ctx,
		`UPDATE metadata.module_installation SET is_active = false, updated_at = now() WHERE workspace_id = $1 AND module_name = $2`,
		wsID, moduleName)
	// Bump metadata version
	h.meta.Pool().Exec(ctx, "UPDATE core.workspace SET metadata_version = metadata_version + 1, updated_at = now() WHERE id = $1", wsID)
	return map[string]interface{}{"deactivateModule": map[string]interface{}{"success": true}}, nil
}

func (h *MetadataHandler) resolveReactivateModule(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	moduleName, _ := vars["module"].(string)
	if moduleName == "" {
		return nil, fmt.Errorf("module name is required")
	}
	_, err := h.meta.Pool().Exec(ctx,
		`UPDATE metadata.object_metadata SET is_active = true, updated_at = now() WHERE workspace_id = $1 AND module_name = $2`,
		wsID, moduleName)
	if err != nil {
		return nil, err
	}
	// Also update module_installation.is_active
	h.meta.Pool().Exec(ctx,
		`UPDATE metadata.module_installation SET is_active = true, updated_at = now() WHERE workspace_id = $1 AND module_name = $2`,
		wsID, moduleName)
	// Bump metadata version
	h.meta.Pool().Exec(ctx, "UPDATE core.workspace SET metadata_version = metadata_version + 1, updated_at = now() WHERE id = $1", wsID)
	return map[string]interface{}{"reactivateModule": map[string]interface{}{"success": true}}, nil
}

func (h *MetadataHandler) resolveAvailableModules(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	allModules := []string{"crm", "hrm", "project", "finance", "inventory", "document", "helpdesk", "procurement", "marketing"}

	// Get installed modules with their is_active status from module_installation
	type moduleStatus struct {
		isActive bool
	}
	installedMap := make(map[string]moduleStatus)
	rows, err := h.meta.Pool().Query(ctx,
		`SELECT module_name, is_active FROM metadata.module_installation WHERE workspace_id = $1`, wsID)
	if err != nil {
		return nil, fmt.Errorf("query installed modules: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var isActive bool
		if err := rows.Scan(&name, &isActive); err != nil {
			return nil, err
		}
		installedMap[name] = moduleStatus{isActive: isActive}
	}

	// Build result array with status for each module
	modules := make([]map[string]interface{}, len(allModules))
	for i, name := range allModules {
		status := "available"
		if ms, ok := installedMap[name]; ok {
			if ms.isActive {
				status = "installed"
			} else {
				status = "deactivated"
			}
		}
		modules[i] = map[string]interface{}{
			"name":   name,
			"status": status,
		}
	}

	return map[string]interface{}{"availableModules": modules}, nil
}

func (h *MetadataHandler) resolveInstallModule(ctx context.Context, wsID uuid.UUID, schema string, vars map[string]interface{}) (interface{}, error) {
	moduleName, _ := vars["module"].(string)
	if moduleName == "" {
		return nil, fmt.Errorf("module name is required")
	}

	if h.registry == nil {
		return nil, fmt.Errorf("module registry not configured")
	}

	manifest, err := module.LoadBuiltinModule(moduleName)
	if err != nil {
		return nil, fmt.Errorf("module %s not found: %w", moduleName, err)
	}

	if err := h.registry.Install(ctx, wsID, schema, manifest); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"installModule": map[string]interface{}{
			"success": true,
		},
	}, nil
}

func (h *MetadataHandler) resolveListObjects(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	objects, err := h.meta.ListObjects(ctx, wsID)
	if err != nil {
		return nil, err
	}

	edges := make([]map[string]interface{}, len(objects))
	for i, o := range objects {
		fields, _ := h.meta.ListFields(ctx, o.ID)
		fieldEdges := make([]map[string]interface{}, len(fields))
		for j, f := range fields {
			fieldEdges[j] = map[string]interface{}{
				"node": map[string]interface{}{
					"id":               f.ID,
					"objectMetadataId": f.ObjectMetadataID,
					"name":             f.Name,
					"label":            f.Label,
					"type":             f.Type,
					"description":      f.Description,
					"icon":             f.Icon,
					"isCustom":         f.IsCustom,
					"isActive":         f.IsActive,
					"isSystem":         f.IsSystem,
					"isNullable":       f.IsNullable,
					"isUnique":         f.IsUnique,
					"defaultValue":     f.DefaultValue,
					"options":          f.Options,
					"settings":         f.Settings,
					"moduleName":       f.ModuleName,
					"createdAt":        f.CreatedAt,
					"updatedAt":        f.UpdatedAt,
				},
				"cursor": f.ID.String(),
			}
		}

		edges[i] = map[string]interface{}{
			"node": map[string]interface{}{
				"id":                    o.ID,
				"nameSingular":          o.NameSingular,
				"namePlural":            o.NamePlural,
				"labelSingular":         o.LabelSingular,
				"labelPlural":           o.LabelPlural,
				"description":           o.Description,
				"icon":                  o.Icon,
				"isCustom":              o.IsCustom,
				"isActive":              o.IsActive,
				"isSystem":              o.IsSystem,
				"isRemote":              o.IsRemote,
				"isSearchable":          o.IsSearchable,
				"isLabelSyncedWithName": o.IsLabelSyncedWithName,
				"moduleName":            o.ModuleName,
				"createdAt":             o.CreatedAt,
				"updatedAt":             o.UpdatedAt,
				"fields": map[string]interface{}{
					"edges":    fieldEdges,
					"pageInfo": emptyPageInfo(),
				},
				"indexMetadatas": map[string]interface{}{
					"edges":    []interface{}{},
					"pageInfo": emptyPageInfo(),
				},
			},
			"cursor": o.ID.String(),
		}
	}

	return map[string]interface{}{
		"objects": map[string]interface{}{
			"edges":      edges,
			"pageInfo":   emptyPageInfo(),
			"totalCount": len(objects),
		},
	}, nil
}

func (h *MetadataHandler) resolveGetObject(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	obj, err := h.meta.GetObject(ctx, id)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"object": map[string]interface{}{
			"id":            obj.ID,
			"nameSingular":  obj.NameSingular,
			"namePlural":    obj.NamePlural,
			"labelSingular": obj.LabelSingular,
			"labelPlural":   obj.LabelPlural,
			"isCustom":      obj.IsCustom,
			"isActive":      obj.IsActive,
			"moduleName":    obj.ModuleName,
		},
	}, nil
}

func (h *MetadataHandler) resolveCreateObject(ctx context.Context, wsID uuid.UUID, wsSchema string, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})

	obj, err := h.meta.CreateObject(ctx, wsID, wsSchema, metasvc.CreateObjectInput{
		NameSingular:  strVal(input, "nameSingular"),
		NamePlural:    strVal(input, "namePlural"),
		LabelSingular: strVal(input, "labelSingular"),
		LabelPlural:   strVal(input, "labelPlural"),
		Description:   strPtrVal(input, "description"),
		Icon:          strPtrVal(input, "icon"),
	})
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"createOneObject": map[string]interface{}{
			"id":            obj.ID,
			"nameSingular":  obj.NameSingular,
			"namePlural":    obj.NamePlural,
			"labelSingular": obj.LabelSingular,
			"labelPlural":   obj.LabelPlural,
			"isCustom":      obj.IsCustom,
			"isActive":      obj.IsActive,
		},
	}, nil
}

func (h *MetadataHandler) resolveUpdateObject(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["idToUpdate"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	input, _ := vars["input"].(map[string]interface{})
	obj, err := h.meta.UpdateObject(ctx, id, metasvc.UpdateObjectInput{
		LabelSingular: strPtrVal(input, "labelSingular"),
		LabelPlural:   strPtrVal(input, "labelPlural"),
		Description:   strPtrVal(input, "description"),
		Icon:          strPtrVal(input, "icon"),
	})
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"updateOneObject": map[string]interface{}{
			"id":            obj.ID,
			"nameSingular":  obj.NameSingular,
			"labelSingular": obj.LabelSingular,
			"isActive":      obj.IsActive,
		},
	}, nil
}

func (h *MetadataHandler) resolveDeleteObject(ctx context.Context, wsSchema string, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["idToDelete"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	obj, err := h.meta.DeleteObject(ctx, id, wsSchema)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"deleteOneObject": map[string]interface{}{
			"id":           obj.ID,
			"nameSingular": obj.NameSingular,
		},
	}, nil
}

func (h *MetadataHandler) resolveCreateField(ctx context.Context, wsID uuid.UUID, wsSchema string, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})

	oidStr, _ := input["objectMetadataId"].(string)
	oid, err := uuid.Parse(oidStr)
	if err != nil {
		return nil, err
	}

	field, err := h.meta.CreateField(ctx, wsID, wsSchema, metasvc.CreateFieldInput{
		ObjectMetadataID: oid,
		Name:             strVal(input, "name"),
		Label:            strVal(input, "label"),
		Type:             strVal(input, "type"),
		Description:      strPtrVal(input, "description"),
		Icon:             strPtrVal(input, "icon"),
	})
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"createOneField": map[string]interface{}{
			"id":    field.ID,
			"name":  field.Name,
			"label": field.Label,
			"type":  field.Type,
		},
	}, nil
}

// View resolvers

func (h *MetadataHandler) resolveListViews(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	oidStr, _ := vars["objectMetadataId"].(string)
	oid, err := uuid.Parse(oidStr)
	if err != nil {
		return nil, err
	}

	views, err := h.viewEngine.ListViews(ctx, wsID, oid)
	if err != nil {
		return nil, err
	}

	items := make([]map[string]interface{}, len(views))
	for i, v := range views {
		items[i] = viewToMap(&v)
	}

	return map[string]interface{}{
		"views": items,
	}, nil
}

func (h *MetadataHandler) resolveGetView(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	v, err := h.viewEngine.GetView(ctx, id)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"view": viewToMap(v),
	}, nil
}

func (h *MetadataHandler) resolveCreateView(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})
	oidStr, _ := input["objectMetadataId"].(string)
	oid, err := uuid.Parse(oidStr)
	if err != nil {
		return nil, err
	}

	v, err := h.viewEngine.CreateView(ctx, view.CreateViewInput{
		WorkspaceID:      wsID,
		ObjectMetadataID: oid,
		Name:             strVal(input, "name"),
		Type:             strValOr(input, "type", "table"),
		Icon:             strPtrVal(input, "icon"),
		Position:         intVal(input, "position"),
		IsCompact:        boolVal(input, "isCompact"),
		Key:              strPtrVal(input, "key"),
	})
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"createOneView": viewToMap(v),
	}, nil
}

func (h *MetadataHandler) resolveUpdateView(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["idToUpdate"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	input, _ := vars["input"].(map[string]interface{})
	v, err := h.viewEngine.UpdateView(ctx, id, view.UpdateViewInput{
		Name:      strPtrVal(input, "name"),
		Type:      strPtrVal(input, "type"),
		Icon:      strPtrVal(input, "icon"),
		IsCompact: boolPtrVal(input, "isCompact"),
	})
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"updateOneView": viewToMap(v),
	}, nil
}

func (h *MetadataHandler) resolveDeleteView(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["idToDelete"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	if err := h.viewEngine.DeleteView(ctx, id); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"deleteOneView": map[string]interface{}{"id": id},
	}, nil
}

func viewToMap(v *view.View) map[string]interface{} {
	fields := make([]map[string]interface{}, len(v.Fields))
	for i, f := range v.Fields {
		fields[i] = map[string]interface{}{
			"id":              f.ID,
			"fieldMetadataId": f.FieldMetadataID,
			"fieldName":       f.FieldName,
			"position":        f.Position,
			"size":            f.Size,
			"isVisible":       f.IsVisible,
		}
	}

	filters := make([]map[string]interface{}, len(v.Filters))
	for i, f := range v.Filters {
		filters[i] = map[string]interface{}{
			"id":        f.ID,
			"fieldName": f.FieldName,
			"operand":   f.Operand,
			"value":     f.Value,
		}
	}

	sorts := make([]map[string]interface{}, len(v.Sorts))
	for i, s := range v.Sorts {
		sorts[i] = map[string]interface{}{
			"id":        s.ID,
			"fieldName": s.FieldName,
			"direction": s.Direction,
		}
	}

	return map[string]interface{}{
		"id":               v.ID,
		"name":             v.Name,
		"type":             v.Type,
		"icon":             v.Icon,
		"position":         v.Position,
		"isCompact":        v.IsCompact,
		"objectMetadataId": v.ObjectMetadataID,
		"fields":           fields,
		"filters":          filters,
		"sorts":            sorts,
	}
}

// Helpers

func strValOr(m map[string]interface{}, key, def string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return def
}

func intVal(m map[string]interface{}, key string) int {
	if v, ok := m[key].(float64); ok {
		return int(v)
	}
	return 0
}

func boolVal(m map[string]interface{}, key string) bool {
	v, _ := m[key].(bool)
	return v
}

func boolPtrVal(m map[string]interface{}, key string) *bool {
	if v, ok := m[key].(bool); ok {
		return &v
	}
	return nil
}

func workspaceUUID(ctx context.Context) (uuid.UUID, error) {
	wsStr := auth.WorkspaceIDFromCtx(ctx)
	if wsStr == "" {
		return uuid.Nil, nil
	}
	return uuid.Parse(wsStr)
}

func resolveSchema(ctx context.Context) string {
	schema := middleware.WorkspaceSchemaFromCtx(ctx)
	if schema != "" {
		return schema
	}
	wsStr := auth.WorkspaceIDFromCtx(ctx)
	if wsStr != "" {
		return middleware.WorkspaceSchema(wsStr)
	}
	return ""
}

func emptyPageInfo() map[string]interface{} {
	return map[string]interface{}{
		"hasNextPage":     false,
		"hasPreviousPage": false,
		"startCursor":     nil,
		"endCursor":       nil,
	}
}

func strVal(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return v
}

func strPtrVal(m map[string]interface{}, key string) *string {
	if v, ok := m[key].(string); ok {
		return &v
	}
	return nil
}
