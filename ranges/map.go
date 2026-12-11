package ranges

import "iter"

// Map transforms a rangeFunc of type IN into a rangeFunc of type OUT using the provided transform function.
func Map[IN any, OUT any](iterator iter.Seq[IN], transform func(IN) OUT) iter.Seq[OUT] {

	return func(yield func(OUT) bool) {

		// RULE: A nil sequence is empty, and a nil transform produces nothing
		if iterator == nil {
			return
		}

		if transform == nil {
			return
		}

		for item := range iterator {
			if mappedItem := transform(item); !yield(mappedItem) {
				return
			}
		}
	}
}
