package convert

import (
	"reflect"
	"strings"
)

// SliceOfInt converts the value into a slice of ints.
// It works with any, []any, []string, []int, and int values.
// If the passed value cannot be converted, then an empty slice is returned.
func SliceOfInt(value any) []int {
	if result, _ := SliceOfIntOk(value); result != nil {
		return result
	}

	return make([]int, 0)
}

// SliceOfIntOk converts the value into a slice of ints.
// It works with float64, int, int64, string, []any, []float64, []int, []int64, and []string values.
// It returns TRUE if the conversion was lossless, and FALSE otherwise.
func SliceOfIntOk(value any) ([]int, bool) {
	return sliceOfIntOk(value, 0)
}

// sliceOfIntOk is SliceOfIntOk for a value nested the given number of levels deep.
func sliceOfIntOk(value any, depth int) ([]int, bool) {

	// RULE: A value nested past maxDepth converts to nothing, which also stops a pointer that leads to itself
	if depth > maxDepth {
		return make([]int, 0), false
	}

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return make([]int, 0), false
	}

	// Known types
	switch typed := value.(type) {

	case float64:
		item, ok := IntOk(value, 0)
		return []int{item}, ok

	case int:
		return []int{typed}, true

	case int64:
		item, ok := IntOk(typed, 0)
		return []int{item}, ok

	case string:
		split := strings.Split(typed, ",")
		return makeSliceOfIntOk(split)

	case reflect.Value:
		return sliceOfIntOk(Interface(typed), depth+1)

	case []any:
		return makeSliceOfIntOk(typed)

	case []float64:
		return makeSliceOfIntOk(typed)

	case []int:
		return typed, true

	case []int64:
		return makeSliceOfIntOk(typed)

	case []string:
		return makeSliceOfIntOk(typed)

	case []Floater:
		return makeSliceOfIntOk(typed)

	case []Inter:
		return makeSliceOfIntOk(typed)

	case []Int64er:
		return makeSliceOfIntOk(typed)

	case []Stringer:
		return makeSliceOfIntOk(typed)
	}

	// RULE: A list is read item by item below, so a slice type with a String method is never one item
	if readsAsScalar(value, depth) {

		// Known scalar interfaces
		switch typed := value.(type) {

		case Floater:
			item, ok := IntOk(typed.Float(), 0)
			return []int{item}, ok

		case Inter:
			item, ok := IntOk(typed.Int(), 0)
			return []int{item}, ok

		case Int64er:
			item, ok := IntOk(typed.Int64(), 0)
			return []int{item}, ok

		case Stringer:
			item, ok := IntOk(typed.String(), 0)
			return []int{item}, ok
		}
	}

	// Use reflection to see if this is even an array/slice
	switch valueOf := reflect.ValueOf(value); valueOf.Kind() {

	// RULE: A nil pointer holds no value to dereference. Calling Interface() on
	// the zero Value that Elem() hands back for one would panic.
	case reflect.Pointer:

		if valueOf.IsNil() {
			return make([]int, 0), false
		}

		return sliceOfIntOk(valueOf.Elem().Interface(), depth+1)

	case reflect.Array, reflect.Slice:
		length := valueOf.Len()
		result := make([]int, length)
		allOk := true
		for index := range length {
			item, ok := IntOk(valueOf.Index(index), 0)
			result[index] = item
			allOk = allOk && ok
		}
		return result, allOk
	}

	// A value that presents itself as an array is read through that interface
	if getter, ok := value.(ArrayGetter); ok {
		if items, ok := readArrayGetter(getter); ok {
			return makeSliceOfIntOk(items)
		}
	}

	return make([]int, 0), false
}

// makeSliceOfIntOk converts a slice of any type into a slice of ints.
func makeSliceOfIntOk[T any](value []T) ([]int, bool) {
	result := make([]int, len(value))
	allOk := true
	for index, v := range value {
		item, ok := IntOk(v, 0)
		result[index] = item
		allOk = allOk && ok
	}
	return result, allOk
}
