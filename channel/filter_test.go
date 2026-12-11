package channel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFilter(t *testing.T) {

	input := FromSlice([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})

	output := Filter(input, func(i int) bool {
		return i%2 == 0
	})

	require.Equal(t, 2, <-output)
	require.Equal(t, 4, <-output)
	require.Equal(t, 6, <-output)
	require.Equal(t, 8, <-output)
	require.Equal(t, 10, <-output)
}

// TestFilter_NilPredicate confirms that a nil predicate returns a closed channel
func TestFilter_NilPredicate(t *testing.T) {
	require.Equal(t, []int{}, Slice(Filter(FromSlice([]int{1}), nil)))
}

// TestFilter_NilInput confirms that a nil input returns a closed channel
func TestFilter_NilInput(t *testing.T) {
	require.Equal(t, []int{}, Slice(Filter[int](nil, func(int) bool { return true })))
}

// TestFilter_PanickingPredicate confirms that a predicate that panics closes the result and is reported
func TestFilter_PanickingPredicate(t *testing.T) {

	reports := captureReports(t)

	output := Filter(FromSlice([]int{1, 2, 3}), func(item int) bool {
		if item == 2 {
			panic(plantedSecret)
		}
		return true
	})

	require.Equal(t, []int{1}, Slice(output))
	requireRecoveredPanic(t, reports, "channel.Filter")
}
