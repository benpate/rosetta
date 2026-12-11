package equal

import "reflect"

// Hashable returns TRUE if a Go map can hold the value as a key.
func Hashable[T comparable](value T) bool {

	// RULE: Only a type that can hold an uncomparable value pays for the guarded lookup
	if !mayHoldUncomparable(reflect.TypeFor[T]()) {
		return true
	}

	return probeHash(value)
}

// probeHash returns FALSE if looking the value up in a map panics.
func probeHash[T comparable](value T) (hashable bool) {

	// RULE: Hashing an uncomparable value panics, which means no map can hold it
	defer func() {
		if recover() != nil {
			hashable = false
		}
	}()

	probe := map[T]bool{}
	return !probe[value]
}
