package channel

// Reverse reads an entire channel into memory and writes it back out in reverse order, so it suits only
// bounded data sets. A nil input returns a closed channel.
func Reverse[T any](input <-chan T) <-chan T {

	const location = "channel.Reverse"

	// RULE: A nil input never closes, so its reader would wait forever
	if input == nil {
		return closedChannel[T]()
	}

	result := make(chan T)

	go func() {

		defer recoverPanic(location)
		defer close(result)

		// This is a stack that we'll read in reverse order
		items := make([]T, 0)

		// Read all items from the input channel
		for item := range input {

			// Push the item onto the stack
			items = append(items, item)
		}

		// Write all items back to the output channel
		for i := len(items) - 1; i >= 0; i-- {

			// Send the item to the caller
			result <- items[i]
		}
	}()

	// Return the output channel to the caller
	return result
}
