package channel

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPipe(t *testing.T) {

	input := FromSlice([]int{1, 2, 3, 4})
	output := make(chan int)

	Pipe(input, output)

	require.Equal(t, []int{1, 2, 3, 4}, Slice(output))
}

func TestPipeWithCancel_Complete(t *testing.T) {

	input := FromSlice([]int{1, 2, 3})
	output := make(chan int)
	done := make(chan struct{})

	PipeWithCancel(input, output, done)

	require.Equal(t, []int{1, 2, 3}, Slice(output))
}

func TestPipeWithCancel_Cancelled(t *testing.T) {

	input := make(chan int) // never sends
	output := make(chan int)
	done := make(chan struct{})

	PipeWithCancel(input, output, done)

	// Closing "done" stops the pipe and closes the output channel
	close(done)

	// Draining the output channel must complete without blocking
	require.Equal(t, []int{}, Slice(output))
}

// closedInput returns an input channel that is already closed
func closedInput() <-chan int {
	result := make(chan int)
	close(result)
	return result
}

// TestPipe_NilOutput confirms that a nil output is never written or closed
func TestPipe_NilOutput(t *testing.T) {
	require.NotPanics(t, func() { Pipe(closedInput(), nil) })
	require.NotPanics(t, func() { PipeWithCancel(closedInput(), nil, nil) })
}

// TestPipe_NilInput confirms that a nil input closes the output at once
func TestPipe_NilInput(t *testing.T) {

	output := make(chan int)
	Pipe(nil, output)
	require.Equal(t, []int{}, Slice(output))

	output = make(chan int)
	PipeWithCancel(nil, output, nil)
	require.Equal(t, []int{}, Slice(output))
}

// TestPipe_ClosedOutput confirms that a send to an output the caller closed is recovered and reported
func TestPipe_ClosedOutput(t *testing.T) {

	reports := captureReports(t)

	output := make(chan int)
	close(output)
	Pipe(FromSlice([]int{1}), output)

	requireRecoveredPanic(t, reports, "channel.Pipe")
}

// TestPipeWithCancel_ClosedOutput confirms that a send to an output the caller closed is recovered and reported
func TestPipeWithCancel_ClosedOutput(t *testing.T) {

	reports := captureReports(t)

	output := make(chan int)
	close(output)
	PipeWithCancel(FromSlice([]int{1}), output, nil)

	requireRecoveredPanic(t, reports, "channel.PipeWithCancel")
}

// TestPipeWithCancel_StopsWhileSending proves that closing done stops a pipe whose output nobody reads
func TestPipeWithCancel_StopsWhileSending(t *testing.T) {

	before := runtime.NumGoroutine()

	input := make(chan int, 2)
	input <- 1
	input <- 2

	output := make(chan int)
	done := make(chan struct{})

	PipeWithCancel(input, output, done)
	require.Equal(t, 1, <-output)

	// Stop reading, then cancel; the goroutine is waiting to send the second item
	close(done)

	// Poll without a helper goroutine, which would itself change the count
	for range 1000 {
		if runtime.NumGoroutine() <= before {
			return
		}
		time.Sleep(time.Millisecond)
	}

	require.Fail(t, "PipeWithCancel's goroutine is still running after done closed")
}
