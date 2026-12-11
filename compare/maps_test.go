package compare

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMaps_Equal(t *testing.T) {
	a := map[string]int{"x": 1, "y": 2}
	b := map[string]int{"x": 1, "y": 2}
	require.True(t, Maps(a, b))
}

func TestMaps_DifferentLength(t *testing.T) {
	a := map[string]int{"x": 1}
	b := map[string]int{"x": 1, "y": 2}
	require.False(t, Maps(a, b))
}

func TestMaps_MissingKey(t *testing.T) {
	a := map[string]int{"x": 1, "y": 2}
	b := map[string]int{"x": 1, "z": 2}
	require.False(t, Maps(a, b))
}

func TestMaps_DifferentValue(t *testing.T) {
	a := map[string]int{"x": 1, "y": 2}
	b := map[string]int{"x": 1, "y": 99}
	require.False(t, Maps(a, b))
}

func TestMaps_Empty(t *testing.T) {
	require.True(t, Maps(map[string]int{}, map[string]int{}))
}

func TestMaps_StringValues(t *testing.T) {
	a := map[string]string{"a": "one", "b": "two"}
	b := map[string]string{"a": "one", "b": "two"}
	require.True(t, Maps(a, b))
}

// TestMaps_Uncomparable proves that values == cannot compare are compared by their contents.
func TestMaps_Uncomparable(t *testing.T) {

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
				require.Equal(t, test.want, Maps(original, test.other))
			})
		})
	}
}
