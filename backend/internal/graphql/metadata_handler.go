package graphql

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"bpms/internal/ai"
	"bpms/internal/auth"
	"bpms/internal/channel"
	"bpms/internal/core/models"
	"bpms/internal/engine/view"
	"bpms/internal/graphql/middleware"
	i18nsvc "bpms/internal/i18n"
	metasvc "bpms/internal/metadata"
	"bpms/internal/module"
	navsvc "bpms/internal/navigation"
	permsvc "bpms/internal/permission"
	settingsvc "bpms/internal/setting"

	"github.com/google/uuid"
)

// MetadataHandler serves the /metadata GraphQL endpoint.
type MetadataHandler struct {
	meta              *metasvc.Service
	viewEngine        *view.Engine
	workflowHandler   *WorkflowHandler
	registry          *module.Registry
	defStore          *module.DefinitionStore
	navService        *navsvc.Service
	i18nService       *i18nsvc.Service
	settingService    *settingsvc.Service
	autoTranslateSvc  *i18nsvc.AutoTranslateService
	moduleCreator     *ai.CreateModuleExecutor
	permService       *permsvc.Service
	channelService    *channel.Service
}

// SetChannelService sets the channel gateway proxy service.
func (h *MetadataHandler) SetChannelService(s *channel.Service) { h.channelService = s }

// SetPermissionService sets the permission service.
func (h *MetadataHandler) SetPermissionService(s *permsvc.Service) { h.permService = s }

// SetDefinitionStore sets the module definition store.
func (h *MetadataHandler) SetDefinitionStore(s *module.DefinitionStore) { h.defStore = s }

// NewMetadataHandler creates a new metadata handler.
func NewMetadataHandler(meta *metasvc.Service, viewEngine *view.Engine) *MetadataHandler {
	return &MetadataHandler{meta: meta, viewEngine: viewEngine}
}

// SetNavService sets the navigation service.
func (h *MetadataHandler) SetNavService(s *navsvc.Service) { h.navService = s }

// SetI18nService sets the i18n service.
func (h *MetadataHandler) SetI18nService(s *i18nsvc.Service) { h.i18nService = s }

// SetSettingService sets the setting service.
func (h *MetadataHandler) SetSettingService(s *settingsvc.Service) { h.settingService = s }

// SetAutoTranslateService sets the auto-translate service.
func (h *MetadataHandler) SetAutoTranslateService(s *i18nsvc.AutoTranslateService) { h.autoTranslateSvc = s }

// SetRegistry sets the module registry for install operations.
func (h *MetadataHandler) SetRegistry(r *module.Registry) {
	h.registry = r
}

// SetModuleCreator sets the AI module creator for preview generation.
func (h *MetadataHandler) SetModuleCreator(c *ai.CreateModuleExecutor) { h.moduleCreator = c }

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

