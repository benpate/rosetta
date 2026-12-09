package schema

import (
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// TestGet_EmptySegment checks that a path with an empty segment names nothing in Get and GetElement,
// as it already does in Set and Remove, while the empty path still names the whole object.
func TestGet_EmptySegment(t *testing.T) {

	s := New(Object{Properties: ElementMap{
		"name": String{},
		"sub":  Object{Properties: ElementMap{"a": String{}}},
		"tags": Array{Items: String{}},
	}})

	value := mapof.Any{"name": "n", "sub": mapof.Any{"a": "A"}, "tags": sliceof.Any{"t"}}

	for _, path := range []string{"name.", ".name", "sub.a.", ".sub.a", "sub..a", "tags.0.", ".tags.0", "tags.", "sub.", "."} {

		_, err := s.Get(value, path)
		require.Error(t, err, path)
		require.Equal(t, 400, derp.ErrorCode(err), path)

		_, found := s.GetElement(path)
		require.False(t, found, path)

		require.Error(t, s.Set(&value, path, "x"), path)
		require.False(t, s.Remove(&value, path), path)
	}

	// The empty path names the whole object, and a full path still reads
	whole, err := s.Get(value, "")
	require.NoError(t, err)
	require.Equal(t, value, whole)

	_, found := s.GetElement("")
	require.True(t, found)

	got, err := s.Get(value, "sub.a")
	require.NoError(t, err)
	require.Equal(t, "A", got)
}
