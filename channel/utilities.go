package channel

import (
	"fmt"

	"github.com/benpate/derp"
)

// closedChannel returns an empty channel that is already closed, so that a reader stops at once.
func closedChannel[T any]() chan T {
	result := make(chan T)
	close(result)
	return result
}

// closeQuietly closes a channel, and does nothing for one that is nil or already closed.
func closeQuietly[T any](channel chan<- T) {

	if channel == nil {
		return
	}

	// RULE: Closing a channel twice panics, and a panic in a goroutine would end the
	// program. A channel that another goroutine or the caller closed first is left as it is.
	defer func() {
		_ = recover()
	}()

	close(channel)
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
