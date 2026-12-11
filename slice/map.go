package slice

// Map returns a new slice containing the result of applying delta to each element of source.
func Map[T1 any, T2 any](source []T1, delta func(T1) T2) []T2 {

	// RULE: A nil transform produces nothing
	if delta == nil {
		return make([]T2, 0)
	}

	result := make([]T2, len(source))

	for index := range source {
		result[index] = delta(source[index])
	}

	return result
}
