package convert

import (
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestMapOfIntOk_FlagFollowsValues proves that the flag reports whether every value converted
// without loss, whatever type the map arrived as.
func TestMapOfIntOk_FlagFollowsValues(t *testing.T) {

	type namedMap map[string]float64

	tests := []struct {
		name     string
		input    any
		expected map[string]int
		ok       bool
	}{
		{"any, whole numbers", map[string]any{"a": 1}, map[string]int{"a": 1}, true},
		{"any, not a number", map[string]any{"a": "x"}, map[string]int{"a": 0}, false},
		{"strings, whole numbers", map[string]string{"a": "1"}, map[string]int{"a": 1}, true},
		{"strings, not a number", map[string]string{"a": "x"}, map[string]int{"a": 0}, false},
		{"floats, whole numbers", map[string]float64{"a": 2}, map[string]int{"a": 2}, true},
		{"floats, fractions", map[string]float64{"a": 1.5}, map[string]int{"a": 1}, false},
		{"named map, fractions", namedMap{"a": 1.5}, map[string]int{"a": 1}, false},
		{"int64", map[string]int64{"a": 7}, map[string]int{"a": 7}, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, ok := MapOfIntOk(test.input)
			require.Equal(t, test.expected, result)
			require.Equal(t, test.ok, ok)
		})
	}
}

// TestMapOfInt32Ok_FlagFollowsValues proves that a value too large for an int32 is reported.
func TestMapOfInt32Ok_FlagFollowsValues(t *testing.T) {

	tests := []struct {
		name     string
		input    any
		expected map[string]int32
		ok       bool
	}{
		{"int, fits", map[string]int{"a": 5}, map[string]int32{"a": 5}, true},
		{"int64, too large", map[string]int64{"a": math.MaxInt64}, map[string]int32{"a": math.MaxInt32}, false},
		{"any, whole numbers", map[string]any{"a": 1}, map[string]int32{"a": 1}, true},
		{"strings, whole numbers", map[string]string{"a": "1"}, map[string]int32{"a": 1}, true},
		{"floats, fractions", map[string]float64{"a": 1.5}, map[string]int32{"a": 1}, false},
	}

	// The largest int is past the int32 range only where an int is 64 bits wide
	if strconv.IntSize == 64 {
		tests = append(tests, struct {
			name     string
			input    any
			expected map[string]int32
			ok       bool
		}{"int, too large", map[string]int{"a": math.MaxInt}, map[string]int32{"a": math.MaxInt32}, false})
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, ok := MapOfInt32Ok(test.input)
			require.Equal(t, test.expected, result)
			require.Equal(t, test.ok, ok)
		})
	}
}