// requirePermission checks a configurable permission via the permission service.
// Falls back to hardcoded admin check if permission service is not available.
func (h *MetadataHandler) requirePermission(ctx context.Context, wsID uuid.UUID, perm string) error {
	role := auth.RoleFromCtx(ctx)
	if role == "owner" || role == "" {
		return nil
	}
	if h.permService != nil {
		return h.permService.Require(ctx, wsID, role, perm)
	}
	// Fallback: admin-only
	if role != "admin" {
		return fmt.Errorf("permission denied: role '%s' cannot perform '%s'", role, perm)
	}
	return nil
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

	// Navigation operations
	if h.navService != nil {
		switch op {
		case "navigationItems":
			return h.resolveNavigationItems(ctx, wsID)
		case "navigationItemsAll":
			return h.resolveNavigationItemsAll(ctx, wsID)
		case "createNavigationItem", "updateNavigationItem", "deleteNavigationItem", "reorderNavigationItems":
			if err := h.requirePermission(ctx, wsID, "navigation.manage"); err != nil {
				return nil, err
			}
			switch op {
			case "createNavigationItem":
				return h.resolveCreateNavigationItem(ctx, wsID, req.Variables)
			case "updateNavigationItem":
				return h.resolveUpdateNavigationItem(ctx, req.Variables)
			case "deleteNavigationItem":
				return h.resolveDeleteNavigationItem(ctx, req.Variables)
			case "reorderNavigationItems":
				return h.resolveReorderNavigationItems(ctx, req.Variables)
			}
		}
	}

	// i18n operations
	if h.i18nService != nil {
		switch op {
		case "languages", "translationsFlatMap", "translations", "translationStats":
			// Read operations — no role check
			switch op {
			case "languages":
				return h.resolveLanguages(ctx, wsID)
			case "translationsFlatMap":
				return h.resolveTranslationsFlatMap(ctx, wsID, req.Variables)
			case "translations":
				return h.resolveTranslations(ctx, wsID, req.Variables)
			case "translationStats":
				return h.resolveTranslationStats(ctx, wsID)
			}
		case "addLanguage", "updateLanguage", "removeLanguage", "upsertTranslation", "bulkUpsertTranslations":
			if err := h.requirePermission(ctx, wsID, "i18n.manage"); err != nil {
				return nil, err
			}
			switch op {
			case "addLanguage":
				return h.resolveAddLanguage(ctx, wsID, req.Variables)
			case "updateLanguage":
				return h.resolveUpdateLanguage(ctx, req.Variables)
			case "removeLanguage":
				return h.resolveRemoveLanguage(ctx, req.Variables)
			case "upsertTranslation":
				return h.resolveUpsertTranslation(ctx, wsID, req.Variables)
			case "bulkUpsertTranslations":
				return h.resolveBulkUpsertTranslations(ctx, wsID, req.Variables)
			}
		}
	}

	// Module definition operations
	if h.defStore != nil {
		switch op {
		case "moduleDefinitions", "industryTemplates", "onboardingStatus":
			// Read operations — no role check
			switch op {
			case "moduleDefinitions":
				return h.resolveModuleDefinitions(ctx)
			case "industryTemplates":
				return h.resolveIndustryTemplates(ctx)
			case "onboardingStatus":
				return h.resolveOnboardingStatus(ctx, wsID)
			}
		case "uninstallModule", "installTemplate", "generateModulePreview", "installModuleFromManifest":
			if err := h.requirePermission(ctx, wsID, "module.install"); err != nil {
				return nil, err
			}
			switch op {
			case "uninstallModule":
				return h.resolveUninstallModule(ctx, wsID, wsSchema, req.Variables)
			case "installTemplate":
				return h.resolveInstallTemplate(ctx, wsID, wsSchema, req.Variables)
			case "generateModulePreview":
				return h.resolveGenerateModulePreview(ctx, req.Variables)
			case "installModuleFromManifest":
				return h.resolveInstallModuleFromManifest(ctx, wsID, wsSchema, req.Variables)
			}
		}
	}

	// Channel operations (proxy to channels-gateway admin API)
	if h.channelService != nil {
		switch op {
		case "channels":
			return h.channelService.ListChannels(ctx, wsID.String())
		case "channelTypes":
			return h.channelService.ListChannelTypes(ctx)
		case "createChannel":
			if err := h.requirePermission(ctx, wsID, "settings.manage"); err != nil {
				return nil, err
			}
			input, _ := req.Variables["input"].(map[string]interface{})
			if input == nil {
				return nil, fmt.Errorf("createChannel: input is required")
			}
			return h.channelService.CreateChannel(ctx, wsID.String(), input)
		case "updateChannel":
			if err := h.requirePermission(ctx, wsID, "settings.manage"); err != nil {
				return nil, err
			}
			id, _ := req.Variables["id"].(string)
			input, _ := req.Variables["input"].(map[string]interface{})
			if id == "" || input == nil {
				return nil, fmt.Errorf("updateChannel: id and input are required")
			}
			return h.channelService.UpdateChannel(ctx, id, input)
		case "deleteChannel":
			if err := h.requirePermission(ctx, wsID, "settings.manage"); err != nil {
				return nil, err
			}
			id, _ := req.Variables["id"].(string)
			if id == "" {
				return nil, fmt.Errorf("deleteChannel: id is required")
			}
			return nil, h.channelService.DeleteChannel(ctx, id)
		case "testChannel":
			id, _ := req.Variables["id"].(string)
			if id == "" {
				return nil, fmt.Errorf("testChannel: id is required")
			}
			return h.channelService.TestChannel(ctx, id)
		case "startZaloQR":
			if err := h.requirePermission(ctx, wsID, "settings.manage"); err != nil {
				return nil, err
			}
			return h.channelService.StartZaloQR(ctx)
		case "pollZaloQR":
			sessionID, _ := req.Variables["sessionId"].(string)
			if sessionID == "" {
				return nil, fmt.Errorf("pollZaloQR: sessionId is required")
			}
			return h.channelService.PollZaloQR(ctx, sessionID)
		}
	}

	// Setting operations
	if h.settingService != nil {
		switch op {
		case "settingDefinitions", "settingValues", "settingValue":
			// Read operations — no role check
			switch op {
			case "settingDefinitions":
				return h.resolveSettingDefinitions(ctx, wsID, req.Variables)
			case "settingValues":
				return h.resolveSettingValues(ctx, wsID)
			case "settingValue":
				return h.resolveSettingValue(ctx, wsID, req.Variables)
			}
		case "updateSettingValue", "bulkUpdateSettingValues", "createSettingDefinition", "deleteSettingDefinition":
			if err := h.requirePermission(ctx, wsID, "settings.manage"); err != nil {
				return nil, err
			}
			switch op {
			case "updateSettingValue":
				return h.resolveUpdateSettingValue(ctx, wsID, req.Variables)
			case "bulkUpdateSettingValues":
				return h.resolveBulkUpdateSettingValues(ctx, wsID, req.Variables)
			case "createSettingDefinition":
				return h.resolveCreateSettingDefinition(ctx, wsID, req.Variables)
			case "deleteSettingDefinition":
				return h.resolveDeleteSettingDefinition(ctx, wsID, req.Variables)
			}
		}
	}

	switch op {
	case "objects":
		return h.resolveListObjects(ctx, wsID)
	case "object":
		return h.resolveGetObject(ctx, req.Variables)

	case "createOneObject":
		if err := h.requirePermission(ctx, wsID, "schema.create_object"); err != nil {
			return nil, err
		}
		return h.resolveCreateObject(ctx, wsID, wsSchema, req.Variables)
	case "updateOneObject":
		if err := h.requirePermission(ctx, wsID, "schema.modify_object"); err != nil {
			return nil, err
		}
		return h.resolveUpdateObject(ctx, req.Variables)
	case "deleteOneObject":
		if err := h.requirePermission(ctx, wsID, "schema.delete_object"); err != nil {
			return nil, err
		}
		return h.resolveDeleteObject(ctx, wsSchema, req.Variables)

	case "createOneField":
		if err := h.requirePermission(ctx, wsID, "schema.create_field"); err != nil {
			return nil, err
		}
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
		if err := h.requirePermission(ctx, wsID, "module.install"); err != nil {
			return nil, err
		}
		return h.resolveInstallModule(ctx, wsID, wsSchema, req.Variables)

	case "deactivateModule":
		if err := h.requirePermission(ctx, wsID, "module.deactivate"); err != nil {
			return nil, err
		}
		return h.resolveDeactivateModule(ctx, wsID, req.Variables)
	case "reactivateModule":
		if err := h.requirePermission(ctx, wsID, "module.deactivate"); err != nil {
			return nil, err
		}
		return h.resolveReactivateModule(ctx, wsID, req.Variables)
	case "availableModules":
		return h.resolveAvailableModules(ctx, wsID)

	// Permission operations
	case "permissionDefinitions":
		return h.resolvePermissionDefinitions(ctx, wsID)
	case "rolePermissions":
		return h.resolveRolePermissions(ctx, wsID)
	case "updateRolePermission":
		if err := h.requirePermission(ctx, wsID, "members.change_role"); err != nil {
			return nil, err
		}
		return h.resolveUpdateRolePermission(ctx, wsID, req.Variables)
	case "fieldPermissions":
		return h.resolveFieldPermissions(ctx, wsID, req.Variables)
	case "updateFieldPermission":
		if err := h.requirePermission(ctx, wsID, "schema.modify_object"); err != nil {
			return nil, err
		}
		return h.resolveUpdateFieldPermission(ctx, wsID, req.Variables)

	default:
		return nil, nil
	}
}

