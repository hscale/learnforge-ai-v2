package entity

import (
	"context"
	"fmt"
	"log"

	"bpms/internal/core/models"
	"bpms/internal/core/repository"
	"bpms/internal/engine/event"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Engine provides metadata-driven CRUD for any entity.
type Engine struct {
	pool          *pgxpool.Pool
	repo          *repository.GenericRepo
	configBuilder *ConfigBuilder
	tableManager  *TableManager
	eventBus      *event.Bus
}

// NewEngine creates a new entity engine.
func NewEngine(pool *pgxpool.Pool, repo *repository.GenericRepo, bus *event.Bus) *Engine {
	return &Engine{
		pool:          pool,
		repo:          repo,
		configBuilder: NewConfigBuilder(pool),
		tableManager:  NewTableManager(pool),
		eventBus:      bus,
	}
}

// TableManager returns the table manager for DDL operations.
func (e *Engine) TableManager() *TableManager {
	return e.tableManager
}

// ConfigBuilder returns the config builder.
func (e *Engine) ConfigBuilder() *ConfigBuilder {
	return e.configBuilder
}

// getConfig resolves ObjectConfig for the given object in the workspace.
func (e *Engine) getConfig(ctx context.Context, workspaceID uuid.UUID, objectName string) (*repository.ObjectConfig, error) {
	// Get workspace metadata version
	var version int
	err := e.pool.QueryRow(ctx,
		"SELECT metadata_version FROM core.workspace WHERE id = $1",
		workspaceID,
	).Scan(&version)
	if err != nil {
		return nil, fmt.Errorf("get workspace version: %w", err)
	}

	return e.configBuilder.BuildConfig(ctx, workspaceID, objectName, version)
}

// FindMany queries records with filters, ordering, and cursor pagination.
func (e *Engine) FindMany(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	filter map[string]interface{},
	orderBy []map[string]string,
	first *int,
	after *string,
) (*models.Connection[map[string]interface{}], error) {
	return e.FindManyWithRole(ctx, schema, workspaceID, objectName, "", filter, orderBy, first, after)
}

// FindManyWithRole queries records filtered by field-level role permissions.
func (e *Engine) FindManyWithRole(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	role string,
	filter map[string]interface{},
	orderBy []map[string]string,
	first *int,
	after *string,
) (*models.Connection[map[string]interface{}], error) {
	config, err := e.getConfig(ctx, workspaceID, objectName)
	if err != nil {
		return nil, err
	}
	filtered := e.applyFieldPerms(config, role)
	return e.repo.FindMany(ctx, schema, *filtered, filter, orderBy, first, after)
}

// FindOne returns a single record by filter.
func (e *Engine) FindOne(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	filter map[string]interface{},
) (map[string]interface{}, error) {
	return e.FindOneWithRole(ctx, schema, workspaceID, objectName, "", filter)
}

// FindOneWithRole returns a single record filtered by field-level role permissions.
func (e *Engine) FindOneWithRole(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	role string,
	filter map[string]interface{},
) (map[string]interface{}, error) {
	config, err := e.getConfig(ctx, workspaceID, objectName)
	if err != nil {
		return nil, err
	}
	filtered := e.applyFieldPerms(config, role)
	return e.repo.FindOne(ctx, schema, *filtered, filter)
}

// applyFieldPerms creates a new config with columns filtered by role permissions.
func (e *Engine) applyFieldPerms(config *repository.ObjectConfig, role string) *repository.ObjectConfig {
	filteredCols := config.ColumnsForRole(role)
	if len(filteredCols) == len(config.AllColumns) {
		return config // No filtering needed
	}
	colSet := make(map[string]bool, len(filteredCols))
	for _, c := range filteredCols {
		colSet[c] = true
	}
	var filteredFields []repository.FieldMapping
	for _, f := range config.Fields {
		if colSet[f.Column] {
			filteredFields = append(filteredFields, f)
		}
	}
	return &repository.ObjectConfig{
		TableName:  config.TableName,
		Fields:     filteredFields,
		AllColumns: filteredCols,
		FieldPerms: config.FieldPerms,
	}
}

// filterWritableFields removes fields the role cannot update from data.
func (e *Engine) filterWritableFields(config *repository.ObjectConfig, role string, data map[string]interface{}) map[string]interface{} {
	if len(config.FieldPerms) == 0 || role == "owner" || role == "admin" || role == "" {
		return data
	}
	filtered := make(map[string]interface{}, len(data))
	for field, val := range data {
		if config.CanUpdateField(role, field) {
			filtered[field] = val
		}
	}
	return filtered
}

// Create inserts a new record and emits an EntityCreated event.
func (e *Engine) Create(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	data map[string]interface{},
) (map[string]interface{}, error) {
	config, err := e.getConfig(ctx, workspaceID, objectName)
	if err != nil {
		return nil, err
	}

	record, err := e.repo.CreateOne(ctx, schema, *config, data)
	if err != nil {
		return nil, err
	}

	// Emit event
	if e.eventBus != nil {
		e.publish(ctx, event.Event{
			Type:        event.EntityCreated,
			WorkspaceID: workspaceID,
			ObjectName:  objectName,
			RecordID:    recordUUID(record["id"]),
			Data:        record,
		})
	}

	return record, nil
}

// Update modifies a record and emits an EntityUpdated event.
// Use UpdateWithRole for field-level permission enforcement.
func (e *Engine) Update(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	id uuid.UUID,
	data map[string]interface{},
) (map[string]interface{}, error) {
	return e.UpdateWithRole(ctx, schema, workspaceID, objectName, "", id, data)
}

// UpdateWithRole modifies a record after filtering out fields the role cannot edit.
func (e *Engine) UpdateWithRole(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	role string,
	id uuid.UUID,
	data map[string]interface{},
) (map[string]interface{}, error) {
	config, err := e.getConfig(ctx, workspaceID, objectName)
	if err != nil {
		return nil, err
	}

	filteredData := e.filterWritableFields(config, role, data)
	if len(filteredData) == 0 {
		return nil, fmt.Errorf("no writable fields for role '%s'", role)
	}

	record, err := e.repo.UpdateOne(ctx, schema, *config, id, filteredData)
	if err != nil {
		return nil, err
	}

	if e.eventBus != nil {
		e.eventBus.Publish(ctx, event.Event{
			Type:        event.EntityUpdated,
			WorkspaceID: workspaceID,
			ObjectName:  objectName,
			RecordID:    id,
			Data:        record,
		})
	}

	return record, nil
}

// Delete soft-deletes a record and emits an EntityDeleted event.
func (e *Engine) Delete(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	id uuid.UUID,
) (map[string]interface{}, error) {
	config, err := e.getConfig(ctx, workspaceID, objectName)
	if err != nil {
		return nil, err
	}

	record, err := e.repo.SoftDelete(ctx, schema, *config, id)
	if err != nil {
		return nil, err
	}

	if e.eventBus != nil {
		e.eventBus.Publish(ctx, event.Event{
			Type:        event.EntityDeleted,
			WorkspaceID: workspaceID,
			ObjectName:  objectName,
			RecordID:    id,
			Data:        record,
		})
	}

	return record, nil
}

// Destroy permanently deletes a record.
func (e *Engine) Destroy(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	id uuid.UUID,
) (map[string]interface{}, error) {
	config, err := e.getConfig(ctx, workspaceID, objectName)
	if err != nil {
		return nil, err
	}
	return e.repo.HardDelete(ctx, schema, *config, id)
}

// Restore un-deletes a soft-deleted record.
func (e *Engine) Restore(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	objectName string,
	id uuid.UUID,
) (map[string]interface{}, error) {
	config, err := e.getConfig(ctx, workspaceID, objectName)
	if err != nil {
		return nil, err
	}

	record, err := e.repo.Restore(ctx, schema, *config, id)
	if err != nil {
		return nil, err
	}

	if e.eventBus != nil {
		e.publish(ctx, event.Event{
			Type:        event.EntityRestored,
			WorkspaceID: workspaceID,
			ObjectName:  objectName,
			RecordID:    id,
			Data:        record,
		})
	}

	return record, nil
}

// publish emits an event, logging any errors without failing the operation.
func (e *Engine) publish(ctx context.Context, evt event.Event) {
	if err := e.eventBus.Publish(ctx, evt); err != nil {
		log.Printf("event %s publish error: %v", evt.Type, err)
	}
}

// recordUUID safely extracts a UUID from a record field (handles both uuid.UUID and string).
func recordUUID(v interface{}) uuid.UUID {
	switch id := v.(type) {
	case uuid.UUID:
		return id
	case string:
		parsed, _ := uuid.Parse(id)
		return parsed
	default:
		return uuid.Nil
	}
}
