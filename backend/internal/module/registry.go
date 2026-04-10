package module

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"bpms/internal/engine/entity"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Registry manages module installation and lifecycle.
type Registry struct {
	pool         *pgxpool.Pool
	tableManager *entity.TableManager
}

// NewRegistry creates a new module registry.
func NewRegistry(pool *pgxpool.Pool, tableManager *entity.TableManager) *Registry {
	return &Registry{pool: pool, tableManager: tableManager}
}

// Install installs a module into a workspace:
// 1. Insert object_metadata + field_metadata for each object
// 2. Create real DB tables via table_manager
// 3. Insert relation_metadata and add FK constraints
// 4. Record the installation
// 5. Bump metadata_version
func (r *Registry) Install(ctx context.Context, workspaceID uuid.UUID, schema string, manifest *ModuleManifest) error {
	log.Printf("Installing module %s v%s into workspace %s", manifest.Name, manifest.Version, workspaceID)

	// Re-install is idempotent: the existing installation row (if any) is
	// surfaced in the log but does NOT veto the flow. Every phase below uses
	// UPSERT/ON CONFLICT DO NOTHING so re-running is safe and also picks up
	// any manifest drift (new fields, nav items, translations, starter rows).
	var existingCount int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM metadata.module_installation WHERE workspace_id = $1 AND module_name = $2`,
		workspaceID, manifest.Name).Scan(&existingCount); err != nil {
		return fmt.Errorf("check existing installation: %w", err)
	}
	if existingCount > 0 {
		log.Printf("  Module %s already installed — re-syncing manifest", manifest.Name)
	}

	// Create workspace schema if needed
	if err := r.tableManager.CreateSchema(ctx, schema); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}

	// Track object name → metadata ID for relation resolution
	objectIDs := make(map[string]uuid.UUID)
	// Track object:field → field metadata ID for relation resolution
	fieldIDs := make(map[string]uuid.UUID)

	// Phase 1: Insert metadata and create tables
	for _, obj := range manifest.Objects {
		objID := uuid.New()
		objectIDs[obj.NameSingular] = objID

		// Upsert object_metadata (object may already exist from a previous module, e.g. note was in CRM)
		err := r.pool.QueryRow(ctx, `
			INSERT INTO metadata.object_metadata
				(id, workspace_id, name_singular, name_plural, label_singular, label_plural,
				 description, icon, is_custom, is_active, is_system, is_searchable,
				 module_name, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, false, true, true, $9, $10, now(), now())
			ON CONFLICT (workspace_id, name_singular) DO UPDATE SET
				label_singular = EXCLUDED.label_singular, label_plural = EXCLUDED.label_plural,
				description = EXCLUDED.description, icon = EXCLUDED.icon,
				is_searchable = EXCLUDED.is_searchable, module_name = EXCLUDED.module_name,
				is_active = true, updated_at = now()
			RETURNING id
		`, objID, workspaceID, obj.NameSingular, obj.NamePlural,
			obj.LabelSingular, obj.LabelPlural, obj.Description, obj.Icon,
			obj.IsSearchable, manifest.Name).Scan(&objID)
		if err != nil {
			return fmt.Errorf("insert object metadata %s: %w", obj.NameSingular, err)
		}
		objectIDs[obj.NameSingular] = objID

		// Upsert system "id" field (needed as relation target)
		idFieldID := uuid.New()
		err = r.pool.QueryRow(ctx, `
			INSERT INTO metadata.field_metadata
				(id, workspace_id, object_metadata_id, name, label, type,
				 is_custom, is_active, is_system, is_nullable, is_unique,
				 module_name, created_at, updated_at)
			VALUES ($1, $2, $3, 'id', 'ID', 'UUID', false, true, true, false, true, $4, now(), now())
			ON CONFLICT (object_metadata_id, name) DO UPDATE SET module_name = EXCLUDED.module_name, updated_at = now()
			RETURNING id
		`, idFieldID, workspaceID, objID, manifest.Name).Scan(&idFieldID)
		if err != nil {
			return fmt.Errorf("insert id field for %s: %w", obj.NameSingular, err)
		}
		fieldIDs[obj.NameSingular+":id"] = idFieldID

		// Insert field_metadata for each field
		var tableDefs []entity.FieldDef
		for _, f := range obj.Fields {
			fID := uuid.New()
			fieldKey := obj.NameSingular + ":" + f.Name
			fieldIDs[fieldKey] = fID

			err := r.pool.QueryRow(ctx, `
				INSERT INTO metadata.field_metadata
					(id, workspace_id, object_metadata_id, name, label, type,
					 description, icon, is_custom, is_active, is_system, is_nullable, is_unique,
					 options, settings, module_name, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, false, true, $9, $10, $11, $12, $13, $14, now(), now())
				ON CONFLICT (object_metadata_id, name) DO UPDATE SET
					label = EXCLUDED.label, type = EXCLUDED.type,
					description = EXCLUDED.description, icon = EXCLUDED.icon,
					is_nullable = EXCLUDED.is_nullable, is_unique = EXCLUDED.is_unique,
					options = EXCLUDED.options, settings = EXCLUDED.settings,
					module_name = EXCLUDED.module_name, updated_at = now()
				RETURNING id
			`, fID, workspaceID, objID, f.Name, f.Label, f.Type,
				nilStr(f.Description), nilStr(f.Icon), f.IsSystem, f.IsNullable, f.IsUnique,
				jsonbOrNil(f.Options), jsonbOrNil(f.Settings), manifest.Name).Scan(&fID)
			if err != nil {
				return fmt.Errorf("insert field metadata %s.%s: %w", obj.NameSingular, f.Name, err)
			}
			fieldIDs[fieldKey] = fID

			tableDefs = append(tableDefs, entity.FieldDef{
				Name:     f.Name,
				Column:   CamelToSnake(f.Name),
				Type:     f.Type,
				Nullable: f.IsNullable,
				Unique:   f.IsUnique,
			})
		}

		// Create or update the real DB table (snake_case table name)
		// CreateTable uses IF NOT EXISTS — for existing tables, add missing columns
		tableName := CamelToSnake(obj.NameSingular)
		if err := r.tableManager.CreateTable(ctx, schema, tableName, tableDefs); err != nil {
			return fmt.Errorf("create table %s: %w", obj.NameSingular, err)
		}
		// Add any missing columns (e.g., object migrated from another module with fewer fields)
		for _, fd := range tableDefs {
			_ = r.tableManager.AddColumn(ctx, schema, tableName, fd) // ignore "already exists" errors
		}

		log.Printf("  Created entity: %s (%d fields)", obj.NameSingular, len(obj.Fields))
	}

	// Phase 2: Create relations (FK constraints + metadata)
	// Cross-module relations are gracefully skipped if the target object is not installed.
	for _, rel := range manifest.Relations {
		sourceObjID, ok := objectIDs[rel.SourceObject]
		if !ok {
			log.Printf("  Skipping relation: source object %s not found", rel.SourceObject)
			continue
		}

		// Check if target object exists in this module's objects
		targetObjID, ok := objectIDs[rel.TargetObject]
		if !ok {
			// Cross-module relation: check if target exists in already-installed metadata
			var existingObjID uuid.UUID
			err := r.pool.QueryRow(ctx, `
				SELECT id FROM metadata.object_metadata
				WHERE workspace_id = $1 AND name_singular = $2 AND is_active = true
			`, workspaceID, rel.TargetObject).Scan(&existingObjID)
			if err != nil {
				// Target module not installed — skip this relation gracefully
				log.Printf("  Skipping cross-module relation %s.%s → %s (target not installed)",
					rel.SourceObject, rel.SourceField, rel.TargetObject)
				continue
			}
			targetObjID = existingObjID
		}

		sourceFieldKey := rel.SourceObject + ":" + rel.SourceField
		sourceFieldID, ok := fieldIDs[sourceFieldKey]
		if !ok {
			log.Printf("  Skipping relation: source field %s not found", sourceFieldKey)
			continue
		}

		// For the target, use the "id" field of the target object
		targetFieldKey := rel.TargetObject + ":id"
		targetFieldID, ok := fieldIDs[targetFieldKey]
		if !ok {
			// Cross-module target: look up the "id" field from existing metadata
			var existingFieldID uuid.UUID
			err := r.pool.QueryRow(ctx, `
				SELECT fm.id FROM metadata.field_metadata fm
				JOIN metadata.object_metadata om ON fm.object_metadata_id = om.id
				WHERE om.workspace_id = $1 AND om.name_singular = $2 AND fm.name = 'id'
			`, workspaceID, rel.TargetObject).Scan(&existingFieldID)
			if err != nil {
				log.Printf("  Skipping relation %s.%s → %s (target id field not found)",
					rel.SourceObject, rel.SourceField, rel.TargetObject)
				continue
			}
			targetFieldID = existingFieldID
		}

		_, err := r.pool.Exec(ctx, `
			INSERT INTO metadata.relation_metadata
				(id, workspace_id, relation_type, source_object_metadata_id,
				 source_field_metadata_id, target_object_metadata_id, target_field_metadata_id,
				 created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, now(), now())
		`, uuid.New(), workspaceID, rel.Type, sourceObjID, sourceFieldID, targetObjID, targetFieldID)
		if err != nil {
			// Non-fatal: relation may already exist from a previous module
			log.Printf("  Warning: relation %s.%s → %s: %v (continuing)",
				rel.SourceObject, rel.SourceField, rel.TargetObject, err)
		}

		// Add FK constraint on the actual table (snake_case table names)
		if err := r.tableManager.AddForeignKey(ctx, schema,
			CamelToSnake(rel.SourceObject), CamelToSnake(rel.SourceField), CamelToSnake(rel.TargetObject)); err != nil {
			log.Printf("  Warning: failed to add FK %s.%s → %s: %v (continuing)",
				rel.SourceObject, rel.SourceField, rel.TargetObject, err)
		}
	}

	// Phase 3: Register module workflow node types (triggers + actions)
	allNodeDefs := make([]WorkflowNodeDef, 0, len(manifest.Triggers)+len(manifest.Actions))
	allNodeDefs = append(allNodeDefs, manifest.Triggers...)
	allNodeDefs = append(allNodeDefs, manifest.Actions...)
	for _, nd := range allNodeDefs {
		_, err := r.pool.Exec(ctx, `
			INSERT INTO metadata.workflow_node_type
				(id, workspace_id, module_name, type, category, label, description,
				 icon, color, color_hex, config_schema, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, true)
			ON CONFLICT (workspace_id, type) DO NOTHING
		`, uuid.New(), workspaceID, manifest.Name, nd.Type, nd.Category,
			nd.Label, nilStr(nd.Description), nilStr(nd.Icon),
			nilStr(nd.Color), nilStr(nd.ColorHex), jsonbOrNil(nd.ConfigSchema))
		if err != nil {
			return fmt.Errorf("register workflow node %s: %w", nd.Type, err)
		}
	}
	if len(allNodeDefs) > 0 {
		log.Printf("  Registered %d workflow node types", len(allNodeDefs))
	}

	// Phase 3b: Create starter workflows from manifest
	for _, sw := range manifest.StarterWorkflows {
		defJSON, err := json.Marshal(sw.Definition)
		if err != nil {
			log.Printf("  Warning: failed to marshal starter workflow %s: %v", sw.Name, err)
			continue
		}
		triggerJSON, err := json.Marshal(sw.TriggerConfig)
		if err != nil {
			triggerJSON = []byte("{}")
		}
		var desc *string
		if sw.Description != "" {
			desc = &sw.Description
		}
		var trigType *string
		if sw.TriggerType != "" {
			trigType = &sw.TriggerType
		}
		_, err = r.pool.Exec(ctx, `
			INSERT INTO metadata.workflow_definition
				(id, workspace_id, name, description, status, trigger_type, trigger_config,
				 definition, version, module_name)
			VALUES ($1, $2, $3, $4, 'draft', $5, $6, $7, 1, $8)
			ON CONFLICT DO NOTHING
		`, uuid.New(), workspaceID, sw.Name, desc, trigType, triggerJSON, defJSON, &manifest.Name)
		if err != nil {
			log.Printf("  Warning: failed to create starter workflow %s: %v", sw.Name, err)
		}
	}
	if len(manifest.StarterWorkflows) > 0 {
		log.Printf("  Created %d starter workflows", len(manifest.StarterWorkflows))
	}

	// Phase 3c: Seed rows from manifest (e.g., starter email templates)
	if len(manifest.SeedRows) > 0 {
		if err := r.SeedRowsFromManifest(ctx, schema, manifest); err != nil {
			log.Printf("  Warning: seed rows: %v", err)
		}
	}

	// Phase 3d: Post-install raw SQL (e.g., generated columns, GIN indexes).
	// %SCHEMA% is replaced with the workspace schema at runtime. Use sparingly —
	// this is an escape hatch for DDL that metadata can't express.
	for _, rawSQL := range manifest.PostInstallSQL {
		sql := strings.ReplaceAll(rawSQL, "%SCHEMA%", schema)
		if _, err := r.pool.Exec(ctx, sql); err != nil {
			log.Printf("  Warning: post-install SQL (%s): %v", manifest.Name, err)
		}
	}

	// Phase 4: Create workspace base tables (attachment, favorite, note_target, task_target)
	if err := r.createBaseTables(ctx, schema); err != nil {
		return fmt.Errorf("create base tables: %w", err)
	}

	// Phase 4b: Register navigation items from manifest
	r.RegisterNavItems(ctx, workspaceID, manifest)
	if len(manifest.Navigation) > 0 {
		log.Printf("  Registered %d navigation items", len(manifest.Navigation))
	}

	// Phase 4c: Register translations from manifest
	r.RegisterTranslations(ctx, workspaceID, manifest)
	if len(manifest.Translations) > 0 {
		log.Printf("  Registered translations for %d languages", len(manifest.Translations))
	}

	// Phase 4d: Register settings from manifest
	for _, s := range manifest.Settings {
		r.pool.Exec(ctx, `
			INSERT INTO metadata.setting_definition
				(id, workspace_id, category, key, label_key, input_type, options,
				 default_value, display_order, source_module)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			ON CONFLICT (workspace_id, key) DO NOTHING`,
			uuid.New(), workspaceID, s.Category, s.Key, s.Label,
			s.InputType, jsonbOrNil(s.Options), nilStr(s.DefaultValue),
			s.Order, &manifest.Name)
	}

	// Phase 4e: Register module permissions
	for _, perm := range manifest.Permissions {
		cat := perm.Category
		if cat == "" {
			cat = manifest.Name
		}
		r.pool.Exec(ctx, `
			INSERT INTO metadata.permission_definition
				(id, workspace_id, key, label, description, category, source_module, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, true)
			ON CONFLICT (workspace_id, key) DO NOTHING`,
			uuid.New(), workspaceID, perm.Key, perm.Label, nilStr(perm.Description), cat, &manifest.Name)
	}
	if len(manifest.Permissions) > 0 {
		log.Printf("  Registered %d permission definitions", len(manifest.Permissions))
		// Seed default role_permission rows for new module permissions
		for _, perm := range manifest.Permissions {
			for _, role := range []string{"admin", "editor", "member", "viewer"} {
				allowed := role == "admin" // admin gets all module permissions by default
				r.pool.Exec(ctx, `
					INSERT INTO metadata.role_permission (workspace_id, role, permission, allowed)
					VALUES ($1, $2, $3, $4)
					ON CONFLICT (workspace_id, role, permission) DO NOTHING`,
					workspaceID, role, perm.Key, allowed)
			}
		}
	}

	// Phase 5: Record module installation (idempotent on re-install)
	_, err := r.pool.Exec(ctx, `
		INSERT INTO metadata.module_installation
			(id, workspace_id, module_name, module_version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, now(), now())
		ON CONFLICT (workspace_id, module_name) DO UPDATE SET
			module_version = EXCLUDED.module_version,
			updated_at = now()
	`, uuid.New(), workspaceID, manifest.Name, manifest.Version)
	if err != nil {
		return fmt.Errorf("record installation: %w", err)
	}

	// Phase 6: Bump metadata_version
	_, err = r.pool.Exec(ctx,
		"UPDATE core.workspace SET metadata_version = metadata_version + 1, updated_at = now() WHERE id = $1",
		workspaceID)
	if err != nil {
		return fmt.Errorf("bump metadata version: %w", err)
	}

	log.Printf("Module %s installed successfully", manifest.Name)
	return nil
}

// RegisterNavItems registers navigation items for a module (used for sync).
func (r *Registry) RegisterNavItems(ctx context.Context, workspaceID uuid.UUID, manifest *ModuleManifest) {
	if len(manifest.Navigation) == 0 {
		return
	}
	var parentID *uuid.UUID
	for _, nav := range manifest.Navigation {
		navID := uuid.New()
		var navParentID *uuid.UUID
		if nav.Parent != "" {
			var pid uuid.UUID
			err := r.pool.QueryRow(ctx,
				`SELECT id FROM metadata.navigation_item WHERE workspace_id = $1 AND key = $2`,
				workspaceID, nav.Parent).Scan(&pid)
			if err == nil {
				navParentID = &pid
			} else if parentID != nil {
				navParentID = parentID
			}
		}
		role := nav.Role
		if role == "" {
			role = "member"
		}
		r.pool.Exec(ctx, `
			INSERT INTO metadata.navigation_item
				(id, workspace_id, key, label_key, icon, route, parent_id,
				 display_order, role_filter, source_module, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, true)
			ON CONFLICT (workspace_id, key) DO UPDATE SET
				label_key = COALESCE(NULLIF(EXCLUDED.label_key, ''), metadata.navigation_item.label_key),
				icon = COALESCE(EXCLUDED.icon, metadata.navigation_item.icon),
				route = COALESCE(NULLIF(EXCLUDED.route, ''), metadata.navigation_item.route),
				source_module = EXCLUDED.source_module`,
			navID, workspaceID, nav.Key, nav.Label, nilStr(nav.Icon),
			nilStr(nav.Route), navParentID, nav.Order, role, &manifest.Name)
		if nav.Parent == "" && nav.Route == "" {
			parentID = &navID
		}
	}
}

// RegisterTranslations registers translations for a module (used for sync).
func (r *Registry) RegisterTranslations(ctx context.Context, workspaceID uuid.UUID, manifest *ModuleManifest) {
	for langCode, translations := range manifest.Translations {
		for key, value := range translations {
			r.pool.Exec(ctx, `
				INSERT INTO metadata.translation
					(id, workspace_id, namespace, key, lang_code, value, source, is_verified, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, 'seed', true, now())
				ON CONFLICT (workspace_id, namespace, key, lang_code) DO NOTHING`,
				uuid.New(), workspaceID, manifest.Name, key, langCode, value)
		}
	}
}

// RegisterPermissions registers module permissions (used for sync on startup).
func (r *Registry) RegisterPermissions(ctx context.Context, workspaceID uuid.UUID, manifest *ModuleManifest) {
	for _, perm := range manifest.Permissions {
		cat := perm.Category
		if cat == "" {
			cat = manifest.Name
		}
		r.pool.Exec(ctx, `
			INSERT INTO metadata.permission_definition
				(id, workspace_id, key, label, description, category, source_module, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, true)
			ON CONFLICT (workspace_id, key) DO NOTHING`,
			uuid.New(), workspaceID, perm.Key, perm.Label, nilStr(perm.Description), cat, &manifest.Name)
		// Seed default role_permission for admin
		for _, role := range []string{"admin", "editor", "member", "viewer"} {
			allowed := role == "admin"
			r.pool.Exec(ctx, `
				INSERT INTO metadata.role_permission (workspace_id, role, permission, allowed)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (workspace_id, role, permission) DO NOTHING`,
				workspaceID, role, perm.Key, allowed)
		}
	}
}

// createBaseTables creates utility tables that every workspace needs.
func (r *Registry) createBaseTables(ctx context.Context, schema string) error {
	baseTables := []struct {
		name string
		sql  string
	}{
		{
			name: "attachment",
			sql: fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				name TEXT NOT NULL,
				full_path TEXT NOT NULL,
				type TEXT NOT NULL,
				record_id UUID,
				object_name TEXT,
				author_id UUID,
				created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
				updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
				deleted_at TIMESTAMPTZ
			)`, sanitizeTable(schema, "attachment")),
		},
		{
			name: "favorite",
			sql: fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				workspace_member_id UUID NOT NULL,
				record_id UUID NOT NULL,
				object_name TEXT NOT NULL,
				position FLOAT DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
				updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
			)`, sanitizeTable(schema, "favorite")),
		},
		{
			name: "note_target",
			sql: fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				note_id UUID,
				record_id UUID NOT NULL,
				object_name TEXT NOT NULL,
				created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
				updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
			)`, sanitizeTable(schema, "note_target")),
		},
		{
			name: "task_target",
			sql: fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				task_id UUID,
				record_id UUID NOT NULL,
				object_name TEXT NOT NULL,
				created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
				updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
			)`, sanitizeTable(schema, "task_target")),
		},
	}

	for _, t := range baseTables {
		if _, err := r.pool.Exec(ctx, t.sql); err != nil {
			return fmt.Errorf("create base table %s: %w", t.name, err)
		}
	}

	return nil
}

// Helper functions

func sanitizeTable(schema, table string) string {
	return fmt.Sprintf("%q.%q", schema, table)
}

// CamelToSnake converts camelCase to snake_case.
func CamelToSnake(s string) string {
	var result []byte
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, byte(c+32))
		} else {
			result = append(result, byte(c))
		}
	}
	return string(result)
}

func nilStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func jsonbOrNil(m map[string]interface{}) interface{} {
	if len(m) == 0 {
		return nil
	}
	return m
}
