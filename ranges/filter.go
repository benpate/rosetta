package ranges

import "iter"

// Filter returns a new iterator that yields only the items from the input iterator
// for which the predicate function returns true.
func Filter[T any](iterator iter.Seq[T], predicate func(T) bool) iter.Seq[T] {

	return func(yield func(T) bool) {

		// RULE: A nil sequence is empty, and a nil predicate keeps nothing
		if iterator == nil {
			return
		}

		if predicate == nil {
			return
		}

		for item := range iterator {
			if predicate(item) {
				if !yield(item) {
					return
				}
			}
		}
	}
}

// FilterPointer returns a new iterator that yields only the items from the input iterator
// for which the predicate function returns true.
func FilterPointer[T any](iterator iter.Seq[T], predicate func(*T) bool) iter.Seq[T] {

	return func(yield func(T) bool) {

		// RULE: A nil sequence is empty, and a nil predicate keeps nothing
		if iterator == nil {
			return
		}

		if predicate == nil {
			return
		}

		for item := range iterator {
			if predicate(&item) {
				if !yield(item) {
					return
				}
			}
		}
	}
}
