package iterator

import (
	"fmt"

	"github.com/benpate/derp"
)

// Map converts an Iterator into a slice, passing each item through fn.
// Deprecated: freeing up this namespace to use for new Go 1.23 range functions
func Map[In any, Out any](it Iterator, fn func(In) Out) []Out {

	// RULE: A nil Iterator cannot be read
	if it == nil {
		return make([]Out, 0)
	}

	// RULE: A nil fn cannot be called
	if fn == nil {
		return make([]Out, 0)
	}

	var zeroValue In
	var currentValue In

	result := make([]Out, 0, preallocate(it.Count()))

	for it.Next(&currentValue) {
		result = append(result, fn(currentValue))
		currentValue = zeroValue
	}

	return result
}

// Slice converts an Iterator into a slice of items.
// You must include a constructor function that generates fully initialized values of the type you want to return.
// Deprecated: freeing up this namespace to use for new Go 1.23 range functions
func Slice[T any](iterator Iterator, constructor func() T) []T {

	// RULE: A nil Iterator cannot be read
	if iterator == nil {
		return make([]T, 0)
	}

	// RULE: A nil constructor cannot be called
	if constructor == nil {
		return make([]T, 0)
	}

	result := make([]T, 0, preallocate(iterator.Count()))

	value := constructor() // nolint:scopeguard

	for iterator.Next(&value) {
		result = append(result, value)
		value = constructor()
	}

	return result
}

// Channel converts an Iterator into a channel of items.
// You must include a constructor function that generates fully initialized values of the type you want to return.
// Deprecated: freeing up this namespace to use for new Go 1.23 range functions
func Channel[T any](iterator Iterator, constructor func() T) chan T {

	const location = "iterator.Channel"

	// RULE: A nil Iterator cannot be read
	if iterator == nil {
		return closedChannel[T]()
	}

	// RULE: A nil constructor cannot be called
	if constructor == nil {
		return closedChannel[T]()
	}

	result := make(chan T, 1) // Length of 1 to prevent blocking on the first item.

	go func() {

		defer recoverPanic(location)
		defer close(result)

		value := constructor() // nolint:scopeguard

		for iterator.Next(&value) {
			result <- value
			value = constructor()
		}
	}()

	return result
}

// ChannelWithCancel converts an Iterator into a channel of items.
// You must include a constructor function that generates fully initialized values of the type you want to return.
// Deprecated: freeing up this namespace to use for new Go 1.23 range functions
func ChannelWithCancel[T any](iterator Iterator, constructor func() T, cancel <-chan bool) chan T {

	const location = "iterator.ChannelWithCancel"

	// RULE: A nil Iterator cannot be read
	if iterator == nil {
		return closedChannel[T]()
	}

	// RULE: A nil constructor cannot be called
	if constructor == nil {
		return closedChannel[T]()
	}

	result := make(chan T, 1) // Length of 1 to prevent blocking on the first item.

	go func() {

		defer recoverPanic(location)
		defer close(result)

		value := constructor() // nolint:scopeguard

		for iterator.Next(&value) {
			// RULE: Wait on both at once. A send that waits alone never sees the cancel
			// when the consumer has stopped reading.
			select {
			case <-cancel:
				return

			case result <- value:
			}

			value = constructor()
		}
	}()

	return result
}

// preallocate returns the capacity to reserve for an Iterator's reported count.
func preallocate(count int) int {

	// RULE: make() panics on a negative capacity or one too large to allocate, so a count is bounded
	return min(max(0, count), maxPreallocate)
}

// closedChannel returns an empty channel that is already closed, so that a reader stops at once.
func closedChannel[T any]() chan T {
	result := make(chan T)
	close(result)
	return result
}

// recoverPanic reports a panic in a goroutine that this package started, so that it never ends the
// program. Defer it first, so that it runs after the goroutine's other deferred calls.
func recoverPanic(location string) {

	recovered := recover()

	if recovered == nil {
		return
	}

	// The panic is named by its type only, because its value may hold the caller's data
	derp.Report(derp.Internal(location, "Recovered from panic", fmt.Sprintf("%T", recovered)))
}
