package sliceof

// ObjectGrouper calculates group headers and footers for a sliceof.Object
type ObjectGrouper[T any] struct {
	slice Object[T]
	field string
}

// GroupBy returns an Grouper object for this slice
func (x Object[T]) GroupBy(field string) ObjectGrouper[T] {
	return ObjectGrouper[T]{
		slice: x,
		field: field,
	}
}

// IsHeader returns TRUE if the record at the given index is the FIRST item in a group.
func (grouper ObjectGrouper[T]) IsHeader(index int) bool {

	if index <= 0 {
		return true
	}

	if index >= grouper.slice.Length() {
		return false
	}

	previous, isGetter := groupFieldValue(any(grouper.slice[index-1]), grouper.field)

	if !isGetter {
		return false
	}

	current, isGetter := groupFieldValue(any(grouper.slice[index]), grouper.field)

	if !isGetter {
		return false
	}

	return previous != current
}

// IsFooter returns TRUE if the record at the given index is the LAST item in a group
func (grouper ObjectGrouper[T]) IsFooter(index int) bool {

	// Index 0 IS a footer when it is the last element of its group,
	// so only a NEGATIVE index can be rejected out of hand
	if index < 0 {
		return false
	}

	if index >= grouper.slice.Length()-1 {
		return true
	}

	current, isGetter := groupFieldValue(any(grouper.slice[index]), grouper.field)

	if !isGetter {
		return false
	}

	next, isGetter := groupFieldValue(any(grouper.slice[index+1]), grouper.field)

	if !isGetter {
		return false
	}

	return current != next
}
