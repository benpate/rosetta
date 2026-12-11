package equal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestHashable proves that Hashable reports which values a map can hold as keys.
func TestHashable(t *testing.T) {
	require.True(t, Hashable("a"))
	require.True(t, Hashable[any]("a"))
	require.True(t, Hashable[any](nil))
	require.True(t, Hashable(holder{"a"}))
	require.False(t, Hashable[any]([]int{1}))
	require.False(t, Hashable[any](map[string]any{}))
	require.False(t, Hashable(holder{[]int{1}}))
}
