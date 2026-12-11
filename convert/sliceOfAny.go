package convert

import "reflect"

// SliceOfAny converts the value into a slice of any.
// It works with any, []any, []string, []int, []float64, string, int, and float64 values.
// If the passed value cannot be converted, then an empty slice is returned.
func SliceOfAny(value any) []any {
	if result, _ := SliceOfAnyOk(value); result != nil {
		return result
	}

	return make([]any, 0)
}

// SliceOfAnyOk converts the value into a slice of any.
// It works with any, []any, []string, []int, []float64, string, int, and float64 values.
// It returns TRUE if the conversion was successful, and FALSE otherwise.
func SliceOfAnyOk(value any) ([]any, bool) {
	return sliceOfAnyOk(value, 0)
}

// sliceOfAnyOk is SliceOfAnyOk for a value nested the given number of levels deep.
func sliceOfAnyOk(value any, depth int) ([]any, bool) {

	// RULE: A value nested past maxDepth converts to nothing, which also stops a pointer that leads to itself
	if depth > maxDepth {
		return make([]any, 0), false
	}

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return make([]any, 0), false
	}

	// Known types
	switch typed := value.(type) {

	case bool:
		return []any{typed}, true

	case float64:
		return []any{typed}, true

	case int:
		return []any{typed}, true

	case int64:
		return []any{typed}, true

	case string:
		return []any{typed}, true

	case reflect.Value:
		return sliceOfAnyOk(Interface(typed), depth+1)

	case []any:
		return typed, true

	case []bool:
		return makeSliceOfAnyOk(typed)

	case []int:
		return makeSliceOfAnyOk(typed)

	case []int64:
		return makeSliceOfAnyOk(typed)

	case []float64:
		return makeSliceOfAnyOk(typed)

	case []string:
		return makeSliceOfAnyOk(typed)

	case []Floater:
		return makeSliceOfAnyOk(typed)

	case []Hexer:
		return makeSliceOfAnyOk(typed)

	case []Inter:
		return makeSliceOfAnyOk(typed)

	case []Int64er:
		return makeSliceOfAnyOk(typed)

	case []Stringer:
		return makeSliceOfAnyOk(typed)

	case SliceOfStringer:
		return makeSliceOfAnyOk(typed.SliceOfString())
	}

	// RULE: A list is read item by item below, so a slice type with a String method is never one item
	if readsAsScalar(value, depth) {

		// Known scalar interfaces
		switch typed := value.(type) {

		case Floater:
			return []any{typed.Float()}, true

		case Hexer:
			return []any{typed.Hex()}, true

		case Inter:
			return []any{typed.Int()}, true

		case Int64er:
			return []any{typed.Int64()}, true

		case Stringer:
			return []any{typed.String()}, true
		}
	}

	// Use reflection to see if this is even aa array/slice
	switch valueOf := reflect.ValueOf(value); valueOf.Kind() {

	// RULE: A nil pointer holds no value to dereference. Calling Interface() on
	// the zero Value that Elem() hands back for one would panic.
	case reflect.Pointer:

		if valueOf.IsNil() {
			return make([]any, 0), false
		}

		return sliceOfAnyOk(valueOf.Elem().Interface(), depth+1)

	case reflect.Array, reflect.Slice:
		length := valueOf.Len()
		result := make([]any, length)
		for index := 0; index < length; index++ {
			result[index] = valueOf.Index(index).Interface()
		}
		return result, true
	}

	// A value that presents itself as an array is read through that interface
	if getter, ok := value.(ArrayGetter); ok {
		return readArrayGetter(getter)
	}

	// Fall through means this isn't even an array/slice.  Admit defeat and go home.
	return make([]any, 0), false
}

// makeSliceOfAnyOk converts a slice of any type into a slice of any.
func makeSliceOfAnyOk[T any](value []T) ([]any, bool) {
	result := make([]any, len(value))
	for index, v := range value {
		result[index] = v
	}
	return result, true
}

// readsAsScalar returns TRUE if the value has a scalar getter and is not a list. It asks isSlice
// only for a getter, so a chain of plain pointers is walked once rather than once per level.
func readsAsScalar(value any, depth int) bool {

	switch value.(type) {
	case Floater, Hexer, Inter, Int64er, Stringer:
		return !isSlice(value, depth)
	}

	return false
}
