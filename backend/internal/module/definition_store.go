package module

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DefinitionStore manages module definitions in the database.
type DefinitionStore struct {
	pool *pgxpool.Pool
}

// ModuleDefinitionRecord represents a stored module definition.
type ModuleDefinitionRecord struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Version     string          `json:"version"`
	Description string          `json:"description"`
	Icon        string          `json:"icon"`
	Definition  json.RawMessage `json:"definition"`
	Source      string          `json:"source"` // builtin, ai, template, user
	IsActive    bool            `json:"isActive"`
}

// NewDefinitionStore creates a new definition store.
func NewDefinitionStore(pool *pgxpool.Pool) *DefinitionStore {
	return &DefinitionStore{pool: pool}
}

// Pool returns the database pool.
func (s *DefinitionStore) Pool() *pgxpool.Pool { return s.pool }

// LoadModule loads a module manifest from DB first, falling back to embedded files.
func (s *DefinitionStore) LoadModule(ctx context.Context, name string) (*ModuleManifest, string, error) {
	// Try DB first
	var defJSON json.RawMessage
	var source string
	err := s.pool.QueryRow(ctx,
		`SELECT definition, source FROM metadata.module_definition WHERE name = $1 AND is_active = true`,
		name).Scan(&defJSON, &source)
	if err == nil {
		var manifest ModuleManifest
		if err := json.Unmarshal(defJSON, &manifest); err != nil {
			return nil, "", fmt.Errorf("parse module %s from DB: %w", name, err)
		}
		return &manifest, source, nil
	}

	// Fall back to embedded filesystem
	manifest, err := LoadBuiltinModule(name)
	if err != nil {
		return nil, "", err
	}
	return manifest, "builtin", nil
}

// SaveDefinition stores a module definition in the database.
func (s *DefinitionStore) SaveDefinition(ctx context.Context, name, version, description, icon string, manifest *ModuleManifest, source string) error {
	defJSON, err := json.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO metadata.module_definition (id, name, version, description, icon, definition, source, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, true)
		ON CONFLICT (name) DO UPDATE SET
			version = $3, description = $4, icon = $5, definition = $6, updated_at = now()`,
		uuid.New(), name, version, description, icon, defJSON, source)
	if err != nil {
		return fmt.Errorf("save module definition %s: %w", name, err)
	}
	return nil
}

// ListDefinitions returns all module definitions.
func (s *DefinitionStore) ListDefinitions(ctx context.Context) ([]ModuleDefinitionRecord, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, version, COALESCE(description, ''), COALESCE(icon, ''),
		       definition, source, is_active
		FROM metadata.module_definition
		ORDER BY source, name`)
	if err != nil {
		return nil, fmt.Errorf("list module definitions: %w", err)
	}
	defer rows.Close()

	var records []ModuleDefinitionRecord
	for rows.Next() {
		var r ModuleDefinitionRecord
		if err := rows.Scan(&r.ID, &r.Name, &r.Version, &r.Description, &r.Icon,
			&r.Definition, &r.Source, &r.IsActive); err != nil {
			return nil, fmt.Errorf("scan module definition: %w", err)
		}
		records = append(records, r)
	}
	return records, nil
}

// DeleteDefinition removes an AI-created module definition.
func (s *DefinitionStore) DeleteDefinition(ctx context.Context, name string) error {
	// Prevent deletion of builtin modules
	var source string
	err := s.pool.QueryRow(ctx,
		`SELECT source FROM metadata.module_definition WHERE name = $1`, name).Scan(&source)
	if err != nil {
		return fmt.Errorf("module %s not found", name)
	}
	if source == "builtin" {
		return fmt.Errorf("builtin modules cannot be deleted, only deactivated")
	}
	_, err = s.pool.Exec(ctx, `DELETE FROM metadata.module_definition WHERE name = $1`, name)
	return err
}

// SeedBuiltins ensures all 9 builtin modules are in the DB with latest manifests.
func (s *DefinitionStore) SeedBuiltins(ctx context.Context) error {
	builtins := []string{"crm", "hrm", "project", "finance", "inventory", "document", "helpdesk", "procurement", "marketing"}
	for _, name := range builtins {
		manifest, err := LoadBuiltinModule(name)
		if err != nil {
			log.Printf("Warning: could not seed builtin module %s: %v", name, err)
			continue
		}
		// Always upsert so manifest changes (nav, translations) are synced
		if err := s.SaveDefinition(ctx, name, manifest.Version, manifest.Description, manifest.Icon, manifest, "builtin"); err != nil {
			log.Printf("Warning: could not save builtin module %s to DB: %v", name, err)
			continue
		}
	}
	return nil
}

// SyncModuleExtras registers navigation items and translations for installed modules
// that are missing them (e.g., modules installed before nav/translations were added to manifests).
func (s *DefinitionStore) SyncModuleExtras(ctx context.Context, registry *Registry) error {
	// Get all installed module names per workspace
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT mi.workspace_id, mi.module_name,
			(SELECT ws.database_schema FROM core.workspace ws WHERE ws.id = mi.workspace_id)
		FROM metadata.module_installation mi
		WHERE mi.is_active = true`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type installation struct {
		wsID       uuid.UUID
		moduleName string
		schema     string
	}
	var installs []installation
	for rows.Next() {
		var inst installation
		var schema *string
		if err := rows.Scan(&inst.wsID, &inst.moduleName, &schema); err != nil {
			continue
		}
		if schema != nil {
			inst.schema = *schema
		}
		installs = append(installs, inst)
	}

	for _, inst := range installs {
		manifest, _, err := s.LoadModule(ctx, inst.moduleName)
		if err != nil || manifest == nil {
			continue
		}

		// Check if this module has nav items registered
		if len(manifest.Navigation) > 0 {
			var navCount int
			s.pool.QueryRow(ctx,
				`SELECT COUNT(*) FROM metadata.navigation_item WHERE workspace_id = $1 AND source_module = $2`,
				inst.wsID, inst.moduleName).Scan(&navCount)
			if navCount == 0 {
				// Register nav items via registry's Phase 4b logic
				registry.RegisterNavItems(ctx, inst.wsID, manifest)
				log.Printf("Synced %d nav items for module %s", len(manifest.Navigation), inst.moduleName)
			}
		}

		// Check if this module has translations registered
		if len(manifest.Translations) > 0 {
			var transCount int
			s.pool.QueryRow(ctx,
				`SELECT COUNT(*) FROM metadata.translation WHERE workspace_id = $1 AND namespace = $2`,
				inst.wsID, inst.moduleName).Scan(&transCount)
			if transCount == 0 {
				registry.RegisterTranslations(ctx, inst.wsID, manifest)
				log.Printf("Synced translations for module %s", inst.moduleName)
			}
		}
	}
	return nil
}
