package convert

import (
	"fmt"
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestScalarConverters_ReadUnsignedValues proves that every scalar converter reads each unsigned
// kind by its value.
func TestScalarConverters_ReadUnsignedValues(t *testing.T) {

	for _, value := range unsignedKinds(5) {
		t.Run(fmt.Sprintf("%T", value), func(t *testing.T) {

			asInt, ok := IntOk(value, -1)
			require.Equal(t, 5, asInt)
			require.True(t, ok)

			asInt32, ok := Int32Ok(value, -1)
			require.Equal(t, int32(5), asInt32)
			require.True(t, ok)

			asInt64, ok := Int64Ok(value, -1)
			require.Equal(t, int64(5), asInt64)
			require.True(t, ok)

			asFloat, ok := FloatOk(value, -1)
			require.Equal(t, 5.0, asFloat)
			require.True(t, ok)

			asString, ok := StringOk(value, "default")
			require.Equal(t, "5", asString)
			require.True(t, ok)

			// Only 0 and 1 are booleans, as they are for signed integers
			asBool, ok := BoolOk(value, true)
			require.False(t, asBool)
			require.False(t, ok)
		})
	}

	// Zero and one convert to booleans without loss
	for _, value := range unsignedKinds(1) {
		asBool, ok := BoolOk(value, false)
		require.True(t, asBool, "%T", value)
		require.True(t, ok, "%T", value)
	}

	for _, value := range unsignedKinds(0) {
		asBool, ok := BoolOk(value, true)
		require.False(t, asBool, "%T", value)
		require.True(t, ok, "%T", value)
	}
}

// TestScalarConverters_ClampUnsignedValues proves that an unsigned value too large for the target
// type is clamped and reported as lossy, never wrapped to a negative number.
func TestScalarConverters_ClampUnsignedValues(t *testing.T) {

	largest := uint64(math.MaxUint64)

	asInt, ok := IntOk(largest, -1)
	require.Equal(t, math.MaxInt, asInt)
	require.False(t, ok)

	asInt32, ok := Int32Ok(largest, -1)
	require.Equal(t, int32(math.MaxInt32), asInt32)
	require.False(t, ok)

	asInt64, ok := Int64Ok(largest, -1)
	require.Equal(t, int64(math.MaxInt64), asInt64)
	require.False(t, ok)

	asString, ok := StringOk(largest, "")
	require.Equal(t, "18446744073709551615", asString)
	require.True(t, ok)

	// A float64 rounds the largest uint64 up to 2^64
	asFloat, ok := FloatOk(largest, -1)
	require.Equal(t, 0x1p64, asFloat)
	require.False(t, ok)

	// One past the largest int64 is clamped, though a float64 holds it exactly
	asInt64, ok = Int64Ok(uint64(1<<63), -1)
	require.Equal(t, int64(math.MaxInt64), asInt64)
	require.False(t, ok)

	asFloat, ok = FloatOk(uint64(1<<63), -1)
	require.Equal(t, 0x1p63, asFloat)
	require.True(t, ok)

	// Above 2^53 a float64 skips some integers
	asFloat, ok = FloatOk(uint64(1<<53+1), -1)
	require.Equal(t, 0x1p53, asFloat)
	require.False(t, ok)

	// The largest uint32 is past an int32, and past an int only where an int is 32 bits wide
	asInt32, ok = Int32Ok(uint32(math.MaxUint32), -1)
	require.Equal(t, int32(math.MaxInt32), asInt32)
	require.False(t, ok)

	asInt, ok = IntOk(uint32(math.MaxUint32), -1)
	require.Equal(t, strconv.IntSize == 64, ok)

	if ok {
		require.Equal(t, int64(math.MaxUint32), int64(asInt))
	} else {
		require.Equal(t, math.MaxInt, asInt)
	}
}

// TestContainerConverters_ReadUnsignedItems proves that slices and maps of unsigned values
// convert item by item.
func TestContainerConverters_ReadUnsignedItems(t *testing.T) {

	require.Equal(t, []int{1, 2}, SliceOfInt([]uint{1, 2}))
	require.Equal(t, []int64{1, 2}, SliceOfInt64([]uint32{1, 2}))
	require.Equal(t, []float64{1, 2}, SliceOfFloat([]uint64{1, 2}))
	require.Equal(t, []string{"1", "2"}, SliceOfString([]uint16{1, 2}))

	asInt, ok := MapOfIntOk(map[string]uint{"a": 5})
	require.Equal(t, map[string]int{"a": 5}, asInt)
	require.True(t, ok)

	asInt32, ok := MapOfInt32Ok(map[string]uint64{"a": math.MaxUint64})
	require.Equal(t, map[string]int32{"a": math.MaxInt32}, asInt32)
	require.False(t, ok)
}

// unsignedKinds returns one value of every unsigned kind, each holding the same number
func unsignedKinds(number uint8) []any {
	return []any{uint(number), uint8(number), uint16(number), uint32(number), uint64(number), uintptr(number)}
}
