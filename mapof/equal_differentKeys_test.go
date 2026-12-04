package mapof

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestEqual_DifferentKeysWithZeroValues proves that every typed map tells two maps with
// different keys apart when the values are zero values, as Any already did.
func TestEqual_DifferentKeysWithZeroValues(t *testing.T) {

	require.False(t, Bool{"a": false}.Equal(Bool{"b": false}))
	require.True(t, Bool{"a": false}.NotEqual(Bool{"b": false}))

	require.False(t, Float{"a": 0}.Equal(map[string]float64{"b": 0}))
	require.True(t, Float{"a": 0}.NotEqual(map[string]float64{"b": 0}))

	require.False(t, Int{"a": 0}.Equal(map[string]int{"b": 0}))
	require.True(t, Int{"a": 0}.NotEqual(map[string]int{"b": 0}))

	require.False(t, Int64{"a": 0}.Equal(map[string]int64{"b": 0}))
	require.True(t, Int64{"a": 0}.NotEqual(map[string]int64{"b": 0}))

	require.False(t, String{"a": ""}.Equal(map[string]string{"b": ""}))
	require.True(t, String{"a": ""}.NotEqual(map[string]string{"b": ""}))

	require.False(t, Any{"a": nil}.Equal(map[string]any{"b": nil}))

	// The same keys with zero values are still equal
	require.True(t, Int{"a": 0}.Equal(map[string]int{"a": 0}))
	require.True(t, String{"a": ""}.Equal(map[string]string{"a": ""}))
}
