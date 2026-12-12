package sliceof

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// testSliceClone confirms that clone copies original, keeps nil nil, and shares no memory with it
func testSliceClone[S ~[]V, V any](t *testing.T, original S, clone func(S) S, changed V) {

	// A nil slice stays nil
	require.Nil(t, clone(nil))

	// An empty slice stays empty, and is not nil
	empty := clone(S{})
	require.NotNil(t, empty)
	require.Empty(t, empty)

	// A populated slice copies every value
	result := clone(original)
	require.Equal(t, original, result)

	// A write to the clone does not reach the original
	before := original[0]
	result[0] = changed
	require.Equal(t, before, original[0])

}

func TestString_Clone(t *testing.T) {
	testSliceClone(t, String{"one", "two"}, String.Clone, "changed")
}

func TestInt_Clone(t *testing.T) {
	testSliceClone(t, Int{1, 2}, Int.Clone, 99)
}

func TestFloat_Clone(t *testing.T) {
	testSliceClone(t, Float{1.5, 2.5}, Float.Clone, 99.5)
}
