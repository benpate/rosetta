package equal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestIndex proves that Index finds values by ==, and by contents where == panics.
func TestIndex(t *testing.T) {

	mixed := []any{"a", []int{1}, map[string]any{"b": 2}, []int{1}}

	tests := map[string]struct {
		index func() int
		want  int
	}{
		"strings, found":                {func() int { return Index([]string{"a", "b"}, "b") }, 1},
		"strings, missing":              {func() int { return Index([]string{"a", "b"}, "c") }, -1},
		"strings, empty":                {func() int { return Index([]string{}, "c") }, -1},
		"any, comparable, found":        {func() int { return Index([]any{1, "a"}, any("a")) }, 1},
		"any, comparable, missing":      {func() int { return Index([]any{1, "a"}, any("b")) }, -1},
		"any, uncomparable, found":      {func() int { return Index(mixed, any([]int{1})) }, 1},
		"any, uncomparable map, found":  {func() int { return Index(mixed, any(map[string]any{"b": 2})) }, 2},
		"any, uncomparable, missing":    {func() int { return Index(mixed, any([]int{2})) }, -1},
		"any, comparable after a panic": {func() int { return Index([]any{[]int{1}, "a"}, any("a")) }, 1},
		"struct, uncomparable, found":   {func() int { return Index([]holder{{"a"}, {[]int{1}}}, holder{[]int{1}}) }, 1},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				require.Equal(t, test.want, test.index())
			})
		})
	}
}

// TestIndex_Allocations proves that finding a value that == can compare costs no allocation.
func TestIndex_Allocations(t *testing.T) {

	words := []string{"alpha", "bravo", "charlie"}
	interfaces := []any{"alpha", "bravo", "charlie"}
	var needle any = "charlie"

	require.Zero(t, testing.AllocsPerRun(100, func() { Index(words, "charlie") }))
	require.Zero(t, testing.AllocsPerRun(100, func() { Index(interfaces, needle) }))
}
