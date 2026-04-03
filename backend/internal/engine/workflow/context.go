package workflow

import (
	"regexp"
	"strings"
)

// ExecutionContext carries data through workflow node execution.
// It holds the triggering record's data, accumulated outputs from
// previous nodes, and user-defined variables.
type ExecutionContext struct {
	Record    map[string]interface{} // snapshot of the trigger record
	Variables map[string]interface{} // accumulated node outputs and user variables
}

// NewContext creates a context from a trigger record's data.
func NewContext(recordData map[string]interface{}) *ExecutionContext {
	return &ExecutionContext{
		Record:    recordData,
		Variables: make(map[string]interface{}),
	}
}

var templatePattern = regexp.MustCompile(`\{\{(\w+)\.(\w+)\}\}`)

// ResolveTemplate substitutes {{record.fieldName}} and {{var.key}}
// patterns in a template string with values from the context.
func (c *ExecutionContext) ResolveTemplate(tmpl string) string {
	return templatePattern.ReplaceAllStringFunc(tmpl, func(match string) string {
		parts := templatePattern.FindStringSubmatch(match)
		if len(parts) != 3 {
			return match
		}
		scope, key := parts[1], parts[2]
		switch scope {
		case "record":
			if v, ok := c.Record[key]; ok {
				return toString(v)
			}
			// try snake_case version
			snake := camelToSnake(key)
			if v, ok := c.Record[snake]; ok {
				return toString(v)
			}
		case "var":
			if v, ok := c.Variables[key]; ok {
				return toString(v)
			}
		}
		return match
	})
}

// ResolveConfig recursively resolves template strings in a config map.
func (c *ExecutionContext) ResolveConfig(config map[string]interface{}) map[string]interface{} {
	resolved := make(map[string]interface{}, len(config))
	for k, v := range config {
		switch val := v.(type) {
		case string:
			resolved[k] = c.ResolveTemplate(val)
		case map[string]interface{}:
			resolved[k] = c.ResolveConfig(val)
		default:
			resolved[k] = v
		}
	}
	return resolved
}

// SetNodeOutput stores a node's output in the variables map.
func (c *ExecutionContext) SetNodeOutput(nodeID string, output map[string]interface{}) {
	c.Variables[nodeID] = output
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	default:
		return strings.TrimRight(strings.TrimRight(
			strings.Replace(
				strings.Replace(
					func() string {
						b, _ := jsonMarshal(val)
						return string(b)
					}(), "\"", "", -1),
				"\n", "", -1),
			" "), "\t")
	}
}

func camelToSnake(s string) string {
	var result []byte
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, byte(c)+32)
		} else {
			result = append(result, byte(c))
		}
	}
	return string(result)
}