func (h *MetadataHandler) resolvePermissionDefinitions(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	// Start with hardcoded core permissions
	seen := make(map[string]bool)
	result := make([]map[string]interface{}, 0, len(permsvc.AllPermissions)+10)
	for _, p := range permsvc.AllPermissions {
		result = append(result, map[string]interface{}{
			"key": p.Key, "label": p.Label, "category": p.Category,
		})
		seen[p.Key] = true
	}

	// Append module-contributed permissions from DB
	rows, err := h.meta.Pool().Query(ctx,
		`SELECT key, label, description, category FROM metadata.permission_definition
		 WHERE workspace_id = $1 AND is_active = true ORDER BY category, key`, wsID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var key, label, category string
			var desc *string
			if err := rows.Scan(&key, &label, &desc, &category); err != nil {
				continue
			}
			if seen[key] {
				continue
			}
			entry := map[string]interface{}{
				"key": key, "label": label, "category": category,
			}
			if desc != nil {
				entry["description"] = *desc
			}
			result = append(result, entry)
			seen[key] = true
		}
	}

	return map[string]interface{}{
		"permissionDefinitions": result,
		"roles":                 permsvc.AllRoles,
	}, nil
}

func (h *MetadataHandler) resolveRolePermissions(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	if h.permService == nil {
		return nil, fmt.Errorf("permission service not configured")
	}
	perms, err := h.permService.ListForWorkspace(ctx, wsID)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(perms))
	for i, p := range perms {
		result[i] = map[string]interface{}{
			"role": p.Role, "permission": p.Permission, "allowed": p.Allowed,
		}
	}
	return map[string]interface{}{"rolePermissions": result}, nil
}

func (h *MetadataHandler) resolveUpdateRolePermission(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	if h.permService == nil {
		return nil, fmt.Errorf("permission service not configured")
	}
	role, _ := vars["role"].(string)
	permission, _ := vars["permission"].(string)
	allowed, _ := vars["allowed"].(bool)
	if role == "" || permission == "" {
		return nil, fmt.Errorf("role and permission are required")
	}
	if err := h.permService.Update(ctx, wsID, role, permission, allowed); err != nil {
		return nil, err
	}
	return map[string]interface{}{"updateRolePermission": map[string]interface{}{"success": true}}, nil
}

func (h *MetadataHandler) resolveFieldPermissions(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	objectName, _ := vars["object"].(string)
	if objectName == "" {
		return nil, fmt.Errorf("object name is required")
	}
	rows, err := h.meta.Pool().Query(ctx, `
		SELECT fm.name, fp.role, fp.can_read, fp.can_update
		FROM metadata.field_permission fp
		JOIN metadata.field_metadata fm ON fp.field_metadata_id = fm.id
		JOIN metadata.object_metadata om ON fm.object_metadata_id = om.id
		WHERE fp.workspace_id = $1 AND om.name_singular = $2 AND fm.is_active = true
		ORDER BY fm.name, fp.role
	`, wsID, objectName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var fieldName, role string
		var canRead, canUpdate bool
		if rows.Scan(&fieldName, &role, &canRead, &canUpdate) == nil {
			result = append(result, map[string]interface{}{
				"field": fieldName, "role": role, "canRead": canRead, "canUpdate": canUpdate,
			})
		}
	}
	return map[string]interface{}{"fieldPermissions": result}, nil
}

