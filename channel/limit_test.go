package channel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLimit0(t *testing.T) {

	done := make(Done)
	in := Limit(0, testChannel(), done)

	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
}

func TestLimit1(t *testing.T) {

	done := make(Done)
	in := Limit(1, testChannel(), done)

	require.Equal(t, "Hello", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
}

func TestLimit2(t *testing.T) {

	done := make(Done)
	in := Limit(2, testChannel(), done)

	require.Equal(t, "Hello", <-in)
	require.Equal(t, "There", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
}
func TestLimit3(t *testing.T) {

	done := make(Done)
	in := Limit(3, testChannel(), done)

	require.Equal(t, "Hello", <-in)
	require.Equal(t, "There", <-in)
	require.Equal(t, "General", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
}

func TestLimit4(t *testing.T) {

	done := make(Done)
	in := Limit(4, testChannel(), done)

	require.Equal(t, "Hello", <-in)
	require.Equal(t, "There", <-in)
	require.Equal(t, "General", <-in)
	require.Equal(t, "Kenobi", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
}

func TestLimit5(t *testing.T) {

	done := make(Done)
	in := Limit(5, testChannel(), done)

	require.Equal(t, "Hello", <-in)
	require.Equal(t, "There", <-in)
	require.Equal(t, "General", <-in)
	require.Equal(t, "Kenobi", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
	require.Equal(t, "", <-in)
}

func TestLimit0_Closed(t *testing.T) {

	done := make(Done)
	in := Limit(0, testChannel(), done)
	counter := 0

	for range in {
		counter++
	}

	require.Equal(t, 0, counter)
	require.True(t, Closed(done))
	require.True(t, Closed(in))
}

func TestLimit1_Closed(t *testing.T) {

	done := make(Done)
	in := Limit(1, testChannel(), done)
	counter := 0

	for range in {
		counter++
	}

	require.Equal(t, 1, counter)

	require.True(t, Closed(done))
	require.True(t, Closed(in))
}

func TestLimit2_Closed(t *testing.T) {

	done := make(Done)
	in := Limit(2, testChannel(), done)
	counter := 0

	for range in {
		counter++
	}

	require.Equal(t, 2, counter)

	require.True(t, Closed(done))
	require.True(t, Closed(in))
}

func TestLimit3_Closed(t *testing.T) {

	done := make(Done)
	in := Limit(3, testChannel(), done)
	counter := 0

	for range in {
		counter++
	}

	require.Equal(t, 3, counter)

	require.True(t, Closed(done))
	require.True(t, Closed(in))
}

func TestLimit4_Closed(t *testing.T) {

	done := make(Done)
	in := Limit(4, testChannel(), done)
	counter := 0

	for range in {
		counter++
	}

	require.Equal(t, 4, counter)

	require.True(t, Closed(done))
	require.True(t, Closed(in))
}

func TestLimit5_Closed(t *testing.T) {

	done := make(Done)
	in := Limit(5, testChannel(), done)
	counter := 0

	for range in {
		counter++
	}

	require.Equal(t, 4, counter)

	require.True(t, Closed(done))
	require.True(t, Closed(in))
}

// TestLimit_NilDone proves that Limit works without a "done" channel, where it used to end the
// program by closing a nil channel in its goroutine.
func TestLimit_NilDone(t *testing.T) {

	in := Limit(2, testChannel(), nil)

	require.Equal(t, "Hello", <-in)
	require.Equal(t, "There", <-in)

	_, isOpen := <-in
	require.False(t, isOpen)
}

// TestLimit_SharedDone proves that several Limits can share one "done" channel, which each of
// them tries to close.
func TestLimit_SharedDone(t *testing.T) {

	done := make(Done)
	first := Limit(1, testChannel(), done)
	second := Limit(1, testChannel(), done)

	require.Equal(t, "Hello", <-first)
	require.Equal(t, "Hello", <-second)

	// Both results close, which happens only after each goroutine has tried to close "done"
	_, isOpen := <-first
	require.False(t, isOpen)

	_, isOpen = <-second
	require.False(t, isOpen)

	require.True(t, Closed(done))
}

// TestLimit_DoneAlreadyClosed proves that Limit accepts a "done" channel that the caller closed.
func TestLimit_DoneAlreadyClosed(t *testing.T) {

	done := make(Done)
	close(done)

	in := Limit(1, testChannel(), done)
	require.Equal(t, "Hello", <-in)

	_, isOpen := <-in
	require.False(t, isOpen)
}

// TestLimit_NilInput confirms that a nil input returns a closed channel and closes "done"
func TestLimit_NilInput(t *testing.T) {

	done := make(Done)

	require.Equal(t, []int{}, Slice(Limit[int](3, nil, done)))

	_, isOpen := <-done
	require.False(t, isOpen)
}
