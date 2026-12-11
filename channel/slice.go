package channel

// Slice returns a slice of all items in a channel. A nil channel returns an empty slice.
func Slice[T any](channel <-chan T) []T {

	result := make([]T, 0)

	// RULE: A nil channel never closes, so reading it would wait forever
	if channel == nil {
		return result
	}

	for item := range channel {
		result = append(result, item)
	}

	return result
}

// FromSlice posts every item from a slice to a channel, and then closes the channel.
func FromSlice[T any](slice []T) <-chan T {

	const location = "channel.FromSlice"

	result := make(chan T)

	go func() {
		defer recoverPanic(location)
		defer close(result)

		for _, item := range slice {
			result <- item
		}
	}()

	return result
}
