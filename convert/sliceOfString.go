package convert

import (
	"reflect"
)

// SliceOfString converts the value into a slice of strings.
// It works with any, []any, []string, and string values.
// If the passed value cannot be converted, then an empty slice is returned.
func SliceOfString(value any) []string {
	if result, _ := SliceOfStringOk(value); result != nil {
		return result
	}

	return make([]string, 0)
}

// SliceOfStringOk converts the value into a slice of strings.
// It works with any, []any, []string, and string values.
// It returns TRUE if the conversion was lossless, and FALSE otherwise.
func SliceOfStringOk(value any) ([]string, bool) {
	return sliceOfStringOk(value, 0)
}

// sliceOfStringOk is SliceOfStringOk for a value nested the given number of levels deep.
func sliceOfStringOk(value any, depth int) ([]string, bool) {

	// RULE: A value nested past maxDepth converts to nothing, which also stops a pointer that leads to itself
	if depth > maxDepth {
		return make([]string, 0), false
	}

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return make([]string, 0), false
	}

	// Known types
	switch typed := value.(type) {

	case bool:
		result, ok := StringOk(typed, "false")
		return []string{result}, ok

	case float64:
		result, ok := StringOk(typed, "")
		return []string{result}, ok

	case int:
		result, ok := StringOk(typed, "")
		return []string{result}, ok

	case int64:
		result, ok := StringOk(typed, "")
		return []string{result}, ok

	case string:
		return []string{typed}, true

	case reflect.Value:
		return sliceOfStringOk(Interface(typed), depth+1)

	case []any:
		return makeSliceOfString(typed)

	case []bool:
		return makeSliceOfString(typed)

	case []float64:
		return makeSliceOfString(typed)

	case []int:
		return makeSliceOfString(typed)

	case []int64:
		return makeSliceOfString(typed)

	case []string:
		return typed, true

	case []Floater:
		return makeSliceOfString(typed)

	case []Inter:
		return makeSliceOfString(typed)

	case []Int64er:
		return makeSliceOfString(typed)

	case []Hexer:
		return makeSliceOfString(typed)

	case []Stringer:
		return makeSliceOfString(typed)

	case SliceOfStringer:
		return typed.SliceOfString(), true
	}

	// RULE: A list is read item by item below, so a slice type with a String method is never one item
	if readsAsScalar(value, depth) {

		// Known scalar interfaces
		switch typed := value.(type) {

		case Floater:
			return SliceOfStringOk(typed.Float())

		case Inter:
			return SliceOfStringOk(typed.Int())

		case Int64er:
			return SliceOfStringOk(typed.Int64())

		case Hexer:
			return []string{typed.Hex()}, true

		case Stringer:
			return []string{typed.String()}, true
		}
	}

	// Otherwise, use reflection to see if this is even an array/slice
	switch valueOf := reflect.ValueOf(value); valueOf.Kind() {

	// RULE: A nil pointer holds no value to dereference. Calling Interface() on
	// the zero Value that Elem() hands back for one would panic.
	case reflect.Pointer:

		if valueOf.IsNil() {
			return make([]string, 0), false
		}

		return sliceOfStringOk(valueOf.Elem().Interface(), depth+1)

	case reflect.Array, reflect.Slice:
		length := valueOf.Len()
		result := make([]string, length)
		allOk := true
		for index := 0; index < length; index++ {
			item, ok := StringOk(valueOf.Index(index), "")
			result[index] = item
			allOk = allOk && ok
		}
		return result, allOk
	}

	// A value that presents itself as an array is read through that interface
	if getter, ok := value.(ArrayGetter); ok {
		if items, ok := readArrayGetter(getter); ok {
			return makeSliceOfString(items)
		}
	}

	// Fall through is failure.  This is a nothing
	return make([]string, 0), false
}

// makeSliceOfString is a generic helper to convert known slices into a slice of strings.
func makeSliceOfString[T any](value []T) ([]string, bool) {
	result := make([]string, len(value))
	allOk := true
	for index, item := range value {
		itemString, ok := StringOk(item, "")
		result[index] = itemString
		allOk = allOk && ok
	}
	return result, allOk
}
