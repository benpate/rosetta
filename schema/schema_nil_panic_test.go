package schema

import (
	"strings"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// TestSetProperty_PathIsBounded confirms that the exported SetProperty refuses a path that Set
// would refuse, because each segment is one more level of recursion
func TestSetProperty_PathIsBounded(t *testing.T) {

	element := Object{Wildcard: Any{}}

	t.Run("too many segments", func(t *testing.T) {
		path := strings.Repeat("a.", 200_000) + "a"
		err := SetProperty(element, &mapof.Any{}, path, "x")
		require.True(t, derp.IsValidation(err))
		require.Equal(t, "Field path is too deep", derp.RootMessage(err))
	})

	t.Run("too many bytes", func(t *testing.T) {
		path := strings.Repeat("a", maxPathLength+1)
		err := SetProperty(element, &mapof.Any{}, path, "x")
		require.True(t, derp.IsValidation(err))
		require.Equal(t, "Field path is too long", derp.RootMessage(err))
	})

	t.Run("a short path still sets", func(t *testing.T) {
		object := mapof.Any{}
		require.NoError(t, SetProperty(element, &object, "a", "x"))
		require.Equal(t, mapof.Any{"a": "x"}, object)
	})
}

// TestArray_SetIndex_NilList confirms that SetIndex reports failure for a nil list, typed or
// not, instead of panicking
func TestArray_SetIndex_NilList(t *testing.T) {

	element := Array{Items: String{}}

	require.False(t, element.SetIndex(nil, 0, "x"))
	require.False(t, element.SetIndex((*sliceof.Any)(nil), 0, "x"))
	require.False(t, element.SetIndex((*sliceof.String)(nil), 0, "x"))
}

// TestSchema_NilObject confirms that Get, Remove, and Append answer a nil object, typed or
// not and at any depth, with an error or FALSE instead of a panic
func TestSchema_NilObject(t *testing.T) {

	s := New(Object{Properties: ElementMap{
		"list": Array{Items: String{}},
		"data": Object{Properties: ElementMap{"name": String{}}},
	}})

	// A nil object, and a typed-nil map one level down, have nothing to read or delete
	for _, object := range []any{nil, (*mapof.Any)(nil), &mapof.Any{"data": (*mapof.Any)(nil)}} {

		_, err := s.Get(object, "data.name")
		require.Error(t, err)

		require.False(t, s.Remove(object, "data.name"))
	}

	// A nil object has no list to append to
	for _, object := range []any{nil, (*mapof.Any)(nil)} {
		require.Error(t, s.Append(object, "list", "x"))
	}
}
