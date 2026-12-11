package equal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSet_Add proves that a Set reports each value once, including values no map can hold.
func TestSet_Add(t *testing.T) {

	t.Run("strings", func(t *testing.T) {
		set := NewSet[string]()
		require.True(t, set.Add("a"))
		require.True(t, set.Add("b"))
		require.False(t, set.Add("a"))
	})

	t.Run("uncomparable values in interfaces", func(t *testing.T) {
		set := NewSet[any]()
		require.NotPanics(t, func() {
			require.True(t, set.Add("a"))
			require.True(t, set.Add([]int{1}))
			require.True(t, set.Add([]int{2}))
			require.True(t, set.Add(map[string]any{"a": 1}))
			require.False(t, set.Add("a"))
			require.False(t, set.Add([]int{1}))
			require.False(t, set.Add(map[string]any{"a": 1}))
		})
		require.Len(t, set.others, 3)
	})

	t.Run("uncomparable values in structs", func(t *testing.T) {
		set := NewSet[holder]()
		require.NotPanics(t, func() {
			require.True(t, set.Add(holder{[]int{1}}))
			require.False(t, set.Add(holder{[]int{1}}))
			require.True(t, set.Add(holder{"a"}))
			require.False(t, set.Add(holder{"a"}))
		})
	})

	t.Run("zero Set", func(t *testing.T) {
		var set Set[any]
		require.NotPanics(t, func() {
			require.True(t, set.Add("a"))
			require.False(t, set.Add("a"))
			require.True(t, set.Add([]int{1}))
			require.False(t, set.Add([]int{1}))
		})
	})
}
