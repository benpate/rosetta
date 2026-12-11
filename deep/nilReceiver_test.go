package deep

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// nilWalker implements Cloner and Remover with value receivers, so calling either through a
// nil pointer panics.
type nilWalker struct{}

// DeepClone implements the Cloner interface.
func (nilWalker) DeepClone(Counter) (any, error) { return nilWalker{}, nil }

// DeepRemove implements the Remover interface.
func (nilWalker) DeepRemove(Counter, Matcher) error { return nil }

// TestClone_NilClonerPointer pins that a nil pointer to a Cloner copies to itself, wherever it sits.
func TestClone_NilClonerPointer(t *testing.T) {

	nilPointer := (*nilWalker)(nil)

	{ // Bare
		result, err := Clone(nilPointer)
		require.NoError(t, err)
		require.Nil(t, result)
	}

	{ // Inside a map
		result, err := Clone(map[string]any{"a": nilPointer, "b": "kept"})
		require.NoError(t, err)
		require.Equal(t, map[string]any{"a": nilPointer, "b": "kept"}, result)
	}

	{ // Inside a slice
		result, err := Clone([]any{nilPointer, "kept"})
		require.NoError(t, err)
		require.Equal(t, []any{nilPointer, "kept"}, result)
	}

	{ // A non-nil pointer is still copied through its own method
		result, err := Clone[any](&nilWalker{})
		require.NoError(t, err)
		require.Equal(t, nilWalker{}, result)
	}
}

// TestRemove_NilRemoverPointer pins that a nil pointer to a Remover is skipped without an error.
func TestRemove_NilRemoverPointer(t *testing.T) {

	nilPointer := (*nilWalker)(nil)

	require.NoError(t, Remove(nilPointer, "a"))

	// Inside a map, its siblings are still searched
	value := map[string]any{"a": nilPointer, "b": "removed", "c": []any{nilPointer}}
	require.NoError(t, Remove(value, "b"))
	require.Equal(t, map[string]any{"a": nilPointer, "c": []any{nilPointer}}, value)

	// A non-nil pointer is still searched through its own method
	require.NoError(t, Remove(&nilWalker{}, "a"))
}

// TestIsNilPointer covers the helper directly.
func TestIsNilPointer(t *testing.T) {

	number := 7

	require.True(t, isNilPointer((*nilWalker)(nil)))
	require.True(t, isNilPointer((*int)(nil)))

	require.False(t, isNilPointer(nil))
	require.False(t, isNilPointer(&number))
	require.False(t, isNilPointer(7))
	require.False(t, isNilPointer(map[string]any(nil)))
	require.False(t, isNilPointer([]any(nil)))
}