func (h *MetadataHandler) resolveUpdateFieldPermission(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	objectName, _ := vars["object"].(string)
	fieldName, _ := vars["field"].(string)
	role, _ := vars["role"].(string)
	canRead, hasRead := vars["canRead"].(bool)
	canUpdate, hasUpdate := vars["canUpdate"].(bool)
	if objectName == "" || fieldName == "" || role == "" {
		return nil, fmt.Errorf("object, field, and role are required")
	}

	// Look up field_metadata_id
	var fieldID uuid.UUID
	err := h.meta.Pool().QueryRow(ctx, `
		SELECT fm.id FROM metadata.field_metadata fm
		JOIN metadata.object_metadata om ON fm.object_metadata_id = om.id
		WHERE om.workspace_id = $1 AND om.name_singular = $2 AND fm.name = $3
	`, wsID, objectName, fieldName).Scan(&fieldID)
	if err != nil {
		return nil, fmt.Errorf("field %s.%s not found", objectName, fieldName)
	}

	if !hasRead {
		canRead = true
	}
	if !hasUpdate {
		canUpdate = true
	}

	_, err = h.meta.Pool().Exec(ctx, `
		INSERT INTO metadata.field_permission (workspace_id, field_metadata_id, role, can_read, can_update, updated_at)
		VALUES ($1, $2, $3, $4, $5, now())
		ON CONFLICT (workspace_id, field_metadata_id, role)
		DO UPDATE SET can_read = $4, can_update = $5, updated_at = now()`,
		wsID, fieldID, role, canRead, canUpdate)
	if err != nil {
		return nil, fmt.Errorf("update field permission: %w", err)
	}

	// Invalidate config cache
	h.meta.Pool().Exec(ctx, "UPDATE core.workspace SET metadata_version = metadata_version + 1, updated_at = now() WHERE id = $1", wsID)

	return map[string]interface{}{"updateFieldPermission": map[string]interface{}{"success": true}}, nil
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
	allModules := []string{"crm", "hrm", "project", "finance", "inventory", "document", "helpdesk", "procurement", "marketing", "tasks", "notes"}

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

	var manifest *module.ModuleManifest
	if h.defStore != nil {
		m, _, err := h.defStore.LoadModule(ctx, moduleName)
		if err != nil {
			return nil, fmt.Errorf("module %s not found: %w", moduleName, err)
		}
		manifest = m
	} else {
		m, err := module.LoadBuiltinModule(moduleName)
		if err != nil {
			return nil, fmt.Errorf("module %s not found: %w", moduleName, err)
		}
		manifest = m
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

	// Build object lookup maps for relation resolution
	objectByID := make(map[uuid.UUID]*models.ObjectMetadata, len(objects))
	for i := range objects {
		objectByID[objects[i].ID] = &objects[i]
	}

	// Load all relations in this workspace for enriching RELATION fields
	type relationInfo struct {
		SourceObjectID uuid.UUID
		SourceFieldID  uuid.UUID
		TargetObjectID uuid.UUID
	}
	relationsByFieldID := map[uuid.UUID]relationInfo{}
	relRows, relErr := h.meta.Pool().Query(ctx, `
		SELECT rm.source_field_metadata_id, rm.source_object_metadata_id, rm.target_object_metadata_id
		FROM metadata.relation_metadata rm
		JOIN metadata.object_metadata om ON om.id = rm.source_object_metadata_id
		WHERE om.workspace_id = $1
	`, wsID)
	if relErr == nil {
		defer relRows.Close()
		for relRows.Next() {
			var ri relationInfo
			var fieldID uuid.UUID
			if relRows.Scan(&fieldID, &ri.SourceObjectID, &ri.TargetObjectID) == nil {
				relationsByFieldID[fieldID] = ri
			}
		}
	}

	// First pass: load all fields for all objects to build field name lookup
	fieldNameByID := map[uuid.UUID]string{}
	allFields := make(map[uuid.UUID][]models.FieldMetadata, len(objects))
	for _, o := range objects {
		fields, _ := h.meta.ListFields(ctx, o.ID)
		allFields[o.ID] = fields
		for _, f := range fields {
			fieldNameByID[f.ID] = f.Name
		}
	}

	// Second pass: build response edges with enriched relation info
	edges := make([]map[string]interface{}, len(objects))
	for i, o := range objects {
		fields := allFields[o.ID]

		fieldEdges := make([]map[string]interface{}, len(fields))
		for j, f := range fields {
			fieldNode := map[string]interface{}{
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
			}

			// Enrich RELATION fields with target object info
			if f.Type == "RELATION" {
				if ri, ok := relationsByFieldID[f.ID]; ok {
					if targetObj, ok := objectByID[ri.TargetObjectID]; ok {
						// Resolve target object's label field name
						targetLabelField := "name" // default fallback
						if targetObj.LabelIdentifierFieldMetadataID != nil {
							if name, ok := fieldNameByID[*targetObj.LabelIdentifierFieldMetadataID]; ok {
								targetLabelField = name
							}
						}
						fieldNode["relationDefinition"] = map[string]interface{}{
							"targetObject": map[string]interface{}{
								"id":           targetObj.ID,
								"nameSingular": targetObj.NameSingular,
								"namePlural":   targetObj.NamePlural,
								"labelSingular": targetObj.LabelSingular,
								"labelPlural":  targetObj.LabelPlural,
								"labelField":   targetLabelField,
							},
							"sourceFieldId": f.ID,
						}
					}
				}
			}

			fieldEdges[j] = map[string]interface{}{
				"node":   fieldNode,
				"cursor": f.ID.String(),
			}
		}

		// Resolve this object's label field name
		labelField := "name"
		if o.LabelIdentifierFieldMetadataID != nil {
			if name, ok := fieldNameByID[*o.LabelIdentifierFieldMetadataID]; ok {
				labelField = name
			}
		}

		edges[i] = map[string]interface{}{
			"node": map[string]interface{}{
				"id":                             o.ID,
				"nameSingular":                   o.NameSingular,
				"namePlural":                     o.NamePlural,
				"labelSingular":                  o.LabelSingular,
				"labelPlural":                    o.LabelPlural,
				"description":                    o.Description,
				"icon":                            o.Icon,
				"isCustom":                        o.IsCustom,
				"isActive":                        o.IsActive,
				"isSystem":                        o.IsSystem,
				"isRemote":                        o.IsRemote,
				"isSearchable":                    o.IsSearchable,
				"isLabelSyncedWithName":           o.IsLabelSyncedWithName,
				"labelIdentifierFieldMetadataId":  o.LabelIdentifierFieldMetadataID,
				"labelField":                      labelField,
				"moduleName":                      o.ModuleName,
				"createdAt":                        o.CreatedAt,
				"updatedAt":                        o.UpdatedAt,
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

// ============================================================
// Navigation resolvers
// ============================================================

func (h *MetadataHandler) resolveNavigationItems(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	role := auth.RoleFromCtx(ctx)
	if role == "" {
		role = "member"
	}
	items, err := h.navService.List(ctx, wsID, role)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(items))
	for i, item := range items {
		result[i] = map[string]interface{}{
			"id":           item.ID,
			"key":          item.Key,
			"labelKey":     item.LabelKey,
			"icon":         item.Icon,
			"route":        item.Route,
			"parentId":     item.ParentID,
			"displayOrder": item.DisplayOrder,
			"roleFilter":   item.RoleFilter,
			"sourceModule": item.SourceModule,
			"isActive":     item.IsActive,
		}
	}
	return map[string]interface{}{"navigationItems": result}, nil
}

func (h *MetadataHandler) resolveNavigationItemsAll(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	items, err := h.navService.ListAll(ctx, wsID)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(items))
	for i, item := range items {
		result[i] = map[string]interface{}{
			"id":           item.ID,
			"key":          item.Key,
			"labelKey":     item.LabelKey,
			"icon":         item.Icon,
			"route":        item.Route,
			"parentId":     item.ParentID,
			"displayOrder": item.DisplayOrder,
			"roleFilter":   item.RoleFilter,
			"sourceModule": item.SourceModule,
			"isActive":     item.IsActive,
		}
	}
	return map[string]interface{}{"navigationItemsAll": result}, nil
}

func (h *MetadataHandler) resolveCreateNavigationItem(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})
	item := navsvc.NavigationItem{
		WorkspaceID:  wsID,
		Key:          strVal(input, "key"),
		LabelKey:     strVal(input, "labelKey"),
		Icon:         strPtrVal(input, "icon"),
		Route:        strPtrVal(input, "route"),
		DisplayOrder: intVal(input, "displayOrder"),
		RoleFilter:   strValOr(input, "roleFilter", "member"),
	}
	if pidStr, ok := input["parentId"].(string); ok {
		pid, _ := uuid.Parse(pidStr)
		item.ParentID = &pid
	}
	created, err := h.navService.Create(ctx, item)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"createNavigationItem": map[string]interface{}{"id": created.ID, "key": created.Key}}, nil
}

