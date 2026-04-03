package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AnalyzeProcessesExecutor implements the analyze_processes tool.
type AnalyzeProcessesExecutor struct {
	pool *pgxpool.Pool
}

// NewAnalyzeProcessesExecutor creates an analyze_processes tool executor.
func NewAnalyzeProcessesExecutor(pool *pgxpool.Pool) *AnalyzeProcessesExecutor {
	return &AnalyzeProcessesExecutor{pool: pool}
}

type analyzeProcessesInput struct {
	WorkflowID    string `json:"workflow_id,omitempty"`
	TimeRangeDays int    `json:"time_range_days,omitempty"`
	Metric        string `json:"metric,omitempty"`
}

func (e *AnalyzeProcessesExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in analyzeProcessesInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	if in.TimeRangeDays <= 0 {
		in.TimeRangeDays = 30
	}
	if in.Metric == "" {
		in.Metric = "overview"
	}

	switch in.Metric {
	case "execution_time":
		return e.queryExecutionTimes(ctx, tc, in)
	case "failure_rate":
		return e.queryFailureRates(ctx, tc, in)
	case "bottlenecks":
		return e.queryBottlenecks(ctx, tc, in)
	case "throughput":
		return e.queryThroughput(ctx, tc, in)
	case "overview":
		return e.queryOverview(ctx, tc, in)
	default:
		return nil, fmt.Errorf("unknown metric: %s", in.Metric)
	}
}

func (e *AnalyzeProcessesExecutor) queryExecutionTimes(ctx context.Context, tc ToolContext, in analyzeProcessesInput) (json.RawMessage, error) {
	query := `
		SELECT wd.name,
		       COUNT(*) as total,
		       AVG(EXTRACT(EPOCH FROM (wi.completed_at - wi.started_at))) as avg_seconds,
		       PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (wi.completed_at - wi.started_at))) as p95_seconds
		FROM metadata.workflow_instance wi
		JOIN metadata.workflow_definition wd ON wd.id = wi.workflow_id
		WHERE wi.workspace_id = $1
		  AND wi.started_at >= NOW() - INTERVAL '1 day' * $2
		  AND wi.completed_at IS NOT NULL
		GROUP BY wd.name
		ORDER BY avg_seconds DESC
	`
	rows, err := e.pool.Query(ctx, query, tc.WorkspaceID, in.TimeRangeDays)
	if err != nil {
		return noDataResponse("No workflow execution data available yet.")
	}
	defer rows.Close()

	var results []map[string]any
	for rows.Next() {
		var name string
		var total int
		var avgSec, p95Sec *float64
		if err := rows.Scan(&name, &total, &avgSec, &p95Sec); err != nil {
			continue
		}
		results = append(results, map[string]any{
			"workflow":     name,
			"total_runs":   total,
			"avg_seconds":  avgSec,
			"p95_seconds":  p95Sec,
		})
	}

	if len(results) == 0 {
		return noDataResponse("No completed workflow executions found in the specified time range.")
	}

	return json.Marshal(map[string]any{
		"metric":          "execution_time",
		"time_range_days": in.TimeRangeDays,
		"workflows":       results,
	})
}

func (e *AnalyzeProcessesExecutor) queryFailureRates(ctx context.Context, tc ToolContext, in analyzeProcessesInput) (json.RawMessage, error) {
	query := `
		SELECT wd.name,
		       COUNT(*) as total,
		       COUNT(*) FILTER (WHERE wi.status = 'failed') as failed,
		       ROUND(COUNT(*) FILTER (WHERE wi.status = 'failed')::numeric / NULLIF(COUNT(*), 0) * 100, 1) as failure_pct
		FROM metadata.workflow_instance wi
		JOIN metadata.workflow_definition wd ON wd.id = wi.workflow_id
		WHERE wi.workspace_id = $1
		  AND wi.started_at >= NOW() - INTERVAL '1 day' * $2
		GROUP BY wd.name
		ORDER BY failure_pct DESC NULLS LAST
	`
	rows, err := e.pool.Query(ctx, query, tc.WorkspaceID, in.TimeRangeDays)
	if err != nil {
		return noDataResponse("No workflow execution data available yet.")
	}
	defer rows.Close()

	var results []map[string]any
	for rows.Next() {
		var name string
		var total, failed int
		var failurePct *float64
		if err := rows.Scan(&name, &total, &failed, &failurePct); err != nil {
			continue
		}
		results = append(results, map[string]any{
			"workflow":       name,
			"total_runs":     total,
			"failed_runs":    failed,
			"failure_percent": failurePct,
		})
	}

	if len(results) == 0 {
		return noDataResponse("No workflow executions found in the specified time range.")
	}

	return json.Marshal(map[string]any{
		"metric":          "failure_rate",
		"time_range_days": in.TimeRangeDays,
		"workflows":       results,
	})
}

