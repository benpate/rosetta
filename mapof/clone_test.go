package mapof

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// testMapClone confirms that clone copies original, keeps nil nil, and shares no memory with it
func testMapClone[M ~map[string]V, V any](t *testing.T, original M, clone func(M) M, changed V) {

	// A nil map stays nil
	require.Nil(t, clone(nil))

	// An empty map stays empty, and is not nil
	empty := clone(M{})
	require.NotNil(t, empty)
	require.Empty(t, empty)

	// A populated map copies every value
	result := clone(original)
	require.Equal(t, original, result)

	// A write to the clone does not reach the original
	before := original["first"]
	result["first"] = changed
	result["added"] = changed
	require.Equal(t, before, original["first"])
	require.NotContains(t, original, "added")
}

func TestString_Clone(t *testing.T) {
	testMapClone(t, String{"first": "one", "second": "two"}, String.Clone, "changed")
}

func TestInt_Clone(t *testing.T) {
	testMapClone(t, Int{"first": 1, "second": 2}, Int.Clone, 99)
}

func TestInt64_Clone(t *testing.T) {
	testMapClone(t, Int64{"first": 1, "second": 2}, Int64.Clone, int64(99))
}

func TestFloat_Clone(t *testing.T) {
	testMapClone(t, Float{"first": 1.5, "second": 2.5}, Float.Clone, 99.5)
}

func TestBool_Clone(t *testing.T) {
	testMapClone(t, Bool{"first": true, "second": false}, Bool.Clone, false)
}
