package mapof

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAny_GetSliceOfMap_NilPointers proves that a stored nil pointer reads as an empty list.
func TestAny_GetSliceOfMap_NilPointers(t *testing.T) {

	inputs := map[string]any{
		"*Any":   (*Any)(nil),
		"*[]Any": (*[]Any)(nil),
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				result := Any{"x": input}.GetSliceOfMap("x")
				require.NotNil(t, result)
				require.Empty(t, result)
			})
		})
	}

	// Pointers that hold a value are still read
	single := Any{"k": "v"}
	require.Equal(t, []Any{single}, Any{"x": &single}.GetSliceOfMap("x"))

	list := []Any{single}
	require.Equal(t, list, Any{"x": &list}.GetSliceOfMap("x"))
}
