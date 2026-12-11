package slice

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// groupItem reads its field through a VALUE receiver, so a nil *groupItem panics when called.
type groupItem struct {
	Group string
}

// GetStringOK returns the group name for the "group" field.
func (item groupItem) GetStringOK(name string) (string, bool) {
	if name == "group" {
		return item.Group, true
	}
	return "", false
}

// anyHolder is a comparable struct whose interface field can hold an uncomparable value.
type anyHolder struct {
	Value any
}

// TestNoPanic proves that nil callbacks, uncomparable values, and nil items return the
// natural failure instead of panicking.
func TestNoPanic(t *testing.T) {

	uncomparable := []any{"a", []int{1}, map[string]any{"b": 2}, []int{1}}

	tests := map[string]func(t *testing.T){

		"Filter with a nil predicate keeps nothing": func(t *testing.T) {
			result := Filter([]int{1, 2}, nil)
			require.NotNil(t, result)
			require.Empty(t, result)
		},

		"Find with a nil predicate finds nothing": func(t *testing.T) {
			value, ok := Find([]int{1, 2}, nil)
			require.Zero(t, value)
			require.False(t, ok)
		},

		"First with a nil predicate finds nothing": func(t *testing.T) {
			require.Zero(t, First([]string{"a"}, nil))
		},

		"Map with a nil transform produces nothing": func(t *testing.T) {
			result := Map[int, string]([]int{1, 2}, nil)
			require.NotNil(t, result)
			require.Empty(t, result)
		},

		"Contains compares uncomparable values by contents": func(t *testing.T) {
			require.True(t, Contains(uncomparable, any([]int{1})))
			require.True(t, Contains(uncomparable, any(map[string]any{"b": 2})))
			require.False(t, Contains(uncomparable, any([]int{2})))
			require.False(t, NotContains(uncomparable, any([]int{1})))
			require.True(t, ContainsAny(uncomparable, any([]int{9}), any([]int{1})))
			require.True(t, ContainsAll(uncomparable, any([]int{1}), any("a")))
		},

		"Contains compares uncomparable struct fields by contents": func(t *testing.T) {
			items := []anyHolder{{[]int{1}}, {"a"}}
			require.True(t, Contains(items, anyHolder{[]int{1}}))
			require.False(t, Contains(items, anyHolder{[]int{2}}))
		},

		"Equal compares uncomparable values by contents": func(t *testing.T) {
			require.True(t, Equal(uncomparable, []any{"a", []int{1}, map[string]any{"b": 2}, []int{1}}))
			require.False(t, Equal(uncomparable, []any{"a", []int{2}, map[string]any{"b": 2}, []int{1}}))
			require.True(t, NotEqual(uncomparable, []any{"a", "b", "c", "d"}))
		},

		"Unique removes uncomparable duplicates": func(t *testing.T) {
			require.Equal(t, []any{"a", []int{1}, map[string]any{"b": 2}}, Unique(uncomparable))
		},

		"Difference compares uncomparable values by contents": func(t *testing.T) {
			require.Equal(t, []any{"a", map[string]any{"b": 2}}, Difference(uncomparable, []any{[]int{1}}))
		},

		"Grouper reads a nil item as an empty field": func(t *testing.T) {
			items := []*groupItem{{"a"}, nil, nil, {"b"}}
			grouper := NewGrouper(items, "group")

			require.True(t, grouper.IsHeader(1))
			require.False(t, grouper.IsHeader(2))
			require.True(t, grouper.IsHeader(3))
			require.True(t, grouper.IsFooter(0))
			require.False(t, grouper.IsFooter(1))
			require.True(t, grouper.IsFooter(2))
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() { test(t) })
		})
	}
}

// TestContains_Allocations proves that the guard against uncomparable values costs no allocation.
func TestContains_Allocations(t *testing.T) {

	words := []string{"alpha", "bravo", "charlie"}
	interfaces := []any{"alpha", "bravo", "charlie"}
	var needle any = "charlie"

	require.Zero(t, testing.AllocsPerRun(100, func() { containsSink = Contains(words, "charlie") }))
	require.Zero(t, testing.AllocsPerRun(100, func() { containsSink = Contains(interfaces, needle) }))
}
