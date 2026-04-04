package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"bpms/internal/core/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FieldMapping maps GraphQL field names to database column names.
type FieldMapping struct {
	GraphQL string
	Column  string
}

// FieldPermission describes read/write access for a field per role.
type FieldPermission struct {
	CanRead   bool
	CanUpdate bool
}

// ObjectConfig defines how a CRM object maps to the database.
type ObjectConfig struct {
	TableName string
	Fields    []FieldMapping
	// AllColumns returns all column names for SELECT queries.
	AllColumns []string
	// FieldPerms maps role → graphql_field_name → permission. Empty means all allowed.
	FieldPerms map[string]map[string]FieldPermission
}

// systemColumns are always included regardless of field permissions.
var systemColumns = map[string]bool{"id": true, "position": true, "created_at": true, "updated_at": true, "deleted_at": true}

// ColumnsForRole returns columns the role can read. If no permissions configured, returns all.
func (c *ObjectConfig) ColumnsForRole(role string) []string {
	if len(c.FieldPerms) == 0 || role == "owner" || role == "admin" || role == "" {
		return c.AllColumns
	}
	rolePerms, ok := c.FieldPerms[role]
	if !ok {
		return c.AllColumns
	}
	var cols []string
	for _, f := range c.Fields {
		if systemColumns[f.Column] {
			cols = append(cols, f.Column)
			continue
		}
		perm, exists := rolePerms[f.GraphQL]
		if !exists || perm.CanRead {
			cols = append(cols, f.Column)
		}
	}
	return cols
}

// CanUpdateField checks if a role can update a specific field.
func (c *ObjectConfig) CanUpdateField(role, graphqlField string) bool {
	if len(c.FieldPerms) == 0 || role == "owner" || role == "admin" || role == "" {
		return true
	}
	rolePerms, ok := c.FieldPerms[role]
	if !ok {
		return true
	}
	perm, exists := rolePerms[graphqlField]
	if !exists {
		return true
	}
	return perm.CanUpdate
}

// GenericRepo provides CRUD operations for any CRM object.
type GenericRepo struct {
	pool *pgxpool.Pool
}

// NewGenericRepo creates a new generic repository.
func NewGenericRepo(pool *pgxpool.Pool) *GenericRepo {
	return &GenericRepo{pool: pool}
}

