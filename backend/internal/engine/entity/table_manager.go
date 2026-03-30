package entity

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FieldDef describes a field for DDL operations.
type FieldDef struct {
	Name     string // camelCase field name
	Column   string // snake_case column name
	Type     string // metadata field type: TEXT, NUMBER, BOOLEAN, DATE_TIME, UUID, RELATION, CURRENCY, JSON, EMAIL, PHONE, LINK, SELECT, MULTI_SELECT, RATING, PERCENT
	Nullable bool
	Unique   bool
}

// TableManager handles DDL operations for entity tables.
type TableManager struct {
	pool *pgxpool.Pool
}

// NewTableManager creates a new table manager.
func NewTableManager(pool *pgxpool.Pool) *TableManager {
	return &TableManager{pool: pool}
}

// fieldTypeToSQL maps metadata field types to PostgreSQL column types.
func fieldTypeToSQL(fieldType string) string {
	switch strings.ToUpper(fieldType) {
	case "TEXT", "EMAIL", "PHONE", "LINK", "SELECT":
		return "TEXT"
	case "NUMBER", "RATING", "PERCENT":
		return "FLOAT8"
	case "BOOLEAN":
		return "BOOLEAN"
	case "DATE_TIME", "DATE":
		return "TIMESTAMPTZ"
	case "UUID", "RELATION":
		return "UUID"
	case "CURRENCY":
		return "NUMERIC(15,2)"
	case "JSON", "MULTI_SELECT":
		return "JSONB"
	case "INTEGER":
		return "INT"
	default:
		return "TEXT"
	}
}

// CreateTable creates a new entity table with the given fields.
// Every table automatically gets: id, position, created_at, updated_at, deleted_at, search_vector.
func (tm *TableManager) CreateTable(ctx context.Context, schema, tableName string, fields []FieldDef) error {
	// Sanitize identifiers using pgx
	schemaIdent := pgx.Identifier{schema}.Sanitize()
	tableIdent := pgx.Identifier{schema, tableName}.Sanitize()

	var columnDefs []string

	// Auto columns
	columnDefs = append(columnDefs,
		"id UUID PRIMARY KEY DEFAULT gen_random_uuid()",
		"position FLOAT DEFAULT 0",
	)

	// User-defined fields
	for _, f := range fields {
		colIdent := pgx.Identifier{f.Column}.Sanitize()
		sqlType := fieldTypeToSQL(f.Type)
		def := fmt.Sprintf("%s %s", colIdent, sqlType)
		if !f.Nullable {
			def += " NOT NULL"
		}
		if f.Unique {
			def += " UNIQUE"
		}
		columnDefs = append(columnDefs, def)
	}

	// Auto timestamp + soft-delete + search columns
	columnDefs = append(columnDefs,
		"created_at TIMESTAMPTZ NOT NULL DEFAULT now()",
		"updated_at TIMESTAMPTZ NOT NULL DEFAULT now()",
		"deleted_at TIMESTAMPTZ",
		"search_vector TSVECTOR",
	)

	sql := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n    %s\n)",
		tableIdent,
		strings.Join(columnDefs, ",\n    "),
	)

	_, err := tm.pool.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf("create table %s.%s: %w", schema, tableName, err)
	}

	// Create standard indexes
	if err := tm.createStandardIndexes(ctx, schemaIdent, tableIdent, schema, tableName); err != nil {
		return err
	}

	return nil
}

// createStandardIndexes creates deleted_at and search_vector indexes.
func (tm *TableManager) createStandardIndexes(ctx context.Context, schemaIdent, tableIdent, schema, tableName string) error {
	indexes := []string{
		fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_deleted ON %s(deleted_at) WHERE deleted_at IS NULL", tableName, tableIdent),
		fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_search ON %s USING GIN(search_vector)", tableName, tableIdent),
		fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_created ON %s(created_at DESC)", tableName, tableIdent),
	}

	for _, idx := range indexes {
		if _, err := tm.pool.Exec(ctx, idx); err != nil {
			return fmt.Errorf("create index on %s.%s: %w", schema, tableName, err)
		}
	}

	return nil
}

// AddColumn adds a column to an existing entity table.
func (tm *TableManager) AddColumn(ctx context.Context, schema, tableName string, field FieldDef) error {
	tableIdent := pgx.Identifier{schema, tableName}.Sanitize()
	colIdent := pgx.Identifier{field.Column}.Sanitize()
	sqlType := fieldTypeToSQL(field.Type)

	sql := fmt.Sprintf("ALTER TABLE %s ADD COLUMN IF NOT EXISTS %s %s", tableIdent, colIdent, sqlType)
	if !field.Nullable {
		sql += " NOT NULL"
	}

	_, err := tm.pool.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf("add column %s to %s.%s: %w", field.Column, schema, tableName, err)
	}
	return nil
}

// DropColumn removes a column from an entity table.
func (tm *TableManager) DropColumn(ctx context.Context, schema, tableName, columnName string) error {
	tableIdent := pgx.Identifier{schema, tableName}.Sanitize()
	colIdent := pgx.Identifier{columnName}.Sanitize()

	sql := fmt.Sprintf("ALTER TABLE %s DROP COLUMN IF EXISTS %s", tableIdent, colIdent)
	_, err := tm.pool.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf("drop column %s from %s.%s: %w", columnName, schema, tableName, err)
	}
	return nil
}

// DropTable drops an entity table.
func (tm *TableManager) DropTable(ctx context.Context, schema, tableName string) error {
	tableIdent := pgx.Identifier{schema, tableName}.Sanitize()

	sql := fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", tableIdent)
	_, err := tm.pool.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf("drop table %s.%s: %w", schema, tableName, err)
	}
	return nil
}

// CreateSchema creates a workspace schema if it doesn't exist.
func (tm *TableManager) CreateSchema(ctx context.Context, schema string) error {
	schemaIdent := pgx.Identifier{schema}.Sanitize()
	sql := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schemaIdent)
	_, err := tm.pool.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf("create schema %s: %w", schema, err)
	}
	return nil
}

// AddForeignKey adds a foreign key constraint between tables.
func (tm *TableManager) AddForeignKey(ctx context.Context, schema, sourceTable, sourceColumn, targetTable string) error {
	srcIdent := pgx.Identifier{schema, sourceTable}.Sanitize()
	tgtIdent := pgx.Identifier{schema, targetTable}.Sanitize()
	colIdent := pgx.Identifier{sourceColumn}.Sanitize()
	constraintName := fmt.Sprintf("fk_%s_%s_%s", sourceTable, sourceColumn, targetTable)

	sql := fmt.Sprintf(
		"ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s(id) ON DELETE SET NULL",
		srcIdent,
		pgx.Identifier{constraintName}.Sanitize(),
		colIdent,
		tgtIdent,
	)

	_, err := tm.pool.Exec(ctx, sql)
	if err != nil {
		// Ignore if constraint already exists
		if strings.Contains(err.Error(), "already exists") {
			return nil
		}
		return fmt.Errorf("add FK %s.%s → %s.%s: %w", sourceTable, sourceColumn, targetTable, "id", err)
	}
	return nil
}
