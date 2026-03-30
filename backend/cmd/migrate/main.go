package main

import (
	"context"
	"flag"
	"log"

	"bpms/internal/config"
	"bpms/internal/migration"
)

func main() {
	workspaceSchema := flag.String("workspace", "", "Create a workspace schema with this name (e.g., workspace_abc123)")
	flag.Parse()

	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	pool, err := config.NewDatabasePool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	migrator := migration.NewMigrator(pool)

	// Always run core migrations
	if err := migrator.RunCoreMigrations(ctx); err != nil {
		log.Fatalf("Core migrations failed: %v", err)
	}
	log.Println("Core migrations complete")

	// Optionally create a workspace schema
	if *workspaceSchema != "" {
		if err := migrator.CreateWorkspaceSchema(ctx, *workspaceSchema); err != nil {
			log.Fatalf("Workspace schema creation failed: %v", err)
		}
		log.Printf("Workspace schema '%s' created", *workspaceSchema)
	}
}