func (e *AnalyzeProcessesExecutor) queryBottlenecks(ctx context.Context, tc ToolContext, in analyzeProcessesInput) (json.RawMessage, error) {
	query := `
		SELECT wd.name, wse.node_type, wse.node_label,
		       AVG(EXTRACT(EPOCH FROM (wse.completed_at - wse.started_at))) as avg_seconds,
		       COUNT(*) as executions
		FROM metadata.workflow_step_execution wse
		JOIN metadata.workflow_instance wi ON wi.id = wse.instance_id
		JOIN metadata.workflow_definition wd ON wd.id = wi.workflow_id
		WHERE wi.workspace_id = $1
		  AND wse.started_at >= NOW() - INTERVAL '1 day' * $2
		  AND wse.completed_at IS NOT NULL
		GROUP BY wd.name, wse.node_type, wse.node_label
		ORDER BY avg_seconds DESC
		LIMIT 10
	`
	rows, err := e.pool.Query(ctx, query, tc.WorkspaceID, in.TimeRangeDays)
	if err != nil {
		return noDataResponse("No step execution data available yet.")
	}
	defer rows.Close()

	var results []map[string]any
	for rows.Next() {
		var wfName, nodeType, nodeLabel string
		var avgSec *float64
		var executions int
		if err := rows.Scan(&wfName, &nodeType, &nodeLabel, &avgSec, &executions); err != nil {
			continue
		}
		results = append(results, map[string]any{
			"workflow":    wfName,
			"step_type":   nodeType,
			"step_label":  nodeLabel,
			"avg_seconds": avgSec,
			"executions":  executions,
		})
	}

	if len(results) == 0 {
		return noDataResponse("No step execution data found. Run some workflows first to see bottleneck analysis.")
	}

	return json.Marshal(map[string]any{
		"metric":          "bottlenecks",
		"time_range_days": in.TimeRangeDays,
		"slowest_steps":   results,
	})
}

func (e *AnalyzeProcessesExecutor) queryThroughput(ctx context.Context, tc ToolContext, in analyzeProcessesInput) (json.RawMessage, error) {
	query := `
		SELECT DATE(wi.started_at) as day,
		       COUNT(*) as total,
		       COUNT(*) FILTER (WHERE wi.status = 'completed') as completed,
		       COUNT(*) FILTER (WHERE wi.status = 'failed') as failed
		FROM metadata.workflow_instance wi
		WHERE wi.workspace_id = $1
		  AND wi.started_at >= NOW() - INTERVAL '1 day' * $2
		GROUP BY DATE(wi.started_at)
		ORDER BY day DESC
	`
	rows, err := e.pool.Query(ctx, query, tc.WorkspaceID, in.TimeRangeDays)
	if err != nil {
		return noDataResponse("No workflow execution data available yet.")
	}
	defer rows.Close()

	var results []map[string]any
	for rows.Next() {
		var day string
		var total, completed, failed int
		if err := rows.Scan(&day, &total, &completed, &failed); err != nil {
			continue
		}
		results = append(results, map[string]any{
			"date":      day,
			"total":     total,
			"completed": completed,
			"failed":    failed,
		})
	}

	if len(results) == 0 {
		return noDataResponse("No workflow executions found in the specified time range.")
	}

	return json.Marshal(map[string]any{
		"metric":          "throughput",
		"time_range_days": in.TimeRangeDays,
		"daily":           results,
	})
}

func (e *AnalyzeProcessesExecutor) queryOverview(ctx context.Context, tc ToolContext, in analyzeProcessesInput) (json.RawMessage, error) {
	var totalWf, totalExec, completed, failed, running int

	e.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM metadata.workflow_definition WHERE workspace_id = $1 AND status = 'active'",
		tc.WorkspaceID).Scan(&totalWf)

	e.pool.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE status = 'completed'),
		       COUNT(*) FILTER (WHERE status = 'failed'),
		       COUNT(*) FILTER (WHERE status = 'running')
		FROM metadata.workflow_instance
		WHERE workspace_id = $1
		  AND started_at >= NOW() - INTERVAL '1 day' * $2
	`, tc.WorkspaceID, in.TimeRangeDays).Scan(&totalExec, &completed, &failed, &running)

	result := map[string]any{
		"metric":              "overview",
		"time_range_days":     in.TimeRangeDays,
		"active_workflows":    totalWf,
		"total_executions":    totalExec,
		"completed":           completed,
		"failed":              failed,
		"running":             running,
	}

	if totalExec == 0 {
		result["message"] = "No workflow executions found in this time range. Activate some workflows and trigger events to see execution data."
	}

	return json.Marshal(result)
}

func noDataResponse(message string) (json.RawMessage, error) {
	return json.Marshal(map[string]any{
		"message": message,
		"data":    nil,
	})
}
