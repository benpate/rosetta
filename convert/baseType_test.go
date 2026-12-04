package convert

import (
	"math"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestBaseTypeOK_Shapes pins the values that BaseTypeOK refused or mangled: items held as `any`,
// the narrower integer kinds, and map keys that are not strings
func TestBaseTypeOK_Shapes(t *testing.T) {

	t.Run("items held as any", func(t *testing.T) {
		result, ok := BaseTypeOK([]any{1, "two", 3.5, true})
		require.True(t, ok)
		require.Equal(t, []any{1, "two", 3.5, true}, result)

		result, ok = BaseTypeOK(map[string]any{"a": 1, "b": []any{"c"}})
		require.True(t, ok)
		require.Equal(t, map[string]any{"a": 1, "b": []any{"c"}}, result)
	})

	t.Run("integer kinds", func(t *testing.T) {
		for _, value := range []any{int8(5), int16(5), int32(5), uint(5), uint8(5), uint16(5), uint32(5)} {
			result, ok := BaseTypeOK(value)
			require.True(t, ok, "%T", value)
			require.Equal(t, 5, result, "%T", value)
		}

		result, ok := BaseTypeOK(uint64(5))
		require.True(t, ok)
		require.Equal(t, int64(5), result)

		_, ok = BaseTypeOK(uint64(math.MaxUint64))
		require.False(t, ok, "a value too large for an int64 is refused, never wrapped")
	})

	t.Run("map keys that are not strings", func(t *testing.T) {
		result, ok := BaseTypeOK(map[int]string{1: "a", 2: "b"})
		require.True(t, ok)
		require.Equal(t, map[string]any{"1": "a", "2": "b"}, result)
	})

	t.Run("pointers and nil", func(t *testing.T) {
		value := 5
		result, ok := BaseTypeOK(&value)
		require.True(t, ok)
		require.Equal(t, 5, result)

		_, ok = BaseTypeOK([]any{nil})
		require.False(t, ok, "nil is not a base type")
	})
}

// TestBaseTypeOK_UnsignedKeepsItsValue proves that every unsigned kind comes back holding the
// number it went in with. A uint32 above MaxInt32 has to widen on a 32-bit build, not wrap.
func TestBaseTypeOK_UnsignedKeepsItsValue(t *testing.T) {

	for _, value := range []any{
		uint8(math.MaxUint8),
		uint16(math.MaxUint16),
		uint32(math.MaxUint32),
		uint(math.MaxUint32),
		uint64(math.MaxUint32),
		uintptr(math.MaxUint32),
		uint32(0),
	} {
		result, ok := BaseTypeOK(value)
		require.True(t, ok, "%T", value)

		// The result is an int or an int64, by kind and by platform. Either way it is not negative.
		back, lossless := Int64Ok(result, -1)
		require.True(t, lossless, "%T came back as %T", value, result)
		require.Equal(t, reflect.ValueOf(value).Uint(), uint64(back), "%T", value)
		require.GreaterOrEqual(t, back, int64(0), "%T", value)
	}

	// The types that 64-bit callers already receive do not change
	result, _ := BaseTypeOK(uint32(7))
	require.IsType(t, int(0), result)

	result, _ = BaseTypeOK(uint(7))
	require.IsType(t, int(0), result)

	result, _ = BaseTypeOK(uint64(7))
	require.IsType(t, int64(0), result)

	result, _ = BaseTypeOK(uintptr(7))
	require.IsType(t, int64(0), result)
}
