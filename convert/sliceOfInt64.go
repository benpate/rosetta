package convert

import (
	"reflect"
	"strings"
)

// SliceOfInt64 converts the value into a slice of int64s.
// It works with any, []any, []string, []int, and int values.
// If the passed value cannot be converted, then an empty slice is returned.
func SliceOfInt64(value any) []int64 {
	if result, _ := SliceOfInt64Ok(value); result != nil {
		return result
	}

	return make([]int64, 0)
}

// SliceOfInt64Ok converts the value into a slice of int64s.
// It works with float64, int, int64, string, and
// []any, []float64, []int, []int64, and []string values.
// It returns TRUE if the conversion was lossless, and FALSE otherwise.
func SliceOfInt64Ok(value any) ([]int64, bool) {
	return sliceOfInt64Ok(value, 0)
}

// sliceOfInt64Ok is SliceOfInt64Ok for a value nested the given number of levels deep.
func sliceOfInt64Ok(value any, depth int) ([]int64, bool) {

	// RULE: A value nested past maxDepth converts to nothing, which also stops a pointer that leads to itself
	if depth > maxDepth {
		return make([]int64, 0), false
	}

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return make([]int64, 0), false
	}

	// Known types
	switch typed := value.(type) {

	case float64:
		item, ok := Int64Ok(typed, 0)
		return []int64{item}, ok

	case int:
		return []int64{int64(typed)}, true

	case int64:
		return []int64{typed}, true

	case string:
		split := strings.Split(typed, ",")
		return makeSliceOfInt64Ok(split)

	case reflect.Value:
		return sliceOfInt64Ok(Interface(typed), depth+1)

	case []any:
		return makeSliceOfInt64Ok(typed)

	case []float64:
		return makeSliceOfInt64Ok(typed)

	case []int:
		return makeSliceOfInt64Ok(typed)

	case []int64:
		return typed, true

	case []string:
		return makeSliceOfInt64Ok(typed)

	case []Floater:
		return makeSliceOfInt64Ok(typed)

	case []Inter:
		return makeSliceOfInt64Ok(typed)

	case []Int64er:
		return makeSliceOfInt64Ok(typed)

	case []Stringer:
		return makeSliceOfInt64Ok(typed)
	}

	// RULE: A list is read item by item below, so a slice type with a String method is never one item
	if readsAsScalar(value, depth) {

		// Known scalar interfaces
		switch typed := value.(type) {

		case Floater:
			item, ok := Int64Ok(typed.Float(), 0)
			return []int64{item}, ok

		case Inter:
			item, ok := Int64Ok(typed.Int(), 0)
			return []int64{item}, ok

		case Int64er:
			item, ok := Int64Ok(typed.Int64(), 0)
			return []int64{item}, ok

		case Stringer:
			item, ok := Int64Ok(typed.String(), 0)
			return []int64{item}, ok
		}
	}

	// Use reflection to see if this is even an array/slice
	switch valueOf := reflect.ValueOf(value); valueOf.Kind() {

	// RULE: A nil pointer holds no value to dereference. Calling Interface() on
	// the zero Value that Elem() hands back for one would panic.
	case reflect.Pointer:

		if valueOf.IsNil() {
			return make([]int64, 0), false
		}

		return sliceOfInt64Ok(valueOf.Elem().Interface(), depth+1)

	case reflect.Array, reflect.Slice:
		length := valueOf.Len()
		result := make([]int64, length)
		allOk := true
		for index := 0; index < length; index++ {
			item, ok := Int64Ok(valueOf.Index(index), 0)
			result[index] = item
			allOk = allOk && ok
		}
		return result, allOk
	}

	// A value that presents itself as an array is read through that interface
	if getter, ok := value.(ArrayGetter); ok {
		if items, ok := readArrayGetter(getter); ok {
			return makeSliceOfInt64Ok(items)
		}
	}

	return make([]int64, 0), false
}

// makeSliceOfInt64Ok converts a slice of any type into a slice of int64s.
func makeSliceOfInt64Ok[T any](value []T) ([]int64, bool) {
	result := make([]int64, len(value))
	allOk := true
	for index, v := range value {
		item, ok := Int64Ok(v, 0)
		result[index] = item
		allOk = allOk && ok
	}
	return result, allOk
}
