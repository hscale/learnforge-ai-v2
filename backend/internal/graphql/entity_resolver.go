package graphql

import (
	"context"
	"fmt"

	"bpms/internal/auth"
	"bpms/internal/core/models"
	"bpms/internal/engine/entity"
	"bpms/internal/graphql/middleware"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EntityResolver handles dynamic entity CRUD operations via the entity engine.
type EntityResolver struct {
	pool   *pgxpool.Pool
	engine *entity.Engine
}

// NewEntityResolver creates a new entity resolver.
func NewEntityResolver(pool *pgxpool.Pool, engine *entity.Engine) *EntityResolver {
	return &EntityResolver{pool: pool, engine: engine}
}

func (r *EntityResolver) resolveWorkspace(ctx context.Context) (string, uuid.UUID, error) {
	schema := middleware.WorkspaceSchemaFromCtx(ctx)
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)

	if schema == "" || wsIDStr == "" {
		var err error
		ctx, err = middleware.SetSearchPath(ctx, r.pool)
		if err != nil {
			return "", uuid.Nil, fmt.Errorf("workspace context required")
		}
		schema = middleware.WorkspaceSchemaFromCtx(ctx)
		wsIDStr = auth.WorkspaceIDFromCtx(ctx)
	}

	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return "", uuid.Nil, fmt.Errorf("invalid workspace ID: %w", err)
	}

	return schema, wsID, nil
}

// ResolveFindMany handles findMany queries for any entity.
func (r *EntityResolver) ResolveFindMany(ctx context.Context, objectName string, vars map[string]interface{}) (interface{}, error) {
	schema, wsID, err := r.resolveWorkspace(ctx)
	if err != nil {
		return nil, err
	}

	filter, _ := vars["filter"].(map[string]interface{})
	first := intPtr(vars, "first")
	after := strPtrVar(vars, "after")
	orderBy := extractOrderBy(vars)

	role := auth.RoleFromCtx(ctx)
	conn, err := r.engine.FindManyWithRole(ctx, schema, wsID, objectName, role, filter, orderBy, first, after)
	if err != nil {
		return nil, err
	}
	return connectionToMap(objectName, conn), nil
}

// ResolveFindOne handles findOne queries for any entity.
func (r *EntityResolver) ResolveFindOne(ctx context.Context, objectName string, vars map[string]interface{}) (interface{}, error) {
	schema, wsID, err := r.resolveWorkspace(ctx)
	if err != nil {
		return nil, err
	}

	filter, _ := vars["filter"].(map[string]interface{})
	role := auth.RoleFromCtx(ctx)
	rec, err := r.engine.FindOneWithRole(ctx, schema, wsID, objectName, role, filter)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{objectName: rec}, nil
}

// ResolveCreate handles create mutations for any entity.
func (r *EntityResolver) ResolveCreate(ctx context.Context, objectName string, vars map[string]interface{}) (interface{}, error) {
	schema, wsID, err := r.resolveWorkspace(ctx)
	if err != nil {
		return nil, err
	}

	data, _ := vars["data"].(map[string]interface{})
	if data == nil {
		return nil, fmt.Errorf("data is required for create operations (use GraphQL variables)")
	}
	rec, err := r.engine.Create(ctx, schema, wsID, objectName, data)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// ResolveUpdate handles update mutations for any entity.
func (r *EntityResolver) ResolveUpdate(ctx context.Context, objectName string, vars map[string]interface{}) (interface{}, error) {
	schema, wsID, err := r.resolveWorkspace(ctx)
	if err != nil {
		return nil, err
	}

	id, err := parseID(vars)
	if err != nil {
		return nil, err
	}

	data, _ := vars["data"].(map[string]interface{})
	role := auth.RoleFromCtx(ctx)
	rec, err := r.engine.UpdateWithRole(ctx, schema, wsID, objectName, role, id, data)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// ResolveDelete handles soft-delete mutations for any entity.
func (r *EntityResolver) ResolveDelete(ctx context.Context, objectName string, vars map[string]interface{}) (interface{}, error) {
	schema, wsID, err := r.resolveWorkspace(ctx)
	if err != nil {
		return nil, err
	}

	id, err := parseID(vars)
	if err != nil {
		return nil, err
	}

	rec, err := r.engine.Delete(ctx, schema, wsID, objectName, id)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// ResolveDestroy handles hard-delete mutations for any entity.
func (r *EntityResolver) ResolveDestroy(ctx context.Context, objectName string, vars map[string]interface{}) (interface{}, error) {
	schema, wsID, err := r.resolveWorkspace(ctx)
	if err != nil {
		return nil, err
	}

	id, err := parseID(vars)
	if err != nil {
		return nil, err
	}

	rec, err := r.engine.Destroy(ctx, schema, wsID, objectName, id)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// ResolveRestore handles restore mutations for any entity.
func (r *EntityResolver) ResolveRestore(ctx context.Context, objectName string, vars map[string]interface{}) (interface{}, error) {
	schema, wsID, err := r.resolveWorkspace(ctx)
	if err != nil {
		return nil, err
	}

	id, err := parseID(vars)
	if err != nil {
		return nil, err
	}

	rec, err := r.engine.Restore(ctx, schema, wsID, objectName, id)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// helpers

func parseID(vars map[string]interface{}) (uuid.UUID, error) {
	idStr, _ := vars["id"].(string)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid id: %w", err)
	}
	return id, nil
}

func extractOrderBy(vars map[string]interface{}) []map[string]string {
	raw, ok := vars["orderBy"]
	if !ok {
		return nil
	}

	switch v := raw.(type) {
	case []interface{}:
		var result []map[string]string
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				entry := make(map[string]string)
				for k, val := range m {
					if s, ok := val.(string); ok {
						entry[k] = s
					}
				}
				result = append(result, entry)
			}
		}
		return result
	case map[string]interface{}:
		entry := make(map[string]string)
		for k, val := range v {
			if s, ok := val.(string); ok {
				entry[k] = s
			}
		}
		return []map[string]string{entry}
	}
	return nil
}

func connectionToMap(name string, conn *models.Connection[map[string]interface{}]) map[string]interface{} {
	edges := make([]map[string]interface{}, len(conn.Edges))
	for i, e := range conn.Edges {
		edges[i] = map[string]interface{}{
			"node":   e.Node,
			"cursor": e.Cursor,
		}
	}

	return map[string]interface{}{
		name: map[string]interface{}{
			"edges": edges,
			"pageInfo": map[string]interface{}{
				"hasNextPage":     conn.PageInfo.HasNextPage,
				"hasPreviousPage": conn.PageInfo.HasPreviousPage,
				"startCursor":     conn.PageInfo.StartCursor,
				"endCursor":       conn.PageInfo.EndCursor,
			},
			"totalCount": conn.TotalCount,
		},
	}
}
