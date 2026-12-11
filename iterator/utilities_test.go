package iterator

import (
	"encoding/json"
	"math"
	"sort"
	"testing"
	"testing/synctest"
	"time"

	"github.com/benpate/derp"
	"github.com/stretchr/testify/require"
)

// testIterator is a simple Iterator implementation over a slice of ints,
// used to exercise the utility functions in this package.
type testIterator struct {
	values []int
	index  int
}

func newTestIterator(values ...int) *testIterator {
	return &testIterator{values: values}
}

// Next copies the current value into the provided pointer and advances the cursor.
func (it *testIterator) Next(value any) bool {

	if it.index >= len(it.values) {
		return false
	}

	if pointer, ok := value.(*int); ok {
		*pointer = it.values[it.index]
	}

	it.index++
	return true
}

func (it *testIterator) Count() int {
	return len(it.values)
}

func TestMap(t *testing.T) {

	it := newTestIterator(1, 2, 3)

	result := Map(it, func(value int) string {
		return string(rune('A' + value - 1))
	})

	require.Equal(t, []string{"A", "B", "C"}, result)
}

func TestMap_Empty(t *testing.T) {

	it := newTestIterator()

	result := Map(it, func(value int) int {
		return value * 2
	})

	require.NotNil(t, result)
	require.Equal(t, 0, len(result))
}

func TestSlice(t *testing.T) {

	it := newTestIterator(4, 5, 6)

	result := Slice(it, func() int {
		return 0
	})

	require.Equal(t, []int{4, 5, 6}, result)
}

func TestSlice_Empty(t *testing.T) {

	it := newTestIterator()

	result := Slice(it, func() int {
		return 0
	})

	require.NotNil(t, result)
	require.Equal(t, 0, len(result))
}

func TestChannel(t *testing.T) {

	it := newTestIterator(7, 8, 9)

	result := make([]int, 0)
	for value := range Channel(it, func() int { return 0 }) {
		result = append(result, value)
	}

	require.Equal(t, []int{7, 8, 9}, result)
}

func TestChannel_Empty(t *testing.T) {

	it := newTestIterator()

	result := make([]int, 0)
	for value := range Channel(it, func() int { return 0 }) {
		result = append(result, value)
	}

	require.Equal(t, 0, len(result))
}

func TestChannelWithCancel(t *testing.T) {

	it := newTestIterator(10, 20, 30)
	cancel := make(chan bool)

	result := make([]int, 0)
	for value := range ChannelWithCancel(it, func() int { return 0 }, cancel) {
		result = append(result, value)
	}

	sort.Ints(result)
	require.Equal(t, []int{10, 20, 30}, result)
}

func TestChannelWithCancel_Cancelled(t *testing.T) {

	it := newTestIterator(1, 2, 3, 4, 5)
	cancel := make(chan bool)

	// Cancel immediately so the goroutine stops at its next iteration.
	close(cancel)

	// Drain the channel, which must close without blocking. The goroutine sees
	// the closed cancel before its first send, so nothing is delivered; the
	// assertion only bounds the count.
	count := 0
	for range ChannelWithCancel(it, func() int { return 0 }, cancel) {
		count++
	}

	require.LessOrEqual(t, count, 5)
}

// TestChannelWithCancel_CancelWhileBlocked proves that a producer waiting to send, because the
// consumer has stopped reading, stops when it is cancelled.
func TestChannelWithCancel_CancelWhileBlocked(t *testing.T) {

	// A synctest bubble fails the test if any goroutine started inside it is still blocked
	// when the test function returns, which is exactly what a leaked producer is.
	synctest.Test(t, func(t *testing.T) {

		it := newTestIterator(1, 2, 3, 4, 5)
		cancel := make(chan bool)

		result := ChannelWithCancel(it, func() int { return 0 }, cancel)

		// Read one item and stop. The producer fills the buffer, then waits to send the next item.
		require.Equal(t, 1, <-result)
		synctest.Wait()

		// Cancel, and never read again
		close(cancel)
		synctest.Wait()
	})
}

// negativeCountIterator reports a count below zero, as an iterator that does not know its
// length might.
type negativeCountIterator struct {
	*testIterator
}

func (it negativeCountIterator) Count() int {
	return -1
}

// TestMapAndSlice_NegativeCount proves that an iterator reporting a negative count is still
// read in full, where it used to panic while sizing the result.
func TestMapAndSlice_NegativeCount(t *testing.T) {

	require.NotPanics(t, func() {
		it := negativeCountIterator{newTestIterator(1, 2, 3)}
		result := Map(it, func(value int) int { return value * 2 })
		require.Equal(t, []int{2, 4, 6}, result)
	})

	require.NotPanics(t, func() {
		it := negativeCountIterator{newTestIterator(1, 2, 3)}
		result := Slice(it, func() int { return 0 })
		require.Equal(t, []int{1, 2, 3}, result)
	})
}

