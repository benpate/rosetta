package slice

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNonZero_String(t *testing.T) {

	original := []string{"a", "b", "a", "b", "", "f", "g", "", "i", "j"}
	expected := []string{"a", "b", "a", "b", "f", "g", "i", "j"}

	require.Equal(t, expected, NonZero(original))
}

func TestNonZero_Int(t *testing.T) {

	original := []int{0, 1, 2, 3, 0, 2, 3, 4, 5, 6, 7, 0}
	expected := []int{1, 2, 3, 2, 3, 4, 5, 6, 7}

	require.Equal(t, expected, NonZero(original))
}

// TestNonZero_EveryComparableType proves that the zero value is removed whatever the item type,
// where uint, named types, structs, and durations used to be kept.
func TestNonZero_EveryComparableType(t *testing.T) {

	type color string

	type point struct {
		X int
		Y int
	}

	one := 1

	require.Equal(t, []uint{1, 2}, NonZero([]uint{0, 1, 0, 2}))
	require.Equal(t, []color{"red"}, NonZero([]color{"", "red", ""}))
	require.Equal(t, []time.Duration{5}, NonZero([]time.Duration{0, 5}))
	require.Equal(t, []point{{X: 1}}, NonZero([]point{{}, {X: 1}}))
	require.Equal(t, []time.Time{time.Unix(1, 0)}, NonZero([]time.Time{{}, time.Unix(1, 0)}))
	require.Equal(t, [][2]int{{0, 1}}, NonZero([][2]int{{}, {0, 1}}))
	require.Equal(t, []*int{&one}, NonZero([]*int{nil, &one}))
	require.Equal(t, []bool{true}, NonZero([]bool{false, true}))
	require.Equal(t, []float64{1.5}, NonZero([]float64{0, 1.5}))

	// A list of interfaces is still judged by what each item holds
	require.Equal(t, []any{"a", 1}, NonZero([]any{"", "a", 0, nil, 1}))

	// Nothing to remove, and nothing to keep
	require.Equal(t, []uint{1}, NonZero([]uint{1}))
	require.Empty(t, NonZero([]uint{0, 0}))
	require.Empty(t, NonZero([]uint(nil)))
}
