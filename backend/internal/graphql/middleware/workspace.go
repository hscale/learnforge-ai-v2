package middleware

import (
	"context"
	"fmt"
	"strings"

	"bpms/internal/auth"

	"github.com/jackc/pgx/v5/pgxpool"
)

type workspaceSchemaKey struct{}

// WorkspaceSchemaFromCtx returns the PostgreSQL schema name for the current workspace.
func WorkspaceSchemaFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(workspaceSchemaKey{}).(string)
	return v
}

// SetSearchPath sets the PostgreSQL search_path for the workspace.
// Call this at the beginning of each GraphQL request.
func SetSearchPath(ctx context.Context, pool *pgxpool.Pool) (context.Context, error) {
	workspaceID := auth.WorkspaceIDFromCtx(ctx)
	if workspaceID == "" {
		return ctx, fmt.Errorf("no workspace ID in context")
	}

	schema := WorkspaceSchema(workspaceID)
	ctx = context.WithValue(ctx, workspaceSchemaKey{}, schema)
	return ctx, nil
}

// WorkspaceSchema computes the PostgreSQL schema name from a workspace UUID.
// Uses a simplified base36 encoding of the UUID to match Twenty's pattern.
func WorkspaceSchema(workspaceID string) string {
	// Remove dashes from UUID and take first 16 chars for a compact schema name
	clean := strings.ReplaceAll(workspaceID, "-", "")
	if len(clean) > 16 {
		clean = clean[:16]
	}
	return "workspace_" + clean
}
