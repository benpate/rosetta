package compare

import "github.com/benpate/rosetta/internal/equal"

// Maps returns TRUE if the two maps contain exactly the same keys and values.
func Maps[T comparable](a, b map[string]T) bool {

	if len(a) != len(b) {
		return false
	}

	// RULE: Values that == cannot compare, such as two slices in interfaces, are compared by contents
	comparer := equal.For[T]()

	for key, value := range a {
		otherValue, exists := b[key]

		if !exists {
			return false
		}

		if !comparer.Equal(otherValue, value) {
			return false
		}
	}

	return true
}