// FindMany queries records with filters, ordering, and cursor pagination.
func (r *GenericRepo) FindMany(
	ctx context.Context,
	schema string,
	config ObjectConfig,
	filter map[string]interface{},
	orderBy []map[string]string,
	first *int,
	after *string,
) (*models.Connection[map[string]interface{}], error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	// Default: exclude soft-deleted
	conditions = append(conditions, "deleted_at IS NULL")

	// Apply cursor (after)
	if after != nil {
		cursorID, err := decodeCursor(*after)
		if err == nil {
			conditions = append(conditions, fmt.Sprintf("id > $%d", argIdx))
			args = append(args, cursorID)
			argIdx++
		}
	}

	// Apply filters
	filterConds, filterArgs, nextIdx := buildFilterConditions(filter, config, argIdx)
	conditions = append(conditions, filterConds...)
	args = append(args, filterArgs...)
	argIdx = nextIdx

	// Build WHERE
	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Build ORDER BY
	orderClause := buildOrderBy(orderBy, config)
	if orderClause == "" {
		orderClause = "ORDER BY created_at DESC"
	}

	// Limit
	limit := 20
	if first != nil && *first > 0 {
		limit = *first
	}
	if limit > 100 {
		limit = 100
	}

	// Count total
	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM %s.%s %s`, schema, config.TableName, where)
	var totalCount int
	err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&totalCount)
	if err != nil {
		return nil, fmt.Errorf("count %s: %w", config.TableName, err)
	}

	// Query records (fetch limit+1 to detect hasNextPage)
	cols := strings.Join(config.AllColumns, ", ")
	querySQL := fmt.Sprintf(`SELECT %s FROM %s.%s %s %s LIMIT %d`,
		cols, schema, config.TableName, where, orderClause, limit+1)

	rows, err := r.pool.Query(ctx, querySQL, args...)
	if err != nil {
		return nil, fmt.Errorf("query %s: %w", config.TableName, err)
	}
	defer rows.Close()

	records, err := scanRows(rows, config.AllColumns)
	if err != nil {
		return nil, err
	}

	hasNextPage := len(records) > limit
	if hasNextPage {
		records = records[:limit]
	}

	// Build edges
	edges := make([]models.Edge[map[string]interface{}], len(records))
	for i, rec := range records {
		id := fmt.Sprintf("%v", rec["id"])
		edges[i] = models.Edge[map[string]interface{}]{
			Node:   rec,
			Cursor: encodeCursor(id),
		}
	}

	var startCursor, endCursor *string
	if len(edges) > 0 {
		startCursor = &edges[0].Cursor
		endCursor = &edges[len(edges)-1].Cursor
	}

	return &models.Connection[map[string]interface{}]{
		Edges: edges,
		PageInfo: models.PageInfo{
			HasNextPage:     hasNextPage,
			HasPreviousPage: after != nil,
			StartCursor:     startCursor,
			EndCursor:       endCursor,
		},
		TotalCount: totalCount,
	}, nil
}

// FindOne returns a single record by filter.
func (r *GenericRepo) FindOne(
	ctx context.Context,
	schema string,
	config ObjectConfig,
	filter map[string]interface{},
) (map[string]interface{}, error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	conditions = append(conditions, "deleted_at IS NULL")

	filterConds, filterArgs, _ := buildFilterConditions(filter, config, argIdx)
	conditions = append(conditions, filterConds...)
	args = append(args, filterArgs...)

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	cols := strings.Join(config.AllColumns, ", ")
	sql := fmt.Sprintf(`SELECT %s FROM %s.%s %s LIMIT 1`, cols, schema, config.TableName, where)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("find one %s: %w", config.TableName, err)
	}
	defer rows.Close()

	records, err := scanRows(rows, config.AllColumns)
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return nil, nil
	}
	return records[0], nil
}

// CreateOne inserts a new record and returns it.
func (r *GenericRepo) CreateOne(
	ctx context.Context,
	schema string,
	config ObjectConfig,
	data map[string]interface{},
) (map[string]interface{}, error) {
	// Assign ID if not provided
	if _, ok := data["id"]; !ok {
		data["id"] = uuid.New()
	}

	now := time.Now()
	data["created_at"] = now
	data["updated_at"] = now

	// Map GraphQL field names to DB columns
	var columns []string
	var placeholders []string
	var args []interface{}
	idx := 1

	for gqlField, val := range data {
		col := gqlToColumn(gqlField, config)
		if col == "" {
			col = gqlField // already a db column name
		}
		columns = append(columns, col)
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx))
		args = append(args, val)
		idx++
	}

	returnCols := strings.Join(config.AllColumns, ", ")
	sql := fmt.Sprintf(`INSERT INTO %s.%s (%s) VALUES (%s) RETURNING %s`,
		schema, config.TableName,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
		returnCols,
	)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", config.TableName, err)
	}
	defer rows.Close()

	records, err := scanRows(rows, config.AllColumns)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("create %s returned no rows", config.TableName)
	}
	return records[0], nil
}

// UpdateOne updates a record by ID and returns it.
func (r *GenericRepo) UpdateOne(
	ctx context.Context,
	schema string,
	config ObjectConfig,
	id uuid.UUID,
	data map[string]interface{},
) (map[string]interface{}, error) {
	data["updated_at"] = time.Now()

	var setClauses []string
	var args []interface{}
	idx := 1

	for gqlField, val := range data {
		col := gqlToColumn(gqlField, config)
		if col == "" {
			col = gqlField
		}
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, idx))
		args = append(args, val)
		idx++
	}

	args = append(args, id)
	returnCols := strings.Join(config.AllColumns, ", ")
	sql := fmt.Sprintf(`UPDATE %s.%s SET %s WHERE id = $%d AND deleted_at IS NULL RETURNING %s`,
		schema, config.TableName,
		strings.Join(setClauses, ", "),
		idx,
		returnCols,
	)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("update %s: %w", config.TableName, err)
	}
	defer rows.Close()

	records, err := scanRows(rows, config.AllColumns)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s not found: %s", config.TableName, id)
	}
	return records[0], nil
}

// SoftDelete sets deleted_at on a record (reversible).
func (r *GenericRepo) SoftDelete(
	ctx context.Context,
	schema string,
	config ObjectConfig,
	id uuid.UUID,
) (map[string]interface{}, error) {
	returnCols := strings.Join(config.AllColumns, ", ")
	sql := fmt.Sprintf(
		`UPDATE %s.%s SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL RETURNING %s`,
		schema, config.TableName, returnCols,
	)

	rows, err := r.pool.Query(ctx, sql, id)
	if err != nil {
		return nil, fmt.Errorf("soft delete %s: %w", config.TableName, err)
	}
	defer rows.Close()

	records, err := scanRows(rows, config.AllColumns)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s not found: %s", config.TableName, id)
	}
	return records[0], nil
}

// HardDelete permanently removes a record.
func (r *GenericRepo) HardDelete(
	ctx context.Context,
	schema string,
	config ObjectConfig,
	id uuid.UUID,
) (map[string]interface{}, error) {
	returnCols := strings.Join(config.AllColumns, ", ")
	sql := fmt.Sprintf(
		`DELETE FROM %s.%s WHERE id = $1 RETURNING %s`,
		schema, config.TableName, returnCols,
	)

	rows, err := r.pool.Query(ctx, sql, id)
	if err != nil {
		return nil, fmt.Errorf("hard delete %s: %w", config.TableName, err)
	}
	defer rows.Close()

	records, err := scanRows(rows, config.AllColumns)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s not found: %s", config.TableName, id)
	}
	return records[0], nil
}

// Restore un-deletes a soft-deleted record.
func (r *GenericRepo) Restore(
	ctx context.Context,
	schema string,
	config ObjectConfig,
	id uuid.UUID,
) (map[string]interface{}, error) {
	returnCols := strings.Join(config.AllColumns, ", ")
	sql := fmt.Sprintf(
		`UPDATE %s.%s SET deleted_at = NULL, updated_at = now() WHERE id = $1 AND deleted_at IS NOT NULL RETURNING %s`,
		schema, config.TableName, returnCols,
	)

	rows, err := r.pool.Query(ctx, sql, id)
	if err != nil {
		return nil, fmt.Errorf("restore %s: %w", config.TableName, err)
	}
	defer rows.Close()

	records, err := scanRows(rows, config.AllColumns)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s not found or not deleted: %s", config.TableName, id)
	}
	return records[0], nil
}

// Helper functions

func scanRows(rows pgx.Rows, columns []string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}

		row := make(map[string]interface{}, len(columns))
		for i, col := range columns {
			// Convert pgx UUID types ([16]byte) to string for JSON serialization
			switch v := values[i].(type) {
			case [16]byte:
				row[col] = uuid.UUID(v).String()
			default:
				row[col] = values[i]
			}
		}
		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}

	return results, nil
}

func buildFilterConditions(filter map[string]interface{}, config ObjectConfig, startIdx int) ([]string, []interface{}, int) {
	var conditions []string
	var args []interface{}
	idx := startIdx

	for field, value := range filter {
		col := gqlToColumn(field, config)
		if col == "" {
			continue
		}

		switch v := value.(type) {
		case map[string]interface{}:
			for op, opVal := range v {
				switch op {
				case "eq":
					conditions = append(conditions, fmt.Sprintf("%s = $%d", col, idx))
					args = append(args, opVal)
					idx++
				case "neq":
					conditions = append(conditions, fmt.Sprintf("%s != $%d", col, idx))
					args = append(args, opVal)
					idx++
				case "gt":
					conditions = append(conditions, fmt.Sprintf("%s > $%d", col, idx))
					args = append(args, opVal)
					idx++
				case "gte":
					conditions = append(conditions, fmt.Sprintf("%s >= $%d", col, idx))
					args = append(args, opVal)
					idx++
				case "lt":
					conditions = append(conditions, fmt.Sprintf("%s < $%d", col, idx))
					args = append(args, opVal)
					idx++
				case "lte":
					conditions = append(conditions, fmt.Sprintf("%s <= $%d", col, idx))
					args = append(args, opVal)
					idx++
				case "like":
					conditions = append(conditions, fmt.Sprintf("%s LIKE $%d", col, idx))
					args = append(args, opVal)
					idx++
				case "ilike":
					conditions = append(conditions, fmt.Sprintf("%s ILIKE $%d", col, idx))
					args = append(args, opVal)
					idx++
				case "in":
					conditions = append(conditions, fmt.Sprintf("%s = ANY($%d)", col, idx))
					// Convert []interface{} to []string for pgx array binding
					if arr, ok := opVal.([]interface{}); ok {
						strs := make([]string, len(arr))
						for i, v := range arr {
							strs[i] = fmt.Sprint(v)
						}
						args = append(args, strs)
					} else {
						args = append(args, opVal)
					}
					idx++
				case "is":
					if opVal == "NULL" {
						conditions = append(conditions, fmt.Sprintf("%s IS NULL", col))
					} else if opVal == "NOT_NULL" {
						conditions = append(conditions, fmt.Sprintf("%s IS NOT NULL", col))
					}
				}
			}
		default:
			// Direct equality
			conditions = append(conditions, fmt.Sprintf("%s = $%d", col, idx))
			args = append(args, value)
			idx++
		}
	}

	return conditions, args, idx
}

func buildOrderBy(orderBy []map[string]string, config ObjectConfig) string {
	if len(orderBy) == 0 {
		return ""
	}

	var clauses []string
	for _, ob := range orderBy {
		for field, dir := range ob {
			col := gqlToColumn(field, config)
			if col == "" {
				continue
			}
			sqlDir := "ASC NULLS LAST"
			switch dir {
			case "AscNullsFirst":
				sqlDir = "ASC NULLS FIRST"
			case "AscNullsLast":
				sqlDir = "ASC NULLS LAST"
			case "DescNullsFirst":
				sqlDir = "DESC NULLS FIRST"
			case "DescNullsLast":
				sqlDir = "DESC NULLS LAST"
			}
			clauses = append(clauses, fmt.Sprintf("%s %s", col, sqlDir))
		}
	}

	if len(clauses) == 0 {
		return ""
	}
	return "ORDER BY " + strings.Join(clauses, ", ")
}

func gqlToColumn(gqlField string, config ObjectConfig) string {
	for _, m := range config.Fields {
		if m.GraphQL == gqlField {
			return m.Column
		}
	}
	// Check if it's already a valid column name
	for _, col := range config.AllColumns {
		if col == gqlField {
			return col
		}
	}
	return ""
}

func encodeCursor(id string) string {
	return base64.StdEncoding.EncodeToString([]byte(id))
}

func decodeCursor(cursor string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ToJSON converts a map to JSON bytes (used for JSONB columns).
func ToJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
