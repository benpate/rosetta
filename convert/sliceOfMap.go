package convert

import (
	"reflect"
)

// SliceOfMap converts the value into a slice of map[string]any.
// It works with []any, []map[string]any.
// If the passed value cannot be converted, then an empty slice is returned.
func SliceOfMap(value any) []map[string]any {
	if result, _ := SliceOfMapOk(value); result != nil {
		return result
	}

	return make([]map[string]any, 0)
}

// SliceOfMapOk converts the value into a slice of map[string]any.
// It works with []any, []map[string]any, []map[string]string, and []MapOfAnyGetter.
// It returns TRUE if the conversion was successful, and FALSE otherwise.
func SliceOfMapOk(value any) ([]map[string]any, bool) {
	return sliceOfMapOk(value, 0)
}

// sliceOfMapOk is SliceOfMapOk for a value nested the given number of levels deep.
func sliceOfMapOk(value any, depth int) ([]map[string]any, bool) {

	// RULE: A value nested past maxDepth converts to nothing, which also stops a pointer that leads to itself
	if depth > maxDepth {
		return make([]map[string]any, 0), false
	}

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return make([]map[string]any, 0), false
	}

	// Known types
	switch typed := value.(type) {

	case []any:
		result := make([]map[string]any, len(typed))
		allOk := true
		for index, v := range typed {
			item, ok := MapOfAnyOk(v)
			result[index] = item
			allOk = allOk && ok
		}
		return result, allOk

	case []map[string]any:
		return typed, true

	case []map[string]string:
		result := make([]map[string]any, len(typed))
		allOk := true
		for index, v := range typed {
			item, ok := MapOfAnyOk(v)
			result[index] = item
			allOk = allOk && ok
		}
		return result, allOk

	// RULE: A nil item has no receiver for MapOfAny(), so MapOfAnyOk converts it to an empty map
	case []MapOfAnyGetter:
		result := make([]map[string]any, len(typed))
		allOk := true
		for index, v := range typed {
			item, ok := MapOfAnyOk(v)
			result[index] = item
			allOk = allOk && ok
		}
		return result, allOk
	}

	// Use reflection to see if this is even an array/slice
	switch valueOf := reflect.ValueOf(value); valueOf.Kind() {

	// RULE: A nil pointer holds no value to dereference. Calling Interface() on
	// the zero Value that Elem() hands back for one would panic.
	case reflect.Pointer:

		if valueOf.IsNil() {
			return make([]map[string]any, 0), false
		}

		return sliceOfMapOk(valueOf.Elem().Interface(), depth+1)

	case reflect.Array, reflect.Slice:
		result := make([]map[string]any, valueOf.Len())
		allOk := true
		for index := 0; index < valueOf.Len(); index++ {
			item, ok := MapOfAnyOk(valueOf.Index(index))
			result[index] = item
			allOk = allOk && ok
		}

		return result, allOk
	}

	// A value that presents itself as an array is read through that interface
	if getter, ok := value.(ArrayGetter); ok {
		if items, ok := readArrayGetter(getter); ok {
			return SliceOfMapOk(items)
		}
	}

	// Fall through means the conversion was unsuccessful
	return make([]map[string]any, 0), false
}
