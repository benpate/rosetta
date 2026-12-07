package channel

// Limit returns a channel that will receive at most the specified number of items from the input channel.
// When it stops, Limit closes the "done" channel, unless it is nil or already closed.
func Limit[T any](maximum int, input <-chan T, done chan<- struct{}) <-chan T {

	result := make(chan T)

	go func() {

		defer close(result)
		defer closeDone(done)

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

// closeDone closes a "done" channel, and does nothing for one that is nil or already closed.
func closeDone(done chan<- struct{}) {

	if done == nil {
		return
	}

	// RULE: Closing a channel twice panics, and a panic in this goroutine would end the
	// program. A "done" that another Limit or the caller closed first is left as it is.
	defer func() {
		_ = recover()
	}()

	close(done)
}
