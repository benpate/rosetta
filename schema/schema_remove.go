package schema

import "strings"

// Remove deletes the value at the path from the object, and returns TRUE when it was deleted.
// A path the schema does not define, or one past the end of a list, deletes nothing.
func (schema Schema) Remove(object any, path string) bool {

	// RULE: An empty path, or one with an empty segment, names no field
	if path == "" || hasEmptySegment(path) {
		return false
	}

	// RULE: Only a path the schema defines can be removed, as with Set
	if _, ok := schema.GetElement(path); !ok {
		return false
	}

	return remove(object, path)
}

// remove walks the path one segment at a time, and deletes the last segment from its parent
func remove(object any, path string) bool {

	// RULE: A nil object, typed or not, has nothing to delete, and its methods would panic
	if isNil(object) {
		return false
	}

	head, tail, _ := strings.Cut(path, ".")

	// RULE: A list is not grown to reach an index past its end, because a list's GetPointer
	// allocates up to the index it is given
	if isListPastEnd(object, head) {
		return false
	}

	// Keep digging while the path has more segments
	if tail != "" {

		getter, ok := object.(PointerGetter)

		if !ok {
			return false
		}

		child, ok := getter.GetPointer(head)

		if !ok {
			return false
		}

		return remove(child, tail)
	}

	// Delete the last segment from its parent
	if remover, ok := object.(Remover); ok {
		return remover.Remove(head)
	}

	// Can't delete from this object.  Dernit.
	return false
}
