package workflow

import (
	"strconv"
	"strings"
)

// EvalCondition evaluates a condition node's config against the workflow context.
// Returns true if the condition matches, false otherwise.
// Config shape: {"field": "amount", "operator": "gt", "value": "5000"}
func EvalCondition(config map[string]interface{}, ctx *ExecutionContext) bool {
	field, _ := config["field"].(string)
	operator, _ := config["operator"].(string)
	expected, _ := config["value"].(string)

	if field == "" || operator == "" {
		return false
	}

	// Get actual value from record
	actual := getFieldValue(field, ctx)

	switch operator {
	case "eq", "equals":
		return actual == expected
	case "neq", "not_equals":
		return actual != expected
	case "gt", "greater_than":
		return compareNumeric(actual, expected) > 0
	case "lt", "less_than":
		return compareNumeric(actual, expected) < 0
	case "gte", "greater_or_equal":
		return compareNumeric(actual, expected) >= 0
	case "lte", "less_or_equal":
		return compareNumeric(actual, expected) <= 0
	case "contains":
		return strings.Contains(strings.ToLower(actual), strings.ToLower(expected))
	case "is_null":
		return actual == "" || actual == "null" || actual == "<nil>"
	case "is_not_null":
		return actual != "" && actual != "null" && actual != "<nil>"
	default:
		return false
	}
}

func getFieldValue(field string, ctx *ExecutionContext) string {
	// Try camelCase first
	if v, ok := ctx.Record[field]; ok {
		return toString(v)
	}
	// Try snake_case
	snake := camelToSnake(field)
	if v, ok := ctx.Record[snake]; ok {
		return toString(v)
	}
	return ""
}

func compareNumeric(a, b string) int {
	fa, errA := strconv.ParseFloat(a, 64)
	fb, errB := strconv.ParseFloat(b, 64)
	if errA != nil || errB != nil {
		// Fall back to string comparison
		return strings.Compare(a, b)
	}
	if fa < fb {
		return -1
	}
	if fa > fb {
		return 1
	}
	return 0
}
