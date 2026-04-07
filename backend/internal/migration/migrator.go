package migration

import (
	"context"
	"embed"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Migrator runs database migrations.
type Migrator struct {
	pool *pgxpool.Pool
}

// NewMigrator creates a new migrator.
func NewMigrator(pool *pgxpool.Pool) *Migrator {
	return &Migrator{pool: pool}
}

// RunCoreMigrations runs the core and metadata schema migrations.
func (m *Migrator) RunCoreMigrations(ctx context.Context) error {
	// Ensure migration tracking table exists
	_, err := m.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS public.schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`)
	if err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}

	files := []string{
		"migrations/001_core_schema.sql",
		"migrations/002_metadata_schema.sql",
		"migrations/003_process_tables.sql",
		"migrations/004_automation_tables.sql",
		"migrations/005_module_tables.sql",
		"migrations/006_workflow_tables.sql",
		"migrations/007_invitation_table.sql",
		"migrations/008_workflow_execution.sql",
		"migrations/009_rename_task_to_activity.sql",
		"migrations/010_tasks_core_system.sql",
		"migrations/011_production_ready.sql",
		"migrations/012_notification_table.sql",
		"migrations/013_audit_table.sql",
		"migrations/014_workspace_settings.sql",
		"migrations/015_workflow_module_name.sql",
		"migrations/016_ai_core_metadata.sql",
		"migrations/017_seed_translations.sql",
		"migrations/018_dynamic_modules.sql",
		"migrations/019_conversation_tables.sql",
		"migrations/020_role_permissions.sql",
		"migrations/021_field_permission_constraint.sql",
		"migrations/022_permission_definition.sql",
		"migrations/023_platform_admin.sql",
	}

	for _, file := range files {
		version := strings.TrimSuffix(strings.TrimPrefix(file, "migrations/"), ".sql")

		// Check if already applied
		var exists bool
		err := m.pool.QueryRow(ctx,
			"SELECT EXISTS(SELECT 1 FROM public.schema_migrations WHERE version = $1)",
			version,
		).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", version, err)
		}
		if exists {
			log.Printf("Migration %s already applied, skipping", version)
			continue
		}

		// Read and execute
		sql, err := migrationFS.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", file, err)
		}

		_, err = m.pool.Exec(ctx, string(sql))
		if err != nil {
			return fmt.Errorf("execute migration %s: %w", version, err)
		}

		// Record
		_, err = m.pool.Exec(ctx,
			"INSERT INTO public.schema_migrations (version) VALUES ($1)",
			version,
		)
		if err != nil {
			return fmt.Errorf("record migration %s: %w", version, err)
		}

		log.Printf("Applied migration: %s", version)
	}

	return nil
}

// CreateWorkspaceSchema creates a bare workspace schema.
// Entity tables are now created by the module installer via table_manager.
func (m *Migrator) CreateWorkspaceSchema(ctx context.Context, schemaName string) error {
	sql := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %q", schemaName)
	_, err := m.pool.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf("create workspace schema %s: %w", schemaName, err)
	}

	log.Printf("Created workspace schema: %s", schemaName)
	return nil
}
