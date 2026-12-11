package mapof

import "github.com/benpate/rosetta/internal/equal"

// Slices is a map from keys to slices of values, i.e. a one-to-many multimap.
type Slices[K comparable, V comparable] map[K][]V

// Add appends a value to the slice stored at the key, creating the slice if necessary.
func (s *Slices[K, V]) Add(key K, value V) {

	// RULE: A nil receiver has no map to change
	if s == nil {
		return
	}

	// RULE: A key that no map can hold, such as a slice in an interface, is not added
	if !equal.Hashable(key) {
		return
	}

	s.makeNotNil()
	(*s)[key] = append((*s)[key], value)
}

// makeNotNil allocates the backing map if the receiver currently points to a nil map.
func (s *Slices[K, V]) makeNotNil() {
	if *s == nil {
		*s = make(Slices[K, V])
	}
}

// Flatten returns all values across every key as a single slice (in unspecified order).
func (s Slices[K, V]) Flatten() []V {
	var result []V
	for _, values := range s {
		result = append(result, values...)
	}
	return result
}
