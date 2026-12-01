package funcmap

import (
	"testing"

	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

func TestStringFuncs(t *testing.T) {

	f := All()

	require.Equal(t, "42", f["string"].(func(any) string)(42))

	split := f["split"].(func(string, string) sliceof.String)
	require.Equal(t, sliceof.String{"a", "b", "c"}, split("a,b,c", ","))
	require.Equal(t, sliceof.String{}, split("", ","))

	require.Equal(t, "abc", f["join"].(func(...string) string)("a", "b", "c"))

	appendFn := f["append"].(func([]string, []string) sliceof.String)
	require.Equal(t, sliceof.String{"a", "b", "c"}, appendFn([]string{"a"}, []string{"b", "c"}))

	pluralize := f["pluralize"].(func(any, string, string) string)
	require.Equal(t, "item", pluralize(1, "item", "items"))
	require.Equal(t, "items", pluralize(2, "item", "items"))

	require.Equal(t, "hello", f["lowerCase"].(func(any) string)("HELLO"))
	require.Equal(t, "trimmed", f["trim"].(func(string) string)("  trimmed  "))

	hasPrefix := f["hasPrefix"].(func(string, string) bool)
	require.True(t, hasPrefix("hello world", "hello"))
	require.False(t, hasPrefix("hello world", "world"))

	require.Equal(t, "a1b2", f["concat"].(func(...any) string)("a", 1, "b", 2))
}

// TestAppend_LeavesSharedDataAlone pins that `append` never writes into the caller's backing array.
func TestAppend_LeavesSharedDataAlone(t *testing.T) {

	appendFn := All()["append"].(func([]string, []string) sliceof.String)

	// A slice with spare capacity, as shared template data often has
	backing := []string{"a", "b", "untouched", "untouched"}
	shared := backing[:2]

	resultA := appendFn(shared, []string{"REQUEST-A"})
	resultB := appendFn(shared, []string{"REQUEST-B"})

	require.Equal(t, sliceof.String{"a", "b", "REQUEST-A"}, resultA, "a later call must not overwrite an earlier result")
	require.Equal(t, sliceof.String{"a", "b", "REQUEST-B"}, resultB)
	require.Equal(t, []string{"a", "b", "untouched", "untouched"}, backing, "the caller's data is not written to")
}
