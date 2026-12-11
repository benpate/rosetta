package equal

import (
	"reflect"
	"slices"
)

// Index returns the index of the first item equal to the value, or -1 if there is none.
func Index[T comparable](items []T, value T) int {

	// RULE: Only a type that can hold an uncomparable value pays for the guarded comparison
	if !mayHoldUncomparable(reflect.TypeFor[T]()) {
		return slices.Index(items, value)
	}

	return guardedIndex(items, value)
}

// guardedIndex returns the index of the first item equal to the value, comparing every item
// again, by contents where == panics, once any comparison has panicked.
func guardedIndex[T comparable](items []T, value T) (result int) {

	// RULE: One recover for the whole list keeps the common case as fast as slices.Index
	defer func() {
		if recover() != nil {
			result = guardedIndexEach(items, value)
		}
	}()

	return slices.Index(items, value)
}

// guardedIndexEach returns the index of the first item equal to the value, comparing each item
// by contents where == panics.
func guardedIndexEach[T comparable](items []T, value T) int {

	for index, item := range items {
		if guardedEqual(item, value) {
			return index
		}
	}

	return -1
}
