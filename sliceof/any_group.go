package sliceof

// AnyGrouper reports group boundaries within an Any slice, grouped by a named field.
type AnyGrouper struct {
	slice Any
	field string
}

// GroupBy returns a grouper that detects boundaries in this slice using the named field.
func (x Any) GroupBy(field string) AnyGrouper {
	return AnyGrouper{
		slice: x,
		field: field,
	}
}

// IsHeader returns TRUE if the element at index begins a new group.
func (grouper AnyGrouper) IsHeader(index int) bool {

	if index <= 0 {
		return true
	}

	if index >= grouper.slice.Length() {
		return false
	}

	previous, isGetter := groupFieldValue(grouper.slice[index-1], grouper.field)

	if !isGetter {
		return false
	}

	current, isGetter := groupFieldValue(grouper.slice[index], grouper.field)

	if !isGetter {
		return false
	}

	return previous != current
}

// IsFooter returns TRUE if the element at index ends a group.
func (grouper AnyGrouper) IsFooter(index int) bool {

	// Index 0 IS a footer when it is the last element of its group,
	// so only a NEGATIVE index can be rejected out of hand
	if index < 0 {
		return false
	}

	if index >= grouper.slice.Length()-1 {
		return true
	}

	current, isGetter := groupFieldValue(grouper.slice[index], grouper.field)

	if !isGetter {
		return false
	}

	next, isGetter := groupFieldValue(grouper.slice[index+1], grouper.field)

	if !isGetter {
		return false
	}

	return current != next
}
