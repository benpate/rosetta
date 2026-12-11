package channel

// Limit returns a channel that will receive at most the specified number of items from the input channel.
// When it stops, Limit closes the "done" channel, unless it is nil or already closed.
func Limit[T any](maximum int, input <-chan T, done chan<- struct{}) <-chan T {

	const location = "channel.Limit"

	// RULE: A nil input never closes, so Limit stops at once
	if input == nil {
		closeQuietly(done)
		return closedChannel[T]()
	}

	result := make(chan T)

	go func() {

		defer recoverPanic(location)
		defer close(result)
		defer closeQuietly(done)

		if maximum <= 0 {
			return
		}

		for item := range input {

			result <- item

			maximum--

			if maximum <= 0 {
				return
			}
		}
	}()

	return result
}
