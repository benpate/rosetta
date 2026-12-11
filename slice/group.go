package slice

import (
	"reflect"

	"github.com/benpate/rosetta/compare"
)

// Grouper reports group boundaries within a slice that is already sorted by a named string field.
type Grouper[T stringOKGetter] struct {
	slice []T
	field string
}

// NewGrouper returns a Grouper that detects boundaries in the slice using the named field.
func NewGrouper[T stringOKGetter](slice []T, field string) Grouper[T] {
	return Grouper[T]{
		slice: slice,
		field: field,
	}
}

// IsHeader returns TRUE if the element at index begins a new group (its field differs from the previous element).
func (grouper Grouper[T]) IsHeader(index int) bool {

	if index < 1 {
		return true
	}

	if index >= len(grouper.slice) {
		return false
	}

	return grouper.fieldValue(index) != grouper.fieldValue(index-1)
}

// IsFooter returns TRUE if the element at index ends a group (its field differs from the next element).
func (grouper Grouper[T]) IsFooter(index int) bool {

	if index < 0 {
		return false
	}

	if index >= len(grouper.slice)-1 {
		return true
	}

	return grouper.fieldValue(index) != grouper.fieldValue(index+1)
}

// fieldValue returns the grouped field of the item at the index, reading a nil item as empty.
func (grouper Grouper[T]) fieldValue(index int) string {

	item := grouper.slice[index]

	// RULE: A nil pointer or interface has no receiver to call GetStringOK on
	if isNilItem(item) {
		return ""
	}

	value, _ := item.GetStringOK(grouper.field)
	return value
}

// isNilItem returns TRUE if the item is a nil pointer or a nil interface.
func isNilItem[T any](item T) bool {

	// Only these kinds are boxed, because boxing them never allocates
	switch reflect.TypeFor[T]().Kind() {
	case reflect.Pointer, reflect.Interface:
		return compare.IsNil(any(item))
	}

	return false
}