func (h *MetadataHandler) resolveUpdateNavigationItem(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}
	input, _ := vars["input"].(map[string]interface{})
	item := navsvc.NavigationItem{
		LabelKey:     strVal(input, "labelKey"),
		Icon:         strPtrVal(input, "icon"),
		Route:        strPtrVal(input, "route"),
		DisplayOrder: intVal(input, "displayOrder"),
		RoleFilter:   strValOr(input, "roleFilter", "member"),
		IsActive:     true,
	}
	if v, ok := input["isActive"].(bool); ok {
		item.IsActive = v
	}
	updated, err := h.navService.Update(ctx, id, item)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"updateNavigationItem": map[string]interface{}{"id": updated.ID}}, nil
}

func (h *MetadataHandler) resolveDeleteNavigationItem(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}
	if err := h.navService.Delete(ctx, id); err != nil {
		return nil, err
	}
	return map[string]interface{}{"deleteNavigationItem": map[string]interface{}{"success": true}}, nil
}

func (h *MetadataHandler) resolveReorderNavigationItems(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	itemsRaw, _ := vars["items"].([]interface{})
	var items []navsvc.OrderInput
	for _, raw := range itemsRaw {
		m, _ := raw.(map[string]interface{})
		idStr, _ := m["id"].(string)
		id, _ := uuid.Parse(idStr)
		items = append(items, navsvc.OrderInput{ID: id, DisplayOrder: intVal(m, "displayOrder")})
	}
	if err := h.navService.Reorder(ctx, items); err != nil {
		return nil, err
	}
	return map[string]interface{}{"reorderNavigationItems": map[string]interface{}{"success": true}}, nil
}

// ============================================================
// i18n resolvers
// ============================================================

func (h *MetadataHandler) resolveLanguages(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	langs, err := h.i18nService.ListLanguages(ctx, wsID)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(langs))
	for i, l := range langs {
		result[i] = map[string]interface{}{
			"id":          l.ID,
			"code":        l.Code,
			"label":       l.Label,
			"nativeLabel": l.NativeLabel,
			"direction":   l.Direction,
			"isDefault":   l.IsDefault,
			"isActive":    l.IsActive,
		}
	}
	return map[string]interface{}{"languages": result}, nil
}

func (h *MetadataHandler) resolveTranslationsFlatMap(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	langCode, _ := vars["langCode"].(string)
	if langCode == "" {
		langCode = "en"
	}
	flatMap, err := h.i18nService.GetTranslationsFlatMap(ctx, wsID, langCode)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"translationsFlatMap": flatMap}, nil
}

func (h *MetadataHandler) resolveTranslations(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	langCode, _ := vars["langCode"].(string)
	namespace, _ := vars["namespace"].(string)
	translations, err := h.i18nService.ListTranslations(ctx, wsID, langCode, namespace)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(translations))
	for i, t := range translations {
		result[i] = map[string]interface{}{
			"namespace":  t.Namespace,
			"key":        t.Key,
			"value":      t.Value,
			"source":     t.Source,
			"isVerified": t.IsVerified,
		}
	}
	return map[string]interface{}{"translations": result}, nil
}

func (h *MetadataHandler) resolveTranslationStats(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	stats, err := h.i18nService.GetTranslationStats(ctx, wsID)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(stats))
	for i, s := range stats {
		result[i] = map[string]interface{}{
			"langCode":        s.LangCode,
			"totalKeys":       s.TotalKeys,
			"translatedKeys":  s.TranslatedKeys,
			"verifiedKeys":    s.VerifiedKeys,
			"coveragePercent": s.CoveragePercent,
		}
	}
	return map[string]interface{}{"translationStats": result}, nil
}

func (h *MetadataHandler) resolveAddLanguage(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})
	lang := i18nsvc.Language{
		WorkspaceID: wsID,
		Code:        strVal(input, "code"),
		Label:       strVal(input, "label"),
		NativeLabel: strPtrVal(input, "nativeLabel"),
		Direction:   strValOr(input, "direction", "ltr"),
		IsDefault:   boolVal(input, "isDefault"),
	}
	created, err := h.i18nService.AddLanguage(ctx, lang)
	if err != nil {
		return nil, err
	}
	autoTranslate := boolVal(input, "autoTranslate")
	status := "none"
	if autoTranslate && h.autoTranslateSvc != nil {
		status = "in_progress"
		go func() {
			bgCtx := context.Background()
			if err := h.autoTranslateSvc.TranslateAllForLanguage(bgCtx, wsID, created.Code); err != nil {
				fmt.Printf("Auto-translate error for %s: %v\n", created.Code, err)
			}
		}()
	}
	return map[string]interface{}{"addLanguage": map[string]interface{}{
		"id":                  created.ID,
		"code":                created.Code,
		"label":               created.Label,
		"autoTranslateStatus": status,
	}}, nil
}

