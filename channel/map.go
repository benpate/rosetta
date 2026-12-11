package channel

// Map passes every value in the input channel through a mapping function, into the result channel.
// A nil input or mapper returns a closed channel, and a mapper that panics closes the result.
func Map[Input any, Output any](input <-chan Input, mapper func(Input) Output) <-chan Output {

	const location = "channel.Map"

	// RULE: A nil input never closes, so its reader would wait forever
	if input == nil {
		return closedChannel[Output]()
	}

	// RULE: A nil mapper cannot be called
	if mapper == nil {
		return closedChannel[Output]()
	}

	result := make(chan Output, 1)

	go func() {
		defer recoverPanic(location)
		defer close(result)

		for value := range input {
			result <- mapper(value)
		}
	}()

	return result
}
