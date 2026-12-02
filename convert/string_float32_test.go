package convert

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestStringOk_Float32 proves that a float32 is judged at its own precision, so a value that two
// decimals hold exactly is lossless.
func TestStringOk_Float32(t *testing.T) {

	tests := []struct {
		input    float32
		expected string
		ok       bool
	}{
		{0.1, "0.10", true},
		{2.3, "2.30", true},
		{-19.99, "-19.99", true},
		{1.5, "1.50", true},
		{7, "7", true},
		{3.14159, "3.14", false},
		{0.001, "0.00", false},
	}

	for _, test := range tests {
		result, ok := StringOk(test.input, "DEFAULT")
		require.Equal(t, test.expected, result)
		require.Equal(t, test.ok, ok, "%v", test.input)
	}

	// A float64 is still judged at 64 bits
	result, ok := StringOk(float64(float32(0.1)), "DEFAULT")
	require.Equal(t, "0.10", result)
	require.False(t, ok)
}
