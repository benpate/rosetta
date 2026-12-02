package convert

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// testSliceOfStringer is a value that is not a slice, but can present itself as a list of strings.
type testSliceOfStringer struct {
	values []string
}

func (value testSliceOfStringer) SliceOfString() []string {
	return value.values
}

// TestSliceOf_SliceOfStringer proves that SliceOf accepts a SliceOfStringer, as SliceOfString does.
func TestSliceOf_SliceOfStringer(t *testing.T) {

	input := testSliceOfStringer{values: []string{"a", "b"}}

	require.Equal(t, []string{"a", "b"}, SliceOfString(input))

	items, ok := SliceOfAnyOk(input)
	require.True(t, ok)
	require.Equal(t, []any{"a", "b"}, items)

	typed, ok := SliceOfOk[string](input)
	require.True(t, ok)
	require.Equal(t, []string{"a", "b"}, typed)

	untyped, ok := SliceOfOk[any](input)
	require.True(t, ok)
	require.Equal(t, []any{"a", "b"}, untyped)
}
