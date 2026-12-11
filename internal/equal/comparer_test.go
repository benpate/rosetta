package equal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// holder is a comparable struct whose interface field can hold an uncomparable value.
type holder struct {
	Value any
}

// TestComparer_Equal proves that values == cannot compare are compared by their contents,
// and that every other value is compared exactly as == compares it.
func TestComparer_Equal(t *testing.T) {

	nan := 0.0
	nan /= nan

	tests := map[string]struct {
		equal func() bool
		want  bool
	}{
		"strings, equal":              {func() bool { return For[string]().Equal("a", "a") }, true},
		"strings, different":          {func() bool { return For[string]().Equal("a", "b") }, false},
		"ints":                        {func() bool { return For[int]().Equal(1, 1) }, true},
		"NaN is never equal":          {func() bool { return For[float64]().Equal(nan, nan) }, false},
		"any, comparable, equal":      {func() bool { return For[any]().Equal("a", "a") }, true},
		"any, comparable, different":  {func() bool { return For[any]().Equal("a", 1) }, false},
		"any, nil and nil":            {func() bool { return For[any]().Equal(nil, nil) }, true},
		"any, nil and slice":          {func() bool { return For[any]().Equal(nil, []int{1}) }, false},
		"any, equal slices":           {func() bool { return For[any]().Equal([]int{1}, []int{1}) }, true},
		"any, different slices":       {func() bool { return For[any]().Equal([]int{1}, []int{2}) }, false},
		"any, slice and string":       {func() bool { return For[any]().Equal([]int{1}, "a") }, false},
		"any, equal maps":             {func() bool { return For[any]().Equal(map[string]any{"a": 1}, map[string]any{"a": 1}) }, true},
		"any, different maps":         {func() bool { return For[any]().Equal(map[string]any{"a": 1}, map[string]any{"a": 2}) }, false},
		"any, funcs are never equal":  {func() bool { return For[any]().Equal(func() {}, func() {}) }, false},
		"struct, equal slices":        {func() bool { return For[holder]().Equal(holder{[]int{1}}, holder{[]int{1}}) }, true},
		"struct, different slices":    {func() bool { return For[holder]().Equal(holder{[]int{1}}, holder{[]int{2}}) }, false},
		"array of any, equal slices":  {func() bool { return For[[1]any]().Equal([1]any{[]int{1}}, [1]any{[]int{1}}) }, true},
		"array of any, different":     {func() bool { return For[[1]any]().Equal([1]any{[]int{1}}, [1]any{"a"}) }, false},
		"array of bytes, equal":       {func() bool { return For[[2]byte]().Equal([2]byte{1, 2}, [2]byte{1, 2}) }, true},
		"pointers compare by address": {func() bool { return For[*int]().Equal(new(int), new(int)) }, false},
		"pointers in any, by address": {func() bool { return For[any]().Equal(new(int), new(int)) }, false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				require.Equal(t, test.want, test.equal())
			})
		})
	}
}

// TestComparer_Guarded proves that only a type that can hold an uncomparable value is guarded.
func TestComparer_Guarded(t *testing.T) {
	require.False(t, For[string]().guarded)
	require.False(t, For[int]().guarded)
	require.False(t, For[*holder]().guarded)
	require.False(t, For[[12]byte]().guarded)
	require.True(t, For[any]().guarded)
	require.True(t, For[holder]().guarded)
	require.True(t, For[[2]any]().guarded)
	require.True(t, For[[2][2]any]().guarded)
}

// TestComparer_Allocations proves that a comparison that == can make costs no allocation.
func TestComparer_Allocations(t *testing.T) {

	var a, b any = "alpha", "bravo"

	require.Zero(t, testing.AllocsPerRun(100, func() { For[string]().Equal("alpha", "bravo") }))
	require.Zero(t, testing.AllocsPerRun(100, func() { For[any]().Equal(a, b) }))
	require.Zero(t, testing.AllocsPerRun(100, func() { For[holder]().Equal(holder{a}, holder{b}) }))
}
