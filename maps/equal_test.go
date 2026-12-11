package maps

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEqual(t *testing.T) {

	map1 := map[string]int{"a": 1, "b": 2, "c": 3}
	map2 := map[string]int{"a": 1, "b": 2, "c": 3}

	require.True(t, Equal(map1, map2))
	require.False(t, NotEqual(map1, map2))
}

func TestEqual_DifferentLengths(t *testing.T) {

	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map[string]int{"a": 1, "b": 2, "c": 3}

	require.False(t, Equal(map1, map2))
	require.True(t, NotEqual(map1, map2))
}

func TestEqual_DifferentValues(t *testing.T) {

	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map[string]int{"a": 1, "b": 99}

	require.False(t, Equal(map1, map2))
	require.True(t, NotEqual(map1, map2))
}

func TestEqual_DifferentKeys(t *testing.T) {

	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map[string]int{"a": 1, "x": 2}

	require.False(t, Equal(map1, map2))
}

func TestEqual_Empty(t *testing.T) {

	require.True(t, Equal(map[string]int{}, map[string]int{}))
	require.True(t, Equal(map[string]string(nil), map[string]string(nil)))
}

func TestEqual_Strings(t *testing.T) {

	map1 := map[string]string{"first": "one", "second": "two"}
	map2 := map[string]string{"first": "one", "second": "two"}

	require.True(t, Equal(map1, map2))
}

// TestEqual_DifferentKeysWithZeroValues proves that two maps with different keys are not equal
// when their values are zero values. A missing key reads as the zero value, which used to match.
func TestEqual_DifferentKeysWithZeroValues(t *testing.T) {

	require.False(t, Equal(map[string]int{"a": 0}, map[string]int{"b": 0}))
	require.True(t, NotEqual(map[string]int{"a": 0}, map[string]int{"b": 0}))

	require.False(t, Equal(map[string]string{"a": ""}, map[string]string{"b": "x"}))
	require.False(t, Equal(map[string]bool{"a": false}, map[string]bool{"b": false}))
	require.False(t, Equal(map[string]float64{"a": 0, "b": 1}, map[string]float64{"b": 1, "c": 0}))

	// The same keys with zero values are still equal
	require.True(t, Equal(map[string]int{"a": 0}, map[string]int{"a": 0}))
	require.True(t, Equal(map[string]string{"a": ""}, map[string]string{"a": ""}))
}

// TestEqual_Uncomparable proves that values == cannot compare are compared by their contents.
func TestEqual_Uncomparable(t *testing.T) {

	original := map[string]any{"list": []int{1}, "map": map[string]any{"a": 1}, "text": "a"}

	tests := map[string]struct {
		other map[string]any
		want  bool
	}{
		"same contents":      {map[string]any{"list": []int{1}, "map": map[string]any{"a": 1}, "text": "a"}, true},
		"different slice":    {map[string]any{"list": []int{2}, "map": map[string]any{"a": 1}, "text": "a"}, false},
		"different map":      {map[string]any{"list": []int{1}, "map": map[string]any{"a": 2}, "text": "a"}, false},
		"slice versus value": {map[string]any{"list": "x", "map": map[string]any{"a": 1}, "text": "a"}, false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				require.Equal(t, test.want, Equal(original, test.other))
				require.Equal(t, !test.want, NotEqual(original, test.other))
			})
		})
	}
}
