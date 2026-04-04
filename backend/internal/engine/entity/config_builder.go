package entity

import (
	"context"
	"fmt"
	"log"
	"sync"

	"bpms/internal/core/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ConfigBuilder builds ObjectConfig from metadata at runtime.
// Configs are cached per workspaceID:objectName:metadataVersion.
type ConfigBuilder struct {
	pool  *pgxpool.Pool
	cache sync.Map // key: "wsID:objectName:version" → *repository.ObjectConfig
}

// NewConfigBuilder creates a new config builder.
func NewConfigBuilder(pool *pgxpool.Pool) *ConfigBuilder {
	return &ConfigBuilder{pool: pool}
}

// cacheKey builds a cache key for a workspace object config.
func cacheKey(workspaceID uuid.UUID, objectName string, version int) string {
	return fmt.Sprintf("%s:%s:%d", workspaceID, objectName, version)
}

// BuildConfig builds an ObjectConfig from metadata for the given object.
// Results are cached by workspace:object:version.
func (cb *ConfigBuilder) BuildConfig(ctx context.Context, workspaceID uuid.UUID, objectName string, version int) (*repository.ObjectConfig, error) {
	key := cacheKey(workspaceID, objectName, version)

	if cached, ok := cb.cache.Load(key); ok {
		return cached.(*repository.ObjectConfig), nil
	}

	config, err := cb.buildFromDB(ctx, workspaceID, objectName)
	if err != nil {
		return nil, err
	}

	cb.cache.Store(key, config)
	return config, nil
}

// buildFromDB queries field_metadata and constructs an ObjectConfig.
func (cb *ConfigBuilder) buildFromDB(ctx context.Context, workspaceID uuid.UUID, objectName string) (*repository.ObjectConfig, error) {
	// First, get the object metadata ID
	var objectMetadataID uuid.UUID
	err := cb.pool.QueryRow(ctx, `
		SELECT id FROM metadata.object_metadata
		WHERE workspace_id = $1 AND name_singular = $2 AND is_active = true
	`, workspaceID, objectName).Scan(&objectMetadataID)
	if err != nil {
		return nil, fmt.Errorf("object %q not found for workspace %s: %w", objectName, workspaceID, err)
	}

	// Query all active fields for this object
	rows, err := cb.pool.Query(ctx, `
		SELECT name, type FROM metadata.field_metadata
		WHERE object_metadata_id = $1 AND is_active = true
		ORDER BY name
	`, objectMetadataID)
	if err != nil {
		return nil, fmt.Errorf("query fields for %s: %w", objectName, err)
	}
	defer rows.Close()

	config := &repository.ObjectConfig{
		TableName: camelToSnake(objectName),
	}

	// Auto-columns present on every entity table
	autoColumns := []repository.FieldMapping{
		{GraphQL: "id", Column: "id"},
		{GraphQL: "position", Column: "position"},
		{GraphQL: "createdAt", Column: "created_at"},
		{GraphQL: "updatedAt", Column: "updated_at"},
		{GraphQL: "deletedAt", Column: "deleted_at"},
	}
	config.Fields = append(config.Fields, autoColumns...)
	config.AllColumns = []string{"id", "position", "created_at", "updated_at", "deleted_at"}

	for rows.Next() {
		var name, fieldType string
		if err := rows.Scan(&name, &fieldType); err != nil {
			return nil, fmt.Errorf("scan field: %w", err)
		}

		// Field name in metadata is the camelCase GraphQL name
		// Column name is the snake_case DB column
		col := camelToSnake(name)

		config.Fields = append(config.Fields, repository.FieldMapping{
			GraphQL: name,
			Column:  col,
		})
		config.AllColumns = append(config.AllColumns, col)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate fields: %w", err)
	}

	// Load field-level permissions (non-fatal — empty perms means all allowed)
	permRows, permErr := cb.pool.Query(ctx, `
		SELECT fm.name, fp.role, fp.can_read, fp.can_update
		FROM metadata.field_permission fp
		JOIN metadata.field_metadata fm ON fp.field_metadata_id = fm.id
		WHERE fp.workspace_id = $1 AND fm.object_metadata_id = $2
	`, workspaceID, objectMetadataID)
	if permErr != nil {
		log.Printf("Warning: could not load field permissions for %s: %v", objectName, permErr)
	} else {
		defer permRows.Close()
		for permRows.Next() {
			var fieldName, role string
			var canRead, canUpdate bool
			if permRows.Scan(&fieldName, &role, &canRead, &canUpdate) == nil {
				if config.FieldPerms == nil {
					config.FieldPerms = make(map[string]map[string]repository.FieldPermission)
				}
				if config.FieldPerms[role] == nil {
					config.FieldPerms[role] = make(map[string]repository.FieldPermission)
				}
				config.FieldPerms[role][fieldName] = repository.FieldPermission{
					CanRead: canRead, CanUpdate: canUpdate,
				}
			}
		}
	}

	return config, nil
}

// InvalidateCache removes cached configs for a workspace (call after metadata changes).
func (cb *ConfigBuilder) InvalidateCache(workspaceID uuid.UUID) {
	prefix := workspaceID.String() + ":"
	cb.cache.Range(func(key, _ interface{}) bool {
		if k, ok := key.(string); ok && len(k) > len(prefix) && k[:len(prefix)] == prefix {
			cb.cache.Delete(key)
		}
		return true
	})
}

// camelToSnake converts camelCase to snake_case.
func camelToSnake(s string) string {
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
