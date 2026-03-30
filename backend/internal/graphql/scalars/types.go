package scalars

import "time"

// DateTime is a time.Time alias for GraphQL DateTime scalar.
type DateTime = time.Time

// JSONMap is a map alias for GraphQL JSON scalar.
type JSONMap = map[string]interface{}

// BigFloat is a float64 alias for GraphQL BigFloat scalar.
type BigFloat = float64

// Cursor is a string alias for GraphQL Cursor scalar.
type Cursor = string