// hugeCountIterator reports a count too large to allocate, as a broken iterator might.
type hugeCountIterator struct {
	*testIterator
}

// Count reports a count too large to allocate
func (it hugeCountIterator) Count() int {
	return math.MaxInt
}

// TestMapAndSlice_HugeCount proves that an iterator reporting a count too large to allocate is
// still read in full, rather than panicking while sizing the result.
func TestMapAndSlice_HugeCount(t *testing.T) {

	require.NotPanics(t, func() {
		it := hugeCountIterator{newTestIterator(1, 2, 3)}
		result := Map(it, func(value int) int { return value * 2 })
		require.Equal(t, []int{2, 4, 6}, result)
	})

	require.NotPanics(t, func() {
		it := hugeCountIterator{newTestIterator(1, 2, 3)}
		result := Slice(it, func() int { return 0 })
		require.Equal(t, []int{1, 2, 3}, result)
	})
}

// panickingIterator panics on every call to Next, as a broken database cursor might.
type panickingIterator struct {
	*testIterator
}

// Next panics, as a broken cursor might
func (it panickingIterator) Next(any) bool {
	panic(plantedSecret)
}

// plantedSecret is a panic value that must never reach a reported error
const plantedSecret = "planted-secret"

// captureReporter sends every reported error to a channel, so a test can wait for one
type captureReporter struct {
	errors chan error
}

// Report implements the derp.Reporter interface
func (reporter captureReporter) Report(err error) {
	reporter.errors <- err
}

// captureReports replaces derp's reporters for the length of the test, and returns the reported errors
func captureReports(t *testing.T) <-chan error {

	t.Helper()

	previous := derp.Reporters()
	reporter := captureReporter{errors: make(chan error, 16)}
	derp.SetReporters(reporter)

	t.Cleanup(func() {
		derp.SetReporters(previous...)
	})

	return reporter.errors
}

// requireRecoveredPanic waits for one reported panic, and checks that it names the location but not the value
func requireRecoveredPanic(t *testing.T, reports <-chan error, location string) {

	t.Helper()

	select {

	case err := <-reports:
		require.Equal(t, location, derp.Location(err))

		encoded, marshalErr := json.Marshal(err)
		require.NoError(t, marshalErr)
		require.NotContains(t, string(encoded), plantedSecret)

	case <-time.After(5 * time.Second):
		require.Fail(t, "No panic was reported", location)
	}
}

// TestMap_NilArguments proves that a nil Iterator or fn returns an empty slice
func TestMap_NilArguments(t *testing.T) {

	require.Equal(t, []int{}, Map[int, int](nil, nil))
	require.Equal(t, []int{}, Map[int](nil, func(value int) int { return value }))
	require.Equal(t, []int{}, Map[int, int](newTestIterator(1, 2, 3), nil))
}

// TestSlice_NilArguments proves that a nil Iterator or constructor returns an empty slice
func TestSlice_NilArguments(t *testing.T) {

	require.Equal(t, []int{}, Slice[int](nil, func() int { return 0 }))
	require.Equal(t, []int{}, Slice[int](newTestIterator(1, 2, 3), nil))
}

// TestChannel_NilArguments proves that a nil Iterator or constructor returns a closed channel
func TestChannel_NilArguments(t *testing.T) {

	require.Empty(t, drain(Channel[int](nil, func() int { return 0 })))
	require.Empty(t, drain(Channel[int](newTestIterator(1, 2, 3), nil)))
	require.Empty(t, drain(ChannelWithCancel[int](nil, func() int { return 0 }, nil)))
	require.Empty(t, drain(ChannelWithCancel[int](newTestIterator(1, 2, 3), nil, nil)))
}

// TestChannel_PanickingIterator proves that an Iterator that panics closes the channel and is reported
func TestChannel_PanickingIterator(t *testing.T) {

	reports := captureReports(t)

	require.Empty(t, drain(Channel(panickingIterator{newTestIterator(1)}, func() int { return 0 })))
	requireRecoveredPanic(t, reports, "iterator.Channel")

	require.Empty(t, drain(ChannelWithCancel(panickingIterator{newTestIterator(1)}, func() int { return 0 }, nil)))
	requireRecoveredPanic(t, reports, "iterator.ChannelWithCancel")
}

// drain reads every value from a channel until it closes
func drain[T any](channel <-chan T) []T {

	result := make([]T, 0)

	for value := range channel {
		result = append(result, value)
	}

	return result
}
