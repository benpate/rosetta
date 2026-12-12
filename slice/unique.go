package slice

import "github.com/benpate/rosetta/internal/equal"

// Unique returns a new slice with all duplicate values removed.
func Unique[T comparable](original []T) []T {

	// RULE: Values that == cannot compare, such as two slices in interfaces, are compared by contents
	seen := equal.NewSet[T]()
	result := make([]T, 0, len(original))

	// Keep the first of each run of equal values, in their original order
	for _, item := range original {
		if seen.Add(item) {
			result = append(result, item)
		}
	}

	return result
}
