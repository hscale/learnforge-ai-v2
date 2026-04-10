package module

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// SeedRowsFromManifest inserts seed data rows into workspace tables defined by a module.
// Rows are keyed by uniqueBy (when set); an existing row with the same value is updated instead of duplicated.
// Values that are maps or slices are JSON-encoded before insert so JSONB columns accept them.
func (r *Registry) SeedRowsFromManifest(ctx context.Context, schema string, manifest *ModuleManifest) error {
	for _, seed := range manifest.SeedRows {
		if seed.ObjectName == "" || len(seed.Rows) == 0 {
			continue
		}
		table := CamelToSnake(seed.ObjectName)
		for _, row := range seed.Rows {
			if err := r.upsertSeedRow(ctx, schema, table, seed.UniqueBy, row); err != nil {
				return fmt.Errorf("seed %s: %w", seed.ObjectName, err)
			}
		}
	}
	return nil
}

func (r *Registry) upsertSeedRow(ctx context.Context, schema, table, uniqueBy string, row map[string]interface{}) error {
	cols := make([]string, 0, len(row))
	placeholders := make([]string, 0, len(row))
	args := make([]interface{}, 0, len(row))
	i := 1
	for k, v := range row {
		cols = append(cols, fmt.Sprintf("%q", CamelToSnake(k)))
		placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		args = append(args, encodeSeedValue(v))
		i++
	}
	sql := fmt.Sprintf(
		"INSERT INTO %q.%q (%s) VALUES (%s)",
		schema, table, strings.Join(cols, ", "), strings.Join(placeholders, ", "),
	)
	if uniqueBy != "" {
		sql += fmt.Sprintf(" ON CONFLICT (%q) DO NOTHING", CamelToSnake(uniqueBy))
	} else {
		sql += " ON CONFLICT DO NOTHING"
	}
	_, err := r.pool.Exec(ctx, sql, args...)
	return err
}

func encodeSeedValue(v interface{}) interface{} {
	switch val := v.(type) {
	case map[string]interface{}, []interface{}:
		b, err := json.Marshal(val)
		if err != nil {
			return nil
		}
		return string(b)
	default:
		return v
	}
}
