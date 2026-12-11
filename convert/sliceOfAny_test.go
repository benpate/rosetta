package convert

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSliceOfAny_Nil(t *testing.T) {
	expected := []any{}

	actual, ok := SliceOfAnyOk(nil)
	require.False(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_Float64(t *testing.T) {
	input := float64(3.14159)
	expected := []any{3.14159}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_Int(t *testing.T) {
	input := 42
	expected := []any{42}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_Int64(t *testing.T) {
	input := int64(42)
	expected := []any{int64(42)}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_String(t *testing.T) {
	input := "hello"
	expected := []any{"hello"}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_ReflectValue(t *testing.T) {
	input := ReflectValue(42)
	expected := []any{42}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_SliceOfAny(t *testing.T) {
	input := []any{42}
	expected := []any{42}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_SliceOfInt(t *testing.T) {
	input := []int{42}
	expected := []any{42}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_SliceOfInt64(t *testing.T) {
	input := []int64{42}
	expected := []any{int64(42)}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_SliceOfFloat64(t *testing.T) {
	input := []float64{3.14159}
	expected := []any{3.14159}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfAny_SliceOfString(t *testing.T) {
	input := []string{"hello"}
	expected := []any{"hello"}

	actual, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, expected, actual)
}

// TestReadsAsScalar confirms that only a value with a scalar getter, and not a list, reads as one item
func TestReadsAsScalar(t *testing.T) {

	require.True(t, readsAsScalar(customFloater(1.5), 0))
	require.True(t, readsAsScalar(customHexer("0a"), 0))
	require.True(t, readsAsScalar(customInter(1), 0))
	require.True(t, readsAsScalar(customInt64er(1), 0))
	require.True(t, readsAsScalar(customStringer("a"), 0))
	require.True(t, readsAsScalar(new(customStringer), 0))

	require.False(t, readsAsScalar("a", 0))
	require.False(t, readsAsScalar(selfPointer(), 0))
	require.False(t, readsAsScalar(testTags{"a", "b"}, 0))
}

// TestSliceOfAny_ScalarGetters confirms that every scalar getter converts to a one-item slice
func TestSliceOfAny_ScalarGetters(t *testing.T) {

	require.Equal(t, []any{1.5}, SliceOfAny(customFloater(1.5)))
	require.Equal(t, []any{"0a"}, SliceOfAny(customHexer("0a")))
	require.Equal(t, []any{1}, SliceOfAny(customInter(1)))
	require.Equal(t, []any{int64(1)}, SliceOfAny(customInt64er(1)))
	require.Equal(t, []any{"a"}, SliceOfAny(customStringer("a")))
}
