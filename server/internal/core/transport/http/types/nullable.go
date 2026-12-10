package types

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// Nullable represents a 3-state field for PATCH requests:
// omitted (Set == false), explicitly null (Set == true, Null == true),
// or explicitly set to a value (Set == true, Null == false).
type Nullable[T any] struct {
	Set   bool
	Null  bool
	Value T
}

func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil
	}

	n.Set = true
	if bytes.Equal(trimmed, []byte("null")) {
		n.Null = true
		var zero T
		n.Value = zero
		return nil
	}

	n.Null = false
	return json.Unmarshal(trimmed, &n.Value)
}

// Schema implements huma.SchemaProvider so Huma generates the OpenAPI schema
// of the underlying type T instead of the wrapper struct.
func (n Nullable[T]) Schema(r huma.Registry) *huma.Schema {
	schema := r.Schema(reflect.TypeFor[T](), true, "")
	if schema != nil {
		copied := *schema
		copied.Nullable = true
		return &copied
	}
	return schema
}
