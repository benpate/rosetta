package slice

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContains(t *testing.T) {
	require.True(t, Contains([]string{"a", "b", "c"}, "a"))
	require.True(t, Contains([]string{"a", "b", "c"}, "b"))
	require.True(t, Contains([]string{"a", "b", "c"}, "c"))
	require.False(t, Contains([]string{"a", "b", "c"}, "d"))
	require.False(t, Contains([]string{"a", "b"}, ""))
}

func TestContainsAny(t *testing.T) {
	require.False(t, ContainsAny([]string{"a", "b", "c"}))
	require.True(t, ContainsAny([]string{"a", "b", "c"}, "a"))
	require.True(t, ContainsAny([]string{"a", "b", "c"}, "b"))
	require.True(t, ContainsAny([]string{"a", "b", "c"}, "c"))
	require.True(t, ContainsAny([]string{"a", "b", "c"}, "a", "b"))
	require.True(t, ContainsAny([]string{"a", "b", "c"}, "b", "a"))
	require.True(t, ContainsAny([]string{"a", "b", "c"}, "c", "b"))
	require.True(t, ContainsAny([]string{"a", "b", "c"}, "a", "1", "2"))
	require.True(t, ContainsAny([]string{"a", "b", "c"}, "b", "1", "2"))
	require.True(t, ContainsAny([]string{"a", "b", "c"}, "c", "1", "2"))
	require.False(t, ContainsAny([]string{"a", "b", "c"}, "1", "2"))
}

func TestContainsAll(t *testing.T) {
	require.True(t, ContainsAll([]string{"a", "b", "c"}))
	require.True(t, ContainsAll([]string{"a", "b", "c"}, "a", "b", "c"))
	require.True(t, ContainsAll([]string{"a", "b", "c"}, "b", "c", "a"))
	require.True(t, ContainsAll([]string{"a", "b", "c"}, "c", "a", "b"))
	require.True(t, ContainsAll([]string{"a", "b", "c"}, "a", "b"))
	require.True(t, ContainsAll([]string{"a", "b", "c"}, "b", "a"))
	require.True(t, ContainsAll([]string{"a", "b", "c"}, "c", "b"))

	require.False(t, ContainsAll([]string{}, "a"))
	require.False(t, ContainsAll([]string{"a", "b", "c"}, "a", "b", "c", "d"))
	require.False(t, ContainsAll([]string{"a", "b", "c"}, "b", "c", "d"))
	require.False(t, ContainsAll([]string{"a", "b", "c"}, "1", "2"))
}

// NotContains is the exact inverse of Contains, for every input.
func TestNotContains(t *testing.T) {

	require.False(t, NotContains([]string{"a", "b", "c"}, "a"))
	require.False(t, NotContains([]string{"a", "b", "c"}, "c"))
	require.True(t, NotContains([]string{"a", "b", "c"}, "d"))
	require.True(t, NotContains([]string{"a", "b", "c"}, ""))
	require.True(t, NotContains([]string{}, "a"))
	require.True(t, NotContains(nil, "a"))

	// The zero value is found when it is genuinely present
	require.False(t, NotContains([]string{"a", ""}, ""))
	require.False(t, NotContains([]int{0}, 0))

	inputs := [][]int{nil, {}, {0}, {1, 2, 3}, {5, 5, 5}}
	for _, input := range inputs {
		for _, value := range []int{0, 1, 5, -1} {
			require.Equal(t, !Contains(input, value), NotContains(input, value),
				"NotContains must invert Contains for slice %v, value %d", input, value)
		}
	}
}

// containsSink keeps the benchmarks' results alive against the optimizer
var containsSink bool

// containsStrings and containsInterfaces are the benchmarks' inputs, built once outside the loop
var (
	containsStrings        = []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel"}
	containsInterfaces     = []any{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel"}
	containsNeedle     any = "hotel"
)

// BenchmarkContains_String measures Contains on a slice of strings, whose == can never panic.
func BenchmarkContains_String(b *testing.B) {
	for b.Loop() {
		containsSink = Contains(containsStrings, "hotel")
	}
}

// BenchmarkContains_Any measures Contains on a slice of interfaces, whose == can panic.
func BenchmarkContains_Any(b *testing.B) {
	for b.Loop() {
		containsSink = Contains(containsInterfaces, containsNeedle)
	}
}
