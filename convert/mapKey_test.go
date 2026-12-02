package convert

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type testKeyString string

type testKeyInt int

// TestMapConverters_KeysThatCollide proves that keys whose names collide make the conversion
// lossy in every map converter.
func TestMapConverters_KeysThatCollide(t *testing.T) {

	input := map[float64]int{1.001: 1, 1.002: 2}

	asAny, ok := MapOfAnyOk(input)
	require.False(t, ok)
	require.Len(t, asAny, 1)

	asString, ok := MapOfStringOk(input)
	require.False(t, ok)
	require.Len(t, asString, 1)

	asInt, ok := MapOfIntOk(input)
	require.False(t, ok)
	require.Len(t, asInt, 1)

	asInt32, ok := MapOfInt32Ok(input)
	require.False(t, ok)
	require.Len(t, asInt32, 1)

	_, ok = BaseTypeOK(input)
	require.False(t, ok)

	// Two keys of different types with one name collide as well
	_, ok = MapOfAnyOk(map[any]int{1: 1, "1": 2})
	require.False(t, ok)
}

// TestMapConverters_NamedKeyTypes proves that a key of a named string or integer type keeps
// its own name.
func TestMapConverters_NamedKeyTypes(t *testing.T) {

	byString := map[testKeyString]int{"a": 1, "b": 2}
	byInt := map[testKeyInt]int{1: 1, 2: 2}
	byUint := map[uint8]int{1: 1, 2: 2}
	byBool := map[bool]int{true: 1, false: 2}

	asAny, ok := MapOfAnyOk(byString)
	require.True(t, ok)
	require.Equal(t, map[string]any{"a": 1, "b": 2}, asAny)

	asAny, ok = MapOfAnyOk(byInt)
	require.True(t, ok)
	require.Equal(t, map[string]any{"1": 1, "2": 2}, asAny)

	asString, ok := MapOfStringOk(byString)
	require.True(t, ok)
	require.Equal(t, map[string]string{"a": "1", "b": "2"}, asString)

	asInt, ok := MapOfIntOk(byUint)
	require.True(t, ok)
	require.Equal(t, map[string]int{"1": 1, "2": 2}, asInt)

	asInt32, ok := MapOfInt32Ok(byBool)
	require.True(t, ok)
	require.Equal(t, map[string]int32{"true": 1, "false": 2}, asInt32)

	base, ok := BaseTypeOK(byString)
	require.True(t, ok)
	require.Equal(t, map[string]any{"a": 1, "b": 2}, base)
}
