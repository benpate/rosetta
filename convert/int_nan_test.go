package convert

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestIntOk_NaN proves that NaN, which has no integer value, takes the default in every form.
func TestIntOk_NaN(t *testing.T) {

	inputs := map[string]any{
		"float64": math.NaN(),
		"float32": float32(math.NaN()),
		"Floater": testFloater(math.NaN()),
		"slice":   []any{math.NaN()},
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {

			asInt, ok := IntOk(input, 7)
			require.False(t, ok)
			require.Equal(t, 7, asInt)

			asInt32, ok := Int32Ok(input, 7)
			require.False(t, ok)
			require.Equal(t, int32(7), asInt32)

			asInt64, ok := Int64Ok(input, 7)
			require.False(t, ok)
			require.Equal(t, int64(7), asInt64)
		})
	}

	// Infinity is still a number out of range, so it clamps
	clamped, ok := Int64Ok(math.Inf(1), 7)
	require.False(t, ok)
	require.Equal(t, int64(math.MaxInt64), clamped)
}
