package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"bpms/internal/engine/entity"

	"github.com/jackc/pgx/v5/pgxpool"
)

// QueryDataExecutor implements the query_data tool.
type QueryDataExecutor struct {
	engine *entity.Engine
	pool   *pgxpool.Pool
}

// NewQueryDataExecutor creates a query_data tool executor.
func NewQueryDataExecutor(engine *entity.Engine, pool *pgxpool.Pool) *QueryDataExecutor {
	return &QueryDataExecutor{engine: engine, pool: pool}
}

type queryDataInput struct {
	ObjectName       string      `json:"object_name"`
	Filters          []filterDef `json:"filters,omitempty"`
	Fields           []string    `json:"fields,omitempty"`
	Limit            *int        `json:"limit,omitempty"`
	OrderBy          string      `json:"order_by,omitempty"`
	Aggregation      string      `json:"aggregation,omitempty"`
	AggregationField string      `json:"aggregation_field,omitempty"`
}

type filterDef struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}

func (e *QueryDataExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in queryDataInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	if in.ObjectName == "" {
		return nil, fmt.Errorf("object_name is required")
	}

	// Handle aggregation queries
	if in.Aggregation != "" {
		return e.executeAggregation(ctx, tc, in)
	}

	// Build filter map
	filter := buildFilterMap(in.Filters)

	// Build order by
	var orderBy []map[string]string
	if in.OrderBy != "" {
		field := in.OrderBy
		direction := "AscNullsLast"
		if strings.HasPrefix(field, "-") {
			field = field[1:]
			direction = "DescNullsLast"
		}
		orderBy = []map[string]string{{field: direction}}
	}

	// Limit
	limit := 20
	if in.Limit != nil && *in.Limit > 0 {
		limit = *in.Limit
		if limit > 100 {
			limit = 100
		}
	}

	// Query
	conn, err := e.engine.FindMany(ctx, tc.Schema, tc.WorkspaceID, in.ObjectName, filter, orderBy, &limit, nil)
	if err != nil {
		return nil, fmt.Errorf("query %s: %w", in.ObjectName, err)
	}

	// Extract records
	records := make([]map[string]any, 0, len(conn.Edges))
	for _, edge := range conn.Edges {
		rec := edge.Node
		// Filter fields if specified
		if len(in.Fields) > 0 {
			filtered := make(map[string]any)
			for _, f := range in.Fields {
				if v, ok := rec[f]; ok {
					filtered[f] = v
				}
			}
			records = append(records, filtered)
		} else {
			records = append(records, rec)
		}
	}

	result := map[string]any{
		"object":       in.ObjectName,
		"record_count": len(records),
		"total_count":  conn.TotalCount,
		"records":      records,
	}
	return json.Marshal(result)
}

func (e *QueryDataExecutor) executeAggregation(ctx context.Context, tc ToolContext, in queryDataInput) (json.RawMessage, error) {
	// For count without filters, use FindMany to go through the entity engine
	if in.Aggregation == "count" && len(in.Filters) == 0 {
		limit := 0
		conn, err := e.engine.FindMany(ctx, tc.Schema, tc.WorkspaceID, in.ObjectName, nil, nil, &limit, nil)
		if err != nil {
			return nil, fmt.Errorf("count %s: %w", in.ObjectName, err)
		}
		result := map[string]any{
			"object":      in.ObjectName,
			"aggregation": "count",
			"value":       conn.TotalCount,
		}
		return json.Marshal(result)
	}

	// Resolve table name through entity engine config (validates object exists)
	configBuilder := e.engine.ConfigBuilder()
	var version int
	e.pool.QueryRow(ctx, "SELECT metadata_version FROM core.workspace WHERE id = $1", tc.WorkspaceID).Scan(&version)
	objConfig, err := configBuilder.BuildConfig(ctx, tc.WorkspaceID, in.ObjectName, version)
	if err != nil {
		return nil, fmt.Errorf("object '%s' not found in this workspace", in.ObjectName)
	}
	tableName := objConfig.TableName
	whereClause, args := buildWhereClause(in.Filters)

	var aggExpr string
	switch in.Aggregation {
	case "count":
		aggExpr = "COUNT(*)"
	case "sum", "avg", "min", "max":
		if in.AggregationField == "" {
			return nil, fmt.Errorf("%s aggregation requires aggregation_field", in.Aggregation)
		}
		col := camelToSnakeSimple(in.AggregationField)
		aggExpr = fmt.Sprintf("%s(%s)", strings.ToUpper(in.Aggregation), col)
	default:
		return nil, fmt.Errorf("unknown aggregation: %s", in.Aggregation)
	}

	query := fmt.Sprintf("SELECT %s FROM %s.%s", aggExpr, tc.Schema, tableName)
	if whereClause != "" {
		query += " WHERE " + whereClause
	}

	var value any
	err = e.pool.QueryRow(ctx, query, args...).Scan(&value)
	if err != nil {
		return nil, fmt.Errorf("aggregation query: %w", err)
	}

	result := map[string]any{
		"object":      in.ObjectName,
		"aggregation": in.Aggregation,
		"field":       in.AggregationField,
		"value":       value,
	}
	return json.Marshal(result)
}

func buildFilterMap(filters []filterDef) map[string]any {
	if len(filters) == 0 {
		return nil
	}
	result := make(map[string]any)
	for _, f := range filters {
		opMap := map[string]any{}
		switch f.Operator {
		case "eq":
			opMap["eq"] = f.Value
		case "neq":
			opMap["neq"] = f.Value
		case "gt":
			opMap["gt"] = f.Value
		case "gte":
			opMap["gte"] = f.Value
		case "lt":
			opMap["lt"] = f.Value
		case "lte":
			opMap["lte"] = f.Value
		case "like":
			opMap["like"] = fmt.Sprintf("%%%v%%", f.Value)
		case "in":
			opMap["in"] = f.Value
		default:
			opMap["eq"] = f.Value
		}
		result[f.Field] = opMap
	}
	return result
}

func buildWhereClause(filters []filterDef) (string, []any) {
	if len(filters) == 0 {
		return "", nil
	}
	var conditions []string
	var args []any
	for i, f := range filters {
		col := camelToSnakeSimple(f.Field)
		argIdx := i + 1
		switch f.Operator {
		case "eq":
			conditions = append(conditions, fmt.Sprintf("%s = $%d", col, argIdx))
		case "neq":
			conditions = append(conditions, fmt.Sprintf("%s != $%d", col, argIdx))
		case "gt":
			conditions = append(conditions, fmt.Sprintf("%s > $%d", col, argIdx))
		case "gte":
			conditions = append(conditions, fmt.Sprintf("%s >= $%d", col, argIdx))
		case "lt":
			conditions = append(conditions, fmt.Sprintf("%s < $%d", col, argIdx))
		case "lte":
			conditions = append(conditions, fmt.Sprintf("%s <= $%d", col, argIdx))
		case "like":
			conditions = append(conditions, fmt.Sprintf("%s ILIKE $%d", col, argIdx))
			f.Value = fmt.Sprintf("%%%v%%", f.Value)
		default:
			conditions = append(conditions, fmt.Sprintf("%s = $%d", col, argIdx))
		}
		args = append(args, f.Value)
	}
	return strings.Join(conditions, " AND "), args
}

func camelToSnakeSimple(s string) string {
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
