package translate

import "reflect"

// maxCopyDepth is the deepest nesting that the path rule copies, as in rosetta/deep.  It is also
// what stops a value that contains itself.
const maxCopyDepth = 10_000

// isTooDeep returns TRUE if a value nests maps, slices, arrays, structs, pointers, or interfaces
// more than maxCopyDepth levels deep, which includes every value that contains itself
func isTooDeep(value reflect.Value, depth int) bool {

	// RULE: The walk itself stops at the limit, so it can never overflow the stack
	if depth > maxCopyDepth {
		return true
	}

	switch value.Kind() {

	// An interface only boxes the value inside it, so it adds no level, as in rosetta/deep
	case reflect.Interface:
		return !value.IsNil() && isTooDeep(value.Elem(), depth)

	case reflect.Pointer:
		return !value.IsNil() && isTooDeep(value.Elem(), depth+1)

	case reflect.Map:
		return isMapTooDeep(value, depth)

	case reflect.Slice, reflect.Array:
		return isListTooDeep(value, depth)

	case reflect.Struct:
		for index := range value.NumField() {
			if isTooDeep(value.Field(index), depth+1) {
				return true
			}
		}
	}

	// Booleans, numbers, strings, functions, and channels hold nothing deeper
	return false
}

// isMapTooDeep returns TRUE if any key or value of a map is too deep
func isMapTooDeep(value reflect.Value, depth int) bool {

	for iterator := value.MapRange(); iterator.Next(); {

		if isTooDeep(iterator.Key(), depth+1) {
			return true
		}

		if isTooDeep(iterator.Value(), depth+1) {
			return true
		}
	}

	return false
}

// isListTooDeep returns TRUE if any item of a slice or array is too deep
func isListTooDeep(value reflect.Value, depth int) bool {

	// Items that hold nothing deeper, such as the bytes of a []byte, are not walked one by one
	if holdsNothingDeeper(value.Type().Elem().Kind()) {
		return false
	}

	for index := range value.Len() {
		if isTooDeep(value.Index(index), depth+1) {
			return true
		}
	}

	return false
}

// holdsNothingDeeper returns TRUE for a kind of value that can hold no other value
func holdsNothingDeeper(kind reflect.Kind) bool {

	switch kind {

	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return true
	}

	return false
}
