package equal

import (
	"hash/maphash"
	"reflect"
)

// Set records values of type T, including values that no Go map can hold as a key.
type Set[T comparable] struct {
	guarded bool           // TRUE when a value of T can hold a type that a map cannot hash
	hashed  map[T]bool     // Every value that a map can hold
	seed    maphash.Seed   // The seed for hashing every other value
	others  map[uint64][]T // Every other value, by its hashValue
}

// NewSet returns an empty Set for type T.
func NewSet[T comparable]() Set[T] {
	return Set[T]{
		guarded: mayHoldUncomparable(reflect.TypeFor[T]()),
		hashed:  make(map[T]bool),
		seed:    maphash.MakeSeed(),
		others:  make(map[uint64][]T),
	}
}

// Add adds the value to the Set, and returns FALSE if an equal value was already there.
func (set *Set[T]) Add(value T) bool {

	// RULE: A zero Set has no map to write to, so it starts as NewSet would make it
	if set.hashed == nil {
		*set = NewSet[T]()
	}

	// RULE: Only a type that can hold an uncomparable value pays for the guarded lookup
	if !set.guarded {
		return set.addHashed(value)
	}

	if added, hashable := set.tryAddHashed(value); hashable {
		return added
	}

	return set.addOther(value)
}

// addHashed adds a value that a map can hold, and returns FALSE if it was already there.
func (set *Set[T]) addHashed(value T) bool {

	if set.hashed[value] {
		return false
	}

	set.hashed[value] = true
	return true
}

// tryAddHashed adds the value to the map, and returns FALSE as its second result when the
// value cannot be a map key.
func (set *Set[T]) tryAddHashed(value T) (added bool, hashable bool) {

	// RULE: Hashing an uncomparable value panics, which means the map cannot hold it
	defer func() {
		if recover() != nil {
			added, hashable = false, false
		}
	}()

	return set.addHashed(value), true
}

// addOther adds a value that no map can hold, and returns FALSE if an equal value was
// already there.  Only values with the same hash are compared.
func (set *Set[T]) addOther(value T) bool {

	hash := hashValue(set.seed, value)

	for _, other := range set.others[hash] {
		if equalValues(value, other) {
			return false
		}
	}

	set.others[hash] = append(set.others[hash], value)
	return true
}
