package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---- ai_bulk_update ----

type BulkUpdateExecutor struct {
	pool *pgxpool.Pool
}

func NewBulkUpdateExecutor(pool *pgxpool.Pool) *BulkUpdateExecutor {
	return &BulkUpdateExecutor{pool: pool}
}

type bulkUpdateInput struct {
	ObjectName string         `json:"object_name"`
	Filter     map[string]any `json:"filter"`
	Updates    map[string]any `json:"updates"`
}

func (e *BulkUpdateExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in bulkUpdateInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}
	if in.ObjectName == "" || len(in.Updates) == 0 {
		return nil, fmt.Errorf("object_name and updates are required")
	}

	// For safety, require at least one filter
	if len(in.Filter) == 0 {
		return nil, fmt.Errorf("filter is required for bulk update (to prevent accidental mass updates)")
	}

	tableName := fmt.Sprintf("%q.%q", tc.Schema, camelToSnake(in.ObjectName))

	// Build SET clause
	setClauses := []string{}
	setArgs := []any{}
	argIdx := 1
	for field, value := range in.Updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", camelToSnake(field), argIdx))
		setArgs = append(setArgs, value)
		argIdx++
	}

	// Build WHERE clause
	whereClauses := []string{}
	for field, value := range in.Filter {
		whereClauses = append(whereClauses, fmt.Sprintf("%s = $%d", camelToSnake(field), argIdx))
		setArgs = append(setArgs, value)
		argIdx++
	}

	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s",
		tableName,
		strings.Join(setClauses, ", "),
		strings.Join(whereClauses, " AND "))

	tag, err := e.pool.Exec(ctx, query, setArgs...)
	if err != nil {
		return nil, fmt.Errorf("bulk update: %w", err)
	}

	return json.Marshal(map[string]any{
		"object":        in.ObjectName,
		"updated_count": tag.RowsAffected(),
		"message":       fmt.Sprintf("Updated %d %s records.", tag.RowsAffected(), in.ObjectName),
	})
}

func BulkUpdateDefinition() map[string]any {
	return map[string]any{
		"name":        "ai_bulk_update",
		"description": "Update multiple records matching a filter. Use when the user asks to change a field for multiple records (e.g., 'set all overdue tasks to high priority').",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"object_name": map[string]any{"type": "string", "description": "Singular object name"},
				"filter":      map[string]any{"type": "object", "description": "Field-value filter criteria (all conditions are AND)"},
				"updates":     map[string]any{"type": "object", "description": "Field-value pairs to set on matching records"},
			},
			"required": []string{"object_name", "filter", "updates"},
		},
	}
}

// ---- ai_aggregate_query ----

type AggregateQueryExecutor struct {
	pool *pgxpool.Pool
}

func NewAggregateQueryExecutor(pool *pgxpool.Pool) *AggregateQueryExecutor {
	return &AggregateQueryExecutor{pool: pool}
}

type aggregateInput struct {
	ObjectName  string         `json:"object_name"`
	Aggregation string         `json:"aggregation"` // count, sum, avg, min, max
	Field       string         `json:"field,omitempty"`
	GroupBy     string         `json:"group_by,omitempty"`
	Filter      map[string]any `json:"filter,omitempty"`
}

func (e *AggregateQueryExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in aggregateInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}
	if in.ObjectName == "" || in.Aggregation == "" {
		return nil, fmt.Errorf("object_name and aggregation are required")
	}

	tableName := fmt.Sprintf("%q.%q", tc.Schema, camelToSnake(in.ObjectName))

	// Build aggregation expression
	var aggExpr string
	switch in.Aggregation {
	case "count":
		aggExpr = "COUNT(*)"
	case "sum", "avg", "min", "max":
		if in.Field == "" {
			return nil, fmt.Errorf("field is required for %s aggregation", in.Aggregation)
		}
		aggExpr = fmt.Sprintf("%s(%s)", strings.ToUpper(in.Aggregation), camelToSnake(in.Field))
	default:
		return nil, fmt.Errorf("unsupported aggregation: %s", in.Aggregation)
	}

	// Build query
	args := []any{}
	argIdx := 1
	selectParts := []string{fmt.Sprintf("%s as result", aggExpr)}
	groupByClause := ""

	if in.GroupBy != "" {
		selectParts = append([]string{camelToSnake(in.GroupBy)}, selectParts...)
		groupByClause = fmt.Sprintf(" GROUP BY %s ORDER BY %s", camelToSnake(in.GroupBy), camelToSnake(in.GroupBy))
	}

	whereClause := ""
	if len(in.Filter) > 0 {
		conditions := []string{}
		for field, value := range in.Filter {
			conditions = append(conditions, fmt.Sprintf("%s = $%d", camelToSnake(field), argIdx))
			args = append(args, value)
			argIdx++
		}
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf("SELECT %s FROM %s%s%s",
		strings.Join(selectParts, ", "), tableName, whereClause, groupByClause)

	if in.GroupBy != "" {
		rows, err := e.pool.Query(ctx, query, args...)
		if err != nil {
			return nil, fmt.Errorf("aggregate query: %w", err)
		}
		defer rows.Close()

		var results []map[string]any
		for rows.Next() {
			values, _ := rows.Values()
			if len(values) >= 2 {
				results = append(results, map[string]any{
					"group": values[0],
					"value": values[1],
				})
			}
		}
		return json.Marshal(map[string]any{
			"aggregation": in.Aggregation,
			"field":       in.Field,
			"group_by":    in.GroupBy,
			"results":     results,
		})
	}

	var result any
	err := e.pool.QueryRow(ctx, query, args...).Scan(&result)
	if err != nil {
		return nil, fmt.Errorf("aggregate query: %w", err)
	}

	return json.Marshal(map[string]any{
		"aggregation": in.Aggregation,
		"field":       in.Field,
		"result":      result,
	})
}

func AggregateQueryDefinition() map[string]any {
	return map[string]any{
		"name":        "ai_aggregate_query",
		"description": "Run aggregation queries (count, sum, avg, min, max) with optional grouping. Use for questions like 'how many deals per stage' or 'total revenue this month'.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"object_name": map[string]any{"type": "string", "description": "Singular object name"},
				"aggregation": map[string]any{"type": "string", "enum": []string{"count", "sum", "avg", "min", "max"}},
				"field":       map[string]any{"type": "string", "description": "Field to aggregate (not needed for count)"},
				"group_by":    map[string]any{"type": "string", "description": "Field to group results by"},
				"filter":      map[string]any{"type": "object", "description": "Filter criteria"},
			},
			"required": []string{"object_name", "aggregation"},
		},
	}
}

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
