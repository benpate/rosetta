package schema

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestIsMultipleOfFloat_LargeValues pins that the tolerance follows the rounding error of the
// division, so a large value that sits between two multiples is refused
func TestIsMultipleOfFloat_LargeValues(t *testing.T) {

	notMultiples := []struct{ value, step float64 }{
		{1.5000000005e+09, 1},
		{1.0000000005e+12, 1000},
		{1e12 + 0.5, 1},
		{123456789.35, 0.1},
		{7, 2},
		{0.35, 0.1},
	}

	for _, test := range notMultiples {
		require.False(t, isMultipleOfFloat(test.value, test.step), "%v is not a multiple of %v", test.value, test.step)
	}

	multiples := []struct{ value, step float64 }{
		{1.5e+09, 1},
		{1e12, 1000},
		{123456789.3, 0.1},
		{987654321.25, 0.05},
		{0.3, 0.1},
		{0.1 + 0.2, 0.1},
		{-0.7, 0.1},
		{1e15, 0.5},
		{0, 0.1},
		{5, 0},
	}

	for _, test := range multiples {
		require.True(t, isMultipleOfFloat(test.value, test.step), "%v is a multiple of %v", test.value, test.step)
	}
}
