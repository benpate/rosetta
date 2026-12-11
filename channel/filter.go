package channel

// Predicate is a function that reports whether a value should be included by Filter.
type Predicate[T any] func(T) bool

// Filter returns a channel that contains only the items that pass the predicate function.
// A nil input or predicate returns a closed channel, and a predicate that panics closes the result.
func Filter[T any](input <-chan T, predicate Predicate[T]) <-chan T {

	const location = "channel.Filter"

	// RULE: A nil input never closes, so its reader would wait forever
	if input == nil {
		return closedChannel[T]()
	}

	// RULE: A nil predicate cannot be called
	if predicate == nil {
		return closedChannel[T]()
	}

	// Buffer one result, so the goroutine can run one item ahead of the reader.
	result := make(chan T, 1)

	go func() {
		defer recoverPanic(location)
		defer close(result)

		for item := range input {
			if predicate(item) {
				result <- item
			}
		}
	}()

	return result
}
