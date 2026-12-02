package convert

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestFloatOk_LargeExactIntegers proves that an integer above 2^53 is lossless whenever the
// float64 holds exactly that integer, and lossy whenever the float64 rounds it.
func TestFloatOk_LargeExactIntegers(t *testing.T) {

	exact := []int64{1 << 54, 1 << 60, 1 << 62, -(1 << 60), (1 << 53) + 2, math.MinInt64}

	for _, value := range exact {
		result, ok := FloatOk(value, -1)
		require.True(t, ok, "int64 %d", value)
		require.Equal(t, value, int64(result))

		_, ok = FloatOk(int(value), -1)
		require.True(t, ok, "int %d", value)

		_, ok = FloatOk(testInter(value), -1)
		require.True(t, ok, "Inter %d", value)
	}

	rounded := []int64{(1 << 53) + 1, (1 << 60) + 1, math.MaxInt64, math.MaxInt64 - 1, math.MinInt64 + 1}

	for _, value := range rounded {
		_, ok := FloatOk(value, -1)
		require.False(t, ok, "int64 %d", value)
	}
}