func (h *MetadataHandler) resolveUpdateLanguage(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}
	input, _ := vars["input"].(map[string]interface{})
	lang := i18nsvc.Language{
		Label:       strVal(input, "label"),
		NativeLabel: strPtrVal(input, "nativeLabel"),
		Direction:   strValOr(input, "direction", "ltr"),
		IsDefault:   boolVal(input, "isDefault"),
		IsActive:    true,
	}
	if v, ok := input["isActive"].(bool); ok {
		lang.IsActive = v
	}
	updated, err := h.i18nService.UpdateLanguage(ctx, id, lang)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"updateLanguage": map[string]interface{}{"id": updated.ID, "isDefault": updated.IsDefault, "isActive": updated.IsActive}}, nil
}

func (h *MetadataHandler) resolveRemoveLanguage(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}
	deleted, err := h.i18nService.RemoveLanguage(ctx, id)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"removeLanguage": map[string]interface{}{"success": true, "deletedTranslationCount": deleted}}, nil
}

func (h *MetadataHandler) resolveUpsertTranslation(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})
	t := i18nsvc.Translation{
		WorkspaceID: wsID,
		Namespace:   strVal(input, "namespace"),
		Key:         strVal(input, "key"),
		LangCode:    strVal(input, "langCode"),
		Value:       strVal(input, "value"),
		Source:      "human",
		IsVerified:  boolVal(input, "isVerified"),
	}
	result, err := h.i18nService.UpsertTranslation(ctx, t)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"upsertTranslation": map[string]interface{}{
		"namespace": result.Namespace, "key": result.Key, "langCode": result.LangCode,
		"value": result.Value, "source": result.Source, "isVerified": result.IsVerified,
	}}, nil
}

func (h *MetadataHandler) resolveBulkUpsertTranslations(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	langCode, _ := vars["langCode"].(string)
	source, _ := vars["source"].(string)
	if source == "" {
		source = "human"
	}
	translationsRaw, _ := vars["translations"].([]interface{})
	translations := make(map[string]string)
	namespace := "core"
	for _, raw := range translationsRaw {
		m, _ := raw.(map[string]interface{})
		k, _ := m["key"].(string)
		v, _ := m["value"].(string)
		if ns, ok := m["namespace"].(string); ok && ns != "" {
			namespace = ns
		}
		translations[k] = v
	}
	inserted, updated, skipped, err := h.i18nService.BulkUpsertTranslations(ctx, wsID, langCode, translations, namespace, source)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"bulkUpsertTranslations": map[string]interface{}{
		"insertedCount": inserted, "updatedCount": updated, "skippedCount": skipped,
	}}, nil
}

// ============================================================
// Settings resolvers
// ============================================================

func (h *MetadataHandler) resolveSettingDefinitions(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	category, _ := vars["category"].(string)
	defs, err := h.settingService.ListDefinitions(ctx, wsID, category)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(defs))
	for i, d := range defs {
		result[i] = map[string]interface{}{
			"id":             d.ID,
			"category":       d.Category,
			"key":            d.Key,
			"labelKey":       d.LabelKey,
			"descriptionKey": d.DescriptionKey,
			"inputType":      d.InputType,
			"options":        d.Options,
			"defaultValue":   d.DefaultValue,
			"validation":     d.Validation,
			"displayOrder":   d.DisplayOrder,
			"sourceModule":   d.SourceModule,
		}
	}
	return map[string]interface{}{"settingDefinitions": result}, nil
}

func (h *MetadataHandler) resolveSettingValues(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	values, err := h.settingService.GetAllValues(ctx, wsID)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(values))
	for i, v := range values {
		result[i] = map[string]interface{}{
			"settingKey": v.SettingKey,
			"value":      v.Value,
			"updatedAt":  v.UpdatedAt,
			"updatedBy":  v.UpdatedBy,
		}
	}
	return map[string]interface{}{"settingValues": result}, nil
}

func (h *MetadataHandler) resolveSettingValue(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	key, _ := vars["key"].(string)
	v, err := h.settingService.GetValue(ctx, wsID, key)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"settingValue": map[string]interface{}{
		"settingKey": v.SettingKey, "value": v.Value,
	}}, nil
}

func (h *MetadataHandler) resolveUpdateSettingValue(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	key, _ := vars["key"].(string)
	value, _ := vars["value"].(string)
	userID, _ := uuid.Parse(auth.UserIDFromCtx(ctx))
	v, err := h.settingService.UpdateValue(ctx, wsID, key, value, userID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"updateSettingValue": map[string]interface{}{
		"settingKey": v.SettingKey, "value": v.Value,
	}}, nil
}

func (h *MetadataHandler) resolveBulkUpdateSettingValues(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	settingsRaw, _ := vars["settings"].([]interface{})
	settings := make(map[string]string)
	for _, raw := range settingsRaw {
		m, _ := raw.(map[string]interface{})
		k, _ := m["key"].(string)
		v, _ := m["value"].(string)
		settings[k] = v
	}
	userID, _ := uuid.Parse(auth.UserIDFromCtx(ctx))
	count, err := h.settingService.BulkUpdateValues(ctx, wsID, settings, userID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"bulkUpdateSettingValues": map[string]interface{}{"updatedCount": count}}, nil
}

func (h *MetadataHandler) resolveCreateSettingDefinition(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})
	var options *json.RawMessage
	if o, ok := input["options"]; ok {
		b, _ := json.Marshal(o)
		raw := json.RawMessage(b)
		options = &raw
	}
	def := settingsvc.Definition{
		WorkspaceID:    wsID,
		Category:       strVal(input, "category"),
		Key:            strVal(input, "key"),
		LabelKey:       strVal(input, "labelKey"),
		DescriptionKey: strPtrVal(input, "descriptionKey"),
		InputType:      strVal(input, "inputType"),
		Options:        options,
		DefaultValue:   strPtrVal(input, "defaultValue"),
		DisplayOrder:   intVal(input, "displayOrder"),
		SourceModule:   strPtrVal(input, "sourceModule"),
	}
	created, err := h.settingService.CreateDefinition(ctx, def)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"createSettingDefinition": map[string]interface{}{"id": created.ID, "key": created.Key}}, nil
}

