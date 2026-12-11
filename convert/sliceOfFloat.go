package convert

import (
	"reflect"
	"strings"
)

// SliceOfFloat converts the value into a slice of floats.
// It works with any, []any, []float64, and float64 values.
// If the passed value cannot be converted, then an empty slice is returned.
func SliceOfFloat(value any) []float64 {
	if result, _ := SliceOfFloatOk(value); result != nil {
		return result
	}

	return make([]float64, 0)
}

// SliceOfFloatOk converts the value into a slice of floats.
// It works with any, []any, []float64, and float64 values.
// It returns TRUE if the conversion was lossless, and FALSE otherwise.
func SliceOfFloatOk(value any) ([]float64, bool) {
	return sliceOfFloatOk(value, 0)
}

// sliceOfFloatOk is SliceOfFloatOk for a value nested the given number of levels deep.
func sliceOfFloatOk(value any, depth int) ([]float64, bool) {

	// RULE: A value nested past maxDepth converts to nothing, which also stops a pointer that leads to itself
	if depth > maxDepth {
		return make([]float64, 0), false
	}

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return make([]float64, 0), false
	}

	// Known types
	switch typed := value.(type) {

	case float64:
		return []float64{typed}, true

	case int:
		item, ok := FloatOk(typed, 0)
		return []float64{item}, ok

	case int64:
		item, ok := FloatOk(typed, 0)
		return []float64{item}, ok

	case string:
		split := strings.Split(typed, ",")
		return makeSliceOfFloatOk(split)

	case reflect.Value:
		return sliceOfFloatOk(Interface(typed), depth+1)

	case []any:
		return makeSliceOfFloatOk(typed)

	case []float64:
		return typed, true

	case []int:
		return makeSliceOfFloatOk(typed)

	case []int64:
		return makeSliceOfFloatOk(typed)

	case []string:
		return makeSliceOfFloatOk(typed)

	case []Floater:
		return makeSliceOfFloatOk(typed)

	case []Inter:
		return makeSliceOfFloatOk(typed)

	case []Int64er:
		return makeSliceOfFloatOk(typed)

	case []Stringer:
		return makeSliceOfFloatOk(typed)
	}

	// RULE: A list is read item by item below, so a slice type with a String method is never one item
	if readsAsScalar(value, depth) {

		// Known scalar interfaces
		switch typed := value.(type) {

		case Floater:
			item, ok := FloatOk(typed.Float(), 0)
			return []float64{item}, ok

		case Inter:
			item, ok := FloatOk(typed.Int(), 0)
			return []float64{item}, ok

		case Int64er:
			item, ok := FloatOk(typed.Int64(), 0)
			return []float64{item}, ok

		case Stringer:
			item, ok := FloatOk(typed.String(), 0.0)
			return []float64{item}, ok
		}
	}

	// Use reflection to see if this is even an array/slice
	switch valueOf := reflect.ValueOf(value); valueOf.Kind() {

	// RULE: A nil pointer holds no value to dereference. Calling Interface() on
	// the zero Value that Elem() hands back for one would panic.
	case reflect.Pointer:

		if valueOf.IsNil() {
			return make([]float64, 0), false
		}

		return sliceOfFloatOk(valueOf.Elem().Interface(), depth+1)

	case reflect.Array, reflect.Slice:
		length := valueOf.Len()
		result := make([]float64, length)
		allOk := true
		for index := 0; index < length; index++ {
			item, ok := FloatOk(valueOf.Index(index), 0)
			result[index] = item
			allOk = allOk && ok
		}
		return result, allOk
	}

	// A value that presents itself as an array is read through that interface
	if getter, ok := value.(ArrayGetter); ok {
		if items, ok := readArrayGetter(getter); ok {
			return makeSliceOfFloatOk(items)
		}
	}

	return make([]float64, 0), false
}

// makeSliceOfFloatOk converts a slice of any type into a slice of float64s.
func makeSliceOfFloatOk[T any](value []T) ([]float64, bool) {
	result := make([]float64, len(value))
	allOk := true
	for index, v := range value {
		item, ok := FloatOk(v, 0)
		result[index] = item
		allOk = allOk && ok
	}
	return result, allOk
}
