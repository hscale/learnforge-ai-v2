package dashscope

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ParseError is returned when JSON extraction from an AI response fails.
type ParseError struct {
	Raw string
	Err error
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("dashscope: parse JSON: %v (raw: %.200s)", e.Err, e.Raw)
}

// ParseJSON extracts and unmarshals JSON from a Qwen text response.
// Handles responses wrapped in markdown code blocks (```json ... ```).
func ParseJSON[T any](raw string) (T, error) {
	var zero T

	// Strip markdown code fences if present
	cleaned := raw
	if idx := strings.Index(cleaned, "```json"); idx != -1 {
		cleaned = cleaned[idx+7:]
	} else if idx := strings.Index(cleaned, "```"); idx != -1 {
		cleaned = cleaned[idx+3:]
	}
	if idx := strings.LastIndex(cleaned, "```"); idx != -1 {
		cleaned = cleaned[:idx]
	}
	cleaned = strings.TrimSpace(cleaned)

	// Find first { or [ to start JSON extraction
	startObj := strings.IndexByte(cleaned, '{')
	startArr := strings.IndexByte(cleaned, '[')

	start := -1
	var openChar, closeChar byte
	if startObj >= 0 && (startArr < 0 || startObj < startArr) {
		start = startObj
		openChar, closeChar = '{', '}'
	} else if startArr >= 0 {
		start = startArr
		openChar, closeChar = '[', ']'
	}

	if start < 0 {
		return zero, &ParseError{Raw: raw, Err: fmt.Errorf("no JSON object or array found")}
	}

	// Find matching closing bracket with depth tracking
	depth := 0
	inString := false
	escape := false
	end := -1
	for i := start; i < len(cleaned); i++ {
		ch := cleaned[i]
		if escape {
			escape = false
			continue
		}
		if ch == '\\' && inString {
			escape = true
			continue
		}
		if ch == '"' {
			inString = !inString
			continue
		}
		if inString {
			continue
		}
		if ch == openChar {
			depth++
		} else if ch == closeChar {
			depth--
			if depth == 0 {
				end = i + 1
				break
			}
		}
	}

	if end < 0 {
		// Try the whole string from start
		end = len(cleaned)
	}

	jsonStr := cleaned[start:end]

	var result T
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return zero, &ParseError{Raw: raw, Err: err}
	}
	return result, nil
}
