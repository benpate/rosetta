package channel

// Pipe reads the contents of one channel directly into another channel.
// A nil output is never written, a nil input closes the output at once, and a closed output stops the pipe.
func Pipe[T any](input <-chan T, output chan<- T) {

	const location = "channel.Pipe"

	// RULE: A nil output has nothing to write to, and closing it would panic
	if output == nil {
		return
	}

	// RULE: A nil input never closes, so the output closes at once
	if input == nil {
		closeQuietly(output)
		return
	}

	go func() {

		defer recoverPanic(location)
		defer close(output)

		for item := range input {
			output <- item
		}
	}()
}

// PipeWithCancel reads the contents of one channel directly into another channel.
// If the "done" channel is closed, the pipe will stop. Nil channels are handled as in Pipe.
func PipeWithCancel[T any](input <-chan T, output chan<- T, done <-chan struct{}) {

	const location = "channel.PipeWithCancel"

	// RULE: A nil output has nothing to write to, and closing it would panic
	if output == nil {
		return
	}

	// RULE: A nil input never closes, so the output closes at once
	if input == nil {
		closeQuietly(output)
		return
	}

	go func() {

		defer recoverPanic(location)
		defer close(output)

		for {
			select {
			case item, ok := <-input:
				if !ok {
					return
				}

				// RULE: A send also watches done, so a cancel stops a pipe that nothing reads
				select {
				case output <- item:
				case <-done:
					return
				}

			case <-done:
				return
			}
		}
	}()
}
