package scalars

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ParseUUID parses a string to UUID.
func ParseUUID(v interface{}) (uuid.UUID, error) {
	switch v := v.(type) {
	case string:
		return uuid.Parse(v)
	default:
		return uuid.Nil, fmt.Errorf("invalid UUID type: %T", v)
	}
}

// FormatDateTime formats a time to ISO 8601.
func FormatDateTime(t time.Time) string {
	return t.Format(time.RFC3339Nano)
}

// ParseDateTime parses an ISO 8601 string to time.Time.
func ParseDateTime(v interface{}) (time.Time, error) {
	switch v := v.(type) {
	case string:
		return time.Parse(time.RFC3339Nano, v)
	default:
		return time.Time{}, fmt.Errorf("invalid DateTime type: %T", v)
	}
}

// ParseJSON parses arbitrary JSON.
func ParseJSON(v interface{}) (map[string]interface{}, error) {
	switch v := v.(type) {
	case map[string]interface{}:
		return v, nil
	case string:
		var m map[string]interface{}
		err := json.Unmarshal([]byte(v), &m)
		return m, err
	default:
		return nil, fmt.Errorf("invalid JSON type: %T", v)
	}
}
