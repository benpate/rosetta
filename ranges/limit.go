package ranges

import "iter"

// Limit limits the number of items returned by an iter.Seq to the specified maximum
func Limit[T any](max int, iterator iter.Seq[T]) iter.Seq[T] {

	return func(yield func(T) bool) {

		// RULE: A limit of zero or less reads nothing from the source
		if max <= 0 {
			return
		}

		// RULE: A nil sequence is empty
		if iterator == nil {
			return
		}

		count := 0

		for item := range iterator {

			if !yield(item) {
				return
			}

			// Stop here, so the source is never asked for an item that would be thrown away
			count++

			if count >= max {
				return
			}
		}
	}
}
