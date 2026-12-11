package ranges

import (
	"iter"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestNoPanic proves that a nil sequence is empty, that a nil callback yields nothing, and that
// Unique compares values that no map can hold by their contents.
func TestNoPanic(t *testing.T) {

	var none iter.Seq[int]
	numbers := Values(1, 2, 3)

	tests := map[string]struct {
		sequence iter.Seq[int]
		want     []int
	}{
		"Filter, nil sequence":         {Filter(none, func(int) bool { return true }), []int{}},
		"Filter, nil predicate":        {Filter(numbers, nil), []int{}},
		"FilterPointer, nil sequence":  {FilterPointer(none, func(*int) bool { return true }), []int{}},
		"FilterPointer, nil predicate": {FilterPointer(numbers, nil), []int{}},
		"Map, nil sequence":            {Map(none, func(i int) int { return i }), []int{}},
		"Map, nil transform":           {Map[int, int](numbers, nil), []int{}},
		"Join, nil sequences skipped":  {Join(none, numbers, nil), []int{1, 2, 3}},
		"Limit, nil sequence":          {Limit(2, none), []int{}},
		"Unique, nil sequence":         {Unique(none), []int{}},
		"Slice, nil sequence":          {none, []int{}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				require.Equal(t, test.want, Slice(test.sequence))
			})
		})
	}

	t.Run("Unique, uncomparable values", func(t *testing.T) {
		values := Values[any]("a", []int{1}, map[string]any{"b": 2}, []int{1}, "a", []int{2})
		require.NotPanics(t, func() {
			require.Equal(t, []any{"a", []int{1}, map[string]any{"b": 2}, []int{2}}, Slice(Unique(values)))
		})
	})
}
