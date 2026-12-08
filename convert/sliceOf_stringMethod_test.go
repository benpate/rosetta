package convert

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// testTags is a slice of strings that can also describe itself as one string
type testTags []string

func (tags testTags) String() string {
	return strings.Join(tags, ",")
}

// testNumbers is a slice of numbers whose String method is no use to a number converter
type testNumbers []int

func (numbers testNumbers) String() string {
	return "numbers"
}

// TestSliceConverters_ReadSliceWithStringMethod proves that a slice type is read item by item
// by every slice converter, even when it has a String method.
func TestSliceConverters_ReadSliceWithStringMethod(t *testing.T) {

	tags := testTags{"a", "b"}
	numbers := testNumbers{1, 2}

	// The package already sees both as lists
	require.True(t, IsSlice(tags))
	require.Equal(t, 2, SliceLength(tags))

	items, ok := SliceOfAnyOk(tags)
	require.True(t, ok)
	require.Equal(t, []any{"a", "b"}, items)

	asStrings, ok := SliceOfStringOk(tags)
	require.True(t, ok)
	require.Equal(t, []string{"a", "b"}, asStrings)

	asStrings, ok = SliceOfStringOk(numbers)
	require.True(t, ok)
	require.Equal(t, []string{"1", "2"}, asStrings)

	asInts, ok := SliceOfIntOk(numbers)
	require.True(t, ok)
	require.Equal(t, []int{1, 2}, asInts)

	asInt64s, ok := SliceOfInt64Ok(numbers)
	require.True(t, ok)
	require.Equal(t, []int64{1, 2}, asInt64s)

	asFloats, ok := SliceOfFloatOk(numbers)
	require.True(t, ok)
	require.Equal(t, []float64{1, 2}, asFloats)

	// SliceOf dispatches to the same converters
	require.Equal(t, []string{"a", "b"}, SliceOf[string](tags))
	require.Equal(t, []int{1, 2}, SliceOf[int](numbers))

	// A pointer to such a slice is read the same way
	items, ok = SliceOfAnyOk(&tags)
	require.True(t, ok)
	require.Equal(t, []any{"a", "b"}, items)

	asInts, ok = SliceOfIntOk(&numbers)
	require.True(t, ok)
	require.Equal(t, []int{1, 2}, asInts)
}

// TestSliceConverters_ScalarWithStringMethod proves that a value that is not a list still
// converts through its String method.
func TestSliceConverters_ScalarWithStringMethod(t *testing.T) {

	items, ok := SliceOfAnyOk(customStringer("hello"))
	require.True(t, ok)
	require.Equal(t, []any{"hello"}, items)

	asStrings, ok := SliceOfStringOk(customStringer("hello"))
	require.True(t, ok)
	require.Equal(t, []string{"hello"}, asStrings)

	asInts, ok := SliceOfIntOk(customStringer("7"))
	require.True(t, ok)
	require.Equal(t, []int{7}, asInts)

	asInt64s, ok := SliceOfInt64Ok(customStringer("7"))
	require.True(t, ok)
	require.Equal(t, []int64{7}, asInt64s)

	asFloats, ok := SliceOfFloatOk(customStringer("7.5"))
	require.True(t, ok)
	require.Equal(t, []float64{7.5}, asFloats)

	// A pointer whose String method has a pointer receiver is still read through it
	asStrings, ok = SliceOfStringOk(&nilTolerant{})
	require.True(t, ok)
	require.Equal(t, []string{(&nilTolerant{}).String()}, asStrings)
}