func (h *MetadataHandler) resolveIndustryTemplates(ctx context.Context) (interface{}, error) {
	templates := module.GetIndustryTemplates()
	result := make([]map[string]interface{}, len(templates))
	for i, t := range templates {
		result[i] = map[string]interface{}{
			"key":         t.Key,
			"label":       t.Label,
			"description": t.Description,
			"icon":        t.Icon,
			"modules":     t.Modules,
		}
	}
	return map[string]interface{}{"industryTemplates": result}, nil
}

func (h *MetadataHandler) resolveInstallTemplate(ctx context.Context, wsID uuid.UUID, schema string, vars map[string]interface{}) (interface{}, error) {
	templateKey, _ := vars["template"].(string)
	if templateKey == "" {
		return nil, fmt.Errorf("template key is required")
	}

	// Find the template
	var tmpl *module.IndustryTemplate
	for _, t := range module.GetIndustryTemplates() {
		if t.Key == templateKey {
			tmpl = &t
			break
		}
	}
	if tmpl == nil {
		return nil, fmt.Errorf("template %s not found", templateKey)
	}

	// Install each module in the template
	installed := []string{}
	skipped := []string{}
	for _, modName := range tmpl.Modules {
		// Check if already installed
		var count int
		h.meta.Pool().QueryRow(ctx,
			`SELECT COUNT(*) FROM metadata.module_installation WHERE workspace_id = $1 AND module_name = $2`,
			wsID, modName).Scan(&count)
		if count > 0 {
			skipped = append(skipped, modName)
			continue
		}

		manifest, _, err := h.defStore.LoadModule(ctx, modName)
		if err != nil {
			skipped = append(skipped, modName)
			continue
		}
		if err := h.registry.Install(ctx, wsID, schema, manifest); err != nil {
			skipped = append(skipped, modName)
			continue
		}
		installed = append(installed, modName)
	}

	return map[string]interface{}{"installTemplate": map[string]interface{}{
		"template":  templateKey,
		"installed": installed,
		"skipped":   skipped,
		"message":   fmt.Sprintf("Installed %d modules, skipped %d (already installed)", len(installed), len(skipped)),
	}}, nil
}

func (h *MetadataHandler) resolveOnboardingStatus(ctx context.Context, wsID uuid.UUID) (interface{}, error) {
	var moduleCount int
	h.meta.Pool().QueryRow(ctx,
		`SELECT COUNT(*) FROM metadata.module_installation WHERE workspace_id = $1 AND is_active = true`,
		wsID).Scan(&moduleCount)

	return map[string]interface{}{"onboardingStatus": map[string]interface{}{
		"hasModules":   moduleCount > 0,
		"moduleCount":  moduleCount,
		"needsOnboarding": moduleCount == 0,
	}}, nil
}

func (h *MetadataHandler) resolveModuleDefinitions(ctx context.Context) (interface{}, error) {
	defs, err := h.defStore.ListDefinitions(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(defs))
	for i, d := range defs {
		// Count objects in the manifest
		var manifest module.ModuleManifest
		json.Unmarshal(d.Definition, &manifest)
		result[i] = map[string]interface{}{
			"id":          d.ID,
			"name":        d.Name,
			"version":     d.Version,
			"description": d.Description,
			"icon":        d.Icon,
			"source":      d.Source,
			"isActive":    d.IsActive,
			"objectCount": len(manifest.Objects),
		}
	}
	return map[string]interface{}{"moduleDefinitions": result}, nil
}

func (h *MetadataHandler) resolveUninstallModule(ctx context.Context, wsID uuid.UUID, wsSchema string, vars map[string]interface{}) (interface{}, error) {
	moduleName, _ := vars["module"].(string)
	if moduleName == "" {
		return nil, fmt.Errorf("module name is required")
	}

	// Check source — builtin modules cannot be uninstalled
	var source string
	err := h.defStore.Pool().QueryRow(ctx,
		`SELECT source FROM metadata.module_definition WHERE name = $1`, moduleName).Scan(&source)
	if err == nil && source == "builtin" {
		return nil, fmt.Errorf("builtin modules cannot be uninstalled, only deactivated")
	}

	// Check for cross-module dependencies: other modules' relations targeting this module's objects
	depRows, err := h.meta.Pool().Query(ctx, `
		SELECT DISTINCT om_src.module_name
		FROM metadata.relation_metadata rm
		JOIN metadata.object_metadata om_src ON rm.source_object_metadata_id = om_src.id
		JOIN metadata.object_metadata om_tgt ON rm.target_object_metadata_id = om_tgt.id
		WHERE om_tgt.workspace_id = $1
		  AND om_tgt.module_name = $2
		  AND om_src.module_name != $2
		  AND om_src.is_active = true
	`, wsID, moduleName)
	if err != nil {
		return nil, fmt.Errorf("query dependencies: %w", err)
	}
	var depModules []string
	for depRows.Next() {
		var dep string
		if depRows.Scan(&dep) == nil {
			depModules = append(depModules, dep)
		}
	}
	depRows.Close()
	force, _ := vars["force"].(bool)
	if len(depModules) > 0 && !force {
		return nil, fmt.Errorf("module %s has dependencies from: %v. Use force=true to uninstall anyway", moduleName, depModules)
	}

	// Collect object table names BEFORE deleting metadata
	objRows, err := h.meta.Pool().Query(ctx,
		`SELECT name_singular FROM metadata.object_metadata WHERE workspace_id = $1 AND module_name = $2`, wsID, moduleName)
	if err != nil {
		return nil, fmt.Errorf("query objects: %w", err)
	}
	var tableNames []string
	for objRows.Next() {
		var name string
		if objRows.Scan(&name) == nil {
			tableNames = append(tableNames, module.CamelToSnake(name))
		}
	}
	objRows.Close()

	// Delete relations involving this module's objects
	h.meta.Pool().Exec(ctx, `
		DELETE FROM metadata.relation_metadata WHERE id IN (
			SELECT rm.id FROM metadata.relation_metadata rm
			JOIN metadata.object_metadata om ON rm.source_object_metadata_id = om.id OR rm.target_object_metadata_id = om.id
			WHERE om.workspace_id = $1 AND om.module_name = $2
		)`, wsID, moduleName)

	// Delete metadata records
	h.meta.Pool().Exec(ctx, `DELETE FROM metadata.field_metadata WHERE workspace_id = $1 AND module_name = $2`, wsID, moduleName)
	h.meta.Pool().Exec(ctx, `DELETE FROM metadata.object_metadata WHERE workspace_id = $1 AND module_name = $2`, wsID, moduleName)
	h.meta.Pool().Exec(ctx, `DELETE FROM metadata.navigation_item WHERE workspace_id = $1 AND source_module = $2`, wsID, moduleName)
	h.meta.Pool().Exec(ctx, `DELETE FROM metadata.translation WHERE workspace_id = $1 AND namespace = $2`, wsID, moduleName)
	h.meta.Pool().Exec(ctx, `DELETE FROM metadata.setting_definition WHERE workspace_id = $1 AND source_module = $2`, wsID, moduleName)
	h.meta.Pool().Exec(ctx, `DELETE FROM metadata.setting_value WHERE workspace_id = $1 AND key LIKE $2`, wsID, moduleName+".%")
	h.meta.Pool().Exec(ctx, `DELETE FROM metadata.workflow_node_type WHERE workspace_id = $1 AND module_name = $2`, wsID, moduleName)
	h.meta.Pool().Exec(ctx, `DELETE FROM metadata.module_installation WHERE workspace_id = $1 AND module_name = $2`, wsID, moduleName)

	// Drop workspace tables for this module's objects
	for _, tbl := range tableNames {
		sql := fmt.Sprintf(`DROP TABLE IF EXISTS %q.%q CASCADE`, wsSchema, tbl)
		if _, err := h.meta.Pool().Exec(ctx, sql); err != nil {
			log.Printf("Warning: failed to drop table %s.%s: %v", wsSchema, tbl, err)
		}
	}

	// Bump metadata version
	h.meta.Pool().Exec(ctx, "UPDATE core.workspace SET metadata_version = metadata_version + 1, updated_at = now() WHERE id = $1", wsID)

	// Delete the module definition if it's AI-created
	if source != "builtin" {
		h.defStore.DeleteDefinition(ctx, moduleName)
	}

	return map[string]interface{}{"uninstallModule": map[string]interface{}{"success": true}}, nil
}

