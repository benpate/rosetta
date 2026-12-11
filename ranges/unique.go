package ranges

import (
	"iter"

	"github.com/benpate/rosetta/internal/equal"
)

// Unique returns an iterator that yields only unique items from the provided iterator.
func Unique[T comparable](fn iter.Seq[T]) iter.Seq[T] {

	return func(yield func(T) bool) {

		// RULE: A nil sequence is empty
		if fn == nil {
			return
		}

		// RULE: An item that no map can hold, such as a slice in an interface, is compared by contents
		seen := equal.NewSet[T]()

		// Loop over the original iterator
		for item := range fn {

			// If the item has already been seen, then move along
			if !seen.Add(item) {
				continue
			}

			// Yield the unique item, and quit if requested
			if !yield(item) {
				return
			}
		}
	}
}
