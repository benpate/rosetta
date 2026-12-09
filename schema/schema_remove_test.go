package schema

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

func TestRemove_A(t *testing.T) {

	array := newTestArrayA()
	schema := New(testArrayA_Schema())

	require.Equal(t, 3, array.Length())
	require.Equal(t, "one", array[0])
	require.Equal(t, "two", array[1])
	require.Equal(t, "three", array[2])

	require.True(t, schema.Remove(&array, "1"))
	require.Equal(t, 2, array.Length())
	require.Equal(t, "one", array[0])
	require.Equal(t, "three", array[1])
}

func TestRemove_B(t *testing.T) {

	value := newTestStructA()
	schema := New(testStructA_Schema())

	require.Equal(t, 3, value.Array.Length())
	require.Equal(t, "one", value.Array[0])
	require.Equal(t, "two", value.Array[1])
	require.Equal(t, "three", value.Array[2])

	require.True(t, schema.Remove(&value, "array.1"))
	require.Equal(t, 2, value.Array.Length())
	require.Equal(t, "one", value.Array[0])
	require.Equal(t, "three", value.Array[1])
}

func TestRemove_Errors(t *testing.T) {

	value := newTestStructA()
	schema := New(testStructA_Schema())

	require.False(t, schema.Remove(&value, "array.other.wrong"))
	require.False(t, schema.Remove(&value, "still-wrong"))
}

// removeTags is a struct whose GetPointer returns the address of its list, as Emissary's models do
type removeTags struct{ Tags sliceof.Any }

// GetPointer returns the address of the Tags list
func (r *removeTags) GetPointer(name string) (any, bool) {
	if name == "tags" {
		return &r.Tags, true
	}
	return nil, false
}

// TestRemove_PastEnd proves that a path past the end of a list removes nothing and grows nothing,
// with or without a MaxLength on the Array, while an index inside the list still removes its item
func TestRemove_PastEnd(t *testing.T) {

	items := Object{Properties: ElementMap{"a": String{}}}

	schemas := map[string]Schema{
		"bounded":   New(Object{Properties: ElementMap{"tags": Array{Items: items, MaxLength: 2}}}),
		"unbounded": New(Object{Properties: ElementMap{"tags": Array{Items: items}}}),
	}

	for name, schema := range schemas {
		t.Run(name, func(t *testing.T) {

			value := removeTags{Tags: sliceof.Any{mapof.Any{"a": "x"}}}

			require.False(t, schema.Remove(&value, "tags.500000.a"))
			require.False(t, schema.Remove(&value, "tags.500000"))
			require.False(t, schema.Remove(&value, "tags.1"))
			require.False(t, schema.Remove(&value, "tags.next"))
			require.Equal(t, sliceof.Any{mapof.Any{"a": "x"}}, value.Tags)

			require.True(t, schema.Remove(&value, "tags.0"))
			require.Empty(t, value.Tags)
		})
	}
}

// TestRemove_UndefinedPath proves that a path the schema does not define removes nothing, where a
// map used to report a key it did not have as removed
func TestRemove_UndefinedPath(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"tags": Array{Items: Object{Properties: ElementMap{"a": String{}}}},
	}})

	value := removeTags{Tags: sliceof.Any{mapof.Any{"a": "x"}}}

	require.False(t, schema.Remove(&value, ""))
	require.False(t, schema.Remove(&value, "tags."))
	require.False(t, schema.Remove(&value, "tags.0.zzz"))
	require.False(t, schema.Remove(&value, "other.0"))
	require.Equal(t, sliceof.Any{mapof.Any{"a": "x"}}, value.Tags)
}
