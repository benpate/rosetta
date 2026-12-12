package funcmap

import (
	"reflect"

	"github.com/benpate/rosetta/compare"
)

// addArraysFuncs registers the array and sequence helpers in the template funcmap.
func addArraysFuncs(target map[string]any) {

	// array creates an array out of the provided items
	target["array"] = func(values ...any) []any {
		return values
	}

	// seq creates a sequence of integers from 0 to count-1. A negative count yields an empty sequence,
	// and a count above maxSequence yields maxSequence integers.
	target["seq"] = func(count int) []int {

		// RULE: make() panics on a length too large to allocate, so the count is bounded
		count = min(max(0, count), maxSequence)

		result := make([]int, count)
		for i := 0; i < count; i++ {
			result[i] = i
		}
		return result
	}

	// first returns the first non-zero value in the array
	target["first"] = func(values ...any) any {
		for _, value := range values {
			if compare.NotZero(value) {
				return value
			}
		}
		return nil
	}

	// in returns true if the first value is found in the remaining values
	target["in"] = func(value any, values ...any) bool {
		for _, test := range values {
			if sameValue(value, test) {
				return true
			}
		}
		return false
	}
}

// sameValue reports whether two template values are equal. It never panics, and it matches
// numbers of different types by value, so an int64 field equals an int constant.
func sameValue(left any, right any) bool {

	if (left == nil) || (right == nil) {
		return left == right
	}

	leftValue := reflect.ValueOf(left)
	rightValue := reflect.ValueOf(right)

	// Values of one type compare directly, unless the type (such as a slice) cannot use ==
	if leftValue.Type() == rightValue.Type() {

		if leftValue.Comparable() {
			return left == right
		}

		return reflect.DeepEqual(left, right)
	}

	// RULE: Only numbers match across types. compare.Equal alone would also equate false with ""
	if isNumber(leftValue.Kind()) && isNumber(rightValue.Kind()) {
		return compare.Equal(left, right)
	}

	return false
}

// isNumber reports whether a kind is an integer or a floating point number
func isNumber(kind reflect.Kind) bool {

	switch kind {

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}

	return false
}
