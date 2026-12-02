package mapof

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestMapOfAny_NilPointers proves that a nil pointer to any supported map is refused without a panic.
func TestMapOfAny_NilPointers(t *testing.T) {

	inputs := map[string]any{
		"*Any":                (*Any)(nil),
		"*Template":           (*Template)(nil),
		"*map[string]any":     (*map[string]any)(nil),
		"*map[string]bool":    (*map[string]bool)(nil),
		"*map[string]float64": (*map[string]float64)(nil),
		"*map[string]int":     (*map[string]int)(nil),
		"*map[string]int64":   (*map[string]int64)(nil),
		"*map[string]string":  (*map[string]string)(nil),
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {

			require.NotPanics(t, func() {
				result, ok := MapOfAny(input)
				require.False(t, ok)
				require.Nil(t, result)
			})

			// SetValue reports the refusal as an error, and leaves the map alone
			target := Any{"a": 1}
			require.NotPanics(t, func() {
				require.Error(t, target.SetValue(input))
			})
			require.Equal(t, Any{"a": 1}, target)

			template := Template{"a": "1"}
			require.NotPanics(t, func() {
				require.Error(t, template.SetValue(input))
			})
			require.Equal(t, Template{"a": "1"}, template)
		})
	}

	// A pointer that holds a map is still read
	value := Any{"a": 1}
	result, ok := MapOfAny(&value)
	require.True(t, ok)
	require.Equal(t, value, result)
}
