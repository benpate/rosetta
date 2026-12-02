package convert

import (
	"math"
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
