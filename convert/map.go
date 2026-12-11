package convert

import "reflect"

// IsMap returns TRUE if the value is a map, a pointer to one, or a MapOfAnyGetter
// (Uses Reflection)
func IsMap(value any) bool {
	return isMap(value, 0)
}

// isMap is IsMap for a value nested the given number of levels deep.
func isMap(value any, depth int) bool {

	// RULE: A value nested past maxDepth is not a map, which also stops a pointer that leads to itself
	if depth > maxDepth {
		return false
	}

	// NILCHECK: a nil value, or a nil pointer, holds nothing to look inside
	if isNil(value) {
		return false
	}

	// Get the obvious checks out of the way.
	switch value.(type) {
	case map[string]any, map[string]string, map[string][]string:
		return true

	case MapOfAnyGetter:
		return true
	}

	// Otherwise, use reflection to see what's inside there...
	switch valueOf := reflect.ValueOf(value); valueOf.Kind() {

	// Dereference pointers (if necessary). A nil pointer holds nothing to look inside.
	case reflect.Pointer:

		if valueOf.IsNil() {
			return false
		}

		return isMap(valueOf.Elem().Interface(), depth+1)

	// Maps are valid
	case reflect.Map:
		return true
	}

	// Otherwise, nah.
	return false
}
