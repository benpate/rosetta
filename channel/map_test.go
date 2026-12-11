package channel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMap(t *testing.T) {

	ch := Map(testChannel(), func(value string) string {
		return value + "!"
	})

	for value := range ch {
		t.Log(value)
	}

	t.Log("DONE")
}

// TestMap_NilMapper confirms that a nil mapper returns a closed channel
func TestMap_NilMapper(t *testing.T) {
	require.Equal(t, []string{}, Slice(Map[int, string](FromSlice([]int{1}), nil)))
}

// TestMap_NilInput confirms that a nil input returns a closed channel
func TestMap_NilInput(t *testing.T) {
	require.Equal(t, []int{}, Slice(Map[int](nil, func(item int) int { return item })))
}

// TestMap_PanickingMapper confirms that a mapper that panics closes the result and is reported
func TestMap_PanickingMapper(t *testing.T) {

	reports := captureReports(t)

	output := Map(FromSlice([]int{1, 2, 3}), func(item int) int {
		if item == 2 {
			panic(plantedSecret)
		}
		return item * 10
	})

	require.Equal(t, []int{10}, Slice(output))
	requireRecoveredPanic(t, reports, "channel.Map")
}
