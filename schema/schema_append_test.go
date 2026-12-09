package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// appendShape builds an object whose list contains the items, and returns the schema and path that reach
// the list, and a reader that returns the list through the object
type appendShape func(items ...any) (Schema, any, string, func() sliceof.Any)

// TestSchema_Append_Refused proves that a value Set refuses leaves the list as it was, in every shape that
// reaches a list, where a list reached by pointer used to keep the item after the 422
func TestSchema_Append_Refused(t *testing.T) {

	items := String{Enum: []string{"a", "b", "c"}}
	fieldSchema := New(Object{Properties: ElementMap{"tags": Array{Items: items, MaxLength: 2}}})
	rootSchema := New(Array{Items: items, MaxLength: 2})

	shapes := map[string]appendShape{

		"struct field by pointer": func(items ...any) (Schema, any, string, func() sliceof.Any) {
			value := &testTags{Tags: sliceof.Any(items)}
			return fieldSchema, value, "tags", func() sliceof.Any { return value.Tags }
		},

		"map entry by pointer": func(items ...any) (Schema, any, string, func() sliceof.Any) {
			list := sliceof.Any(items)
			value := &mapof.Any{"tags": &list}
			return fieldSchema, value, "tags", func() sliceof.Any { return listOf((*value)["tags"]) }
		},

		"map entry by value": func(items ...any) (Schema, any, string, func() sliceof.Any) {
			value := &mapof.Any{"tags": sliceof.Any(items)}
			return fieldSchema, value, "tags", func() sliceof.Any { return listOf((*value)["tags"]) }
		},

		"root list": func(items ...any) (Schema, any, string, func() sliceof.Any) {
			list := sliceof.Any(items)
			return rootSchema, &list, "", func() sliceof.Any { return list }
		},
	}

	for name, shape := range shapes {
		t.Run(name, func(t *testing.T) {

			// RULE: A value that would make the list too long is refused, and the list keeps both items
			schema, object, path, read := shape("a", "b")
			err := schema.Append(object, path, "c")
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
			require.Contains(t, derp.RootMessage(err), "Maximum array length is 2")
			require.Equal(t, sliceof.Any{"a", "b"}, read())

			// RULE: A value the items' schema refuses is refused, and the list keeps its one item
			schema, object, path, read = shape("a")
			err = schema.Append(object, path, "zzz")
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
			require.Contains(t, derp.RootMessage(err), "Must be one of the specified values")
			require.Equal(t, sliceof.Any{"a"}, read())

			// A value the schema accepts is stored, and is read back through the object
			require.NoError(t, schema.Append(object, path, "b"))
			require.Equal(t, sliceof.Any{"a", "b"}, read())
		})
	}
}

// listOf returns a list that a map stores by value or by pointer
func listOf(value any) sliceof.Any {

	switch typed := value.(type) {

	case sliceof.Any:
		return typed

	case *sliceof.Any:
		return *typed
	}

	return nil
}
