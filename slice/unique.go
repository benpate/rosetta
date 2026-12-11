package slice

import "github.com/benpate/rosetta/internal/equal"

// Unique returns a new slice with all duplicate values removed.
func Unique[T comparable](original []T) []T {

	// RULE: Values that == cannot compare, such as two slices in interfaces, are compared by contents
	comparer := equal.For[T]()
	result := make([]T, 0, len(original))

	for _, item := range original {

		found := false

		for _, existing := range result {
			if comparer.Equal(item, existing) {
				found = true
				break
			}
		}

		if !found {
			result = append(result, item)
		}
	}

	return result
}