func (h *MetadataHandler) resolveDeleteSettingDefinition(ctx context.Context, wsID uuid.UUID, vars map[string]interface{}) (interface{}, error) {
	key, _ := vars["key"].(string)
	if err := h.settingService.DeleteDefinition(ctx, wsID, key); err != nil {
		return nil, err
	}
	return map[string]interface{}{"deleteSettingDefinition": map[string]interface{}{"success": true}}, nil
}

func (h *MetadataHandler) resolveGenerateModulePreview(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	if h.moduleCreator == nil {
		return nil, fmt.Errorf("AI module creation is not configured")
	}
	description, _ := vars["description"].(string)
	if description == "" {
		return nil, fmt.Errorf("description is required")
	}
	name, _ := vars["name"].(string)

	manifest, err := h.moduleCreator.GenerateManifest(ctx, description, name)
	if err != nil {
		return nil, fmt.Errorf("generate preview: %w", err)
	}

	// Build preview response
	objects := make([]map[string]interface{}, len(manifest.Objects))
	for i, obj := range manifest.Objects {
		fields := make([]map[string]interface{}, len(obj.Fields))
		for j, f := range obj.Fields {
			fields[j] = map[string]interface{}{
				"name": f.Name, "label": f.Label, "type": f.Type,
			}
		}
		objects[i] = map[string]interface{}{
			"nameSingular": obj.NameSingular, "namePlural": obj.NamePlural,
			"labelSingular": obj.LabelSingular, "labelPlural": obj.LabelPlural,
			"description": obj.Description, "icon": obj.Icon,
			"fields": fields, "fieldCount": len(obj.Fields),
		}
	}
	relations := make([]map[string]interface{}, len(manifest.Relations))
	for i, r := range manifest.Relations {
		relations[i] = map[string]interface{}{
			"type": r.Type, "sourceObject": r.SourceObject,
			"sourceField": r.SourceField, "targetObject": r.TargetObject,
		}
	}

	// Serialize manifest for later install
	manifestJSON, _ := json.Marshal(manifest)

	return map[string]interface{}{"generateModulePreview": map[string]interface{}{
		"name": manifest.Name, "description": manifest.Description,
		"objects": objects, "relations": relations, "objectCount": len(manifest.Objects),
		"manifest": string(manifestJSON),
	}}, nil
}

func (h *MetadataHandler) resolveInstallModuleFromManifest(ctx context.Context, wsID uuid.UUID, wsSchema string, vars map[string]interface{}) (interface{}, error) {
	manifestStr, _ := vars["manifest"].(string)
	if manifestStr == "" {
		return nil, fmt.Errorf("manifest JSON is required")
	}

	var manifest module.ModuleManifest
	if err := json.Unmarshal([]byte(manifestStr), &manifest); err != nil {
		return nil, fmt.Errorf("invalid manifest: %w", err)
	}

	if len(manifest.Objects) > 10 {
		return nil, fmt.Errorf("module has %d objects (max 10)", len(manifest.Objects))
	}

	// Save definition to DB
	if err := h.defStore.SaveDefinition(ctx, manifest.Name, manifest.Version, manifest.Description, manifest.Icon, &manifest, "ai"); err != nil {
		return nil, fmt.Errorf("save definition: %w", err)
	}

	// Install (registry.Install already bumps metadata_version)
	if err := h.registry.Install(ctx, wsID, wsSchema, &manifest); err != nil {
		h.defStore.DeleteDefinition(ctx, manifest.Name)
		return nil, fmt.Errorf("install module: %w", err)
	}

	return map[string]interface{}{"installModuleFromManifest": map[string]interface{}{
		"success": true, "module": manifest.Name,
	}}, nil
}

