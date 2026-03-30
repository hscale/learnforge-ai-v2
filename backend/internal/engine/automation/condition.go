package automation

import (
	"fmt"
	"strings"
)

// EvaluateCondition checks if a record matches a condition expression.
// Conditions are simple field comparisons for now (CEL later).
//
// Format: {"field": "stage", "operator": "eq", "value": "Won"}
// Or compound: {"and": [cond1, cond2]} / {"or": [cond1, cond2]}
func EvaluateCondition(condition map[string]interface{}, record map[string]interface{}) bool {
	if condition == nil || len(condition) == 0 {
		return true
	}

	// Compound: and
	if andConds, ok := condition["and"]; ok {
		if conds, ok := andConds.([]interface{}); ok {
			for _, c := range conds {
				if cm, ok := c.(map[string]interface{}); ok {
					if !EvaluateCondition(cm, record) {
						return false
					}
				}
			}
			return true
		}
	}

	// Compound: or
	if orConds, ok := condition["or"]; ok {
		if conds, ok := orConds.([]interface{}); ok {
			for _, c := range conds {
				if cm, ok := c.(map[string]interface{}); ok {
					if EvaluateCondition(cm, record) {
						return true
					}
				}
			}
			return false
		}
	}

	// Simple field comparison
	field, _ := condition["field"].(string)
	operator, _ := condition["operator"].(string)
	value := condition["value"]

	if field == "" || operator == "" {
		return true
	}

	recordValue := record[field]
	return compareValues(recordValue, operator, value)
}

func compareValues(recordValue interface{}, operator string, condValue interface{}) bool {
	// Convert to strings for comparison
	rv := fmt.Sprintf("%v", recordValue)
	cv := fmt.Sprintf("%v", condValue)

	switch strings.ToLower(operator) {
	case "eq", "equals", "=":
		return rv == cv
	case "neq", "not_equals", "!=":
		return rv != cv
	case "contains":
		return strings.Contains(strings.ToLower(rv), strings.ToLower(cv))
	case "starts_with":
		return strings.HasPrefix(strings.ToLower(rv), strings.ToLower(cv))
	case "is_null":
		return recordValue == nil
	case "is_not_null":
		return recordValue != nil
	default:
		return false
	}
}
