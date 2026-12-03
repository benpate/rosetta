package compare

import (
	"io"
	"reflect"
	"strings"

	"github.com/benpate/rosetta/convert"
)

// IsZero returns TRUE if the value is the ZERO VALUE for its datatype or NIL
func IsZero(value any) bool {

	if value == nil {
		return true
	}

	if IsNil(value) {
		return true
	}

	// An array, such as an ObjectID, is zero only when every element is
	if reflect.TypeOf(value).Kind() == reflect.Array {
		return reflect.ValueOf(value).IsZero()
	}

	switch v := value.(type) {

	case bool:
		return !v
	case string:
		return v == ""
	case int:
		return v == 0
	case int8:
		return v == 0
	case int16:
		return v == 0
	case int32:
		return v == 0
	case int64:
		return v == 0
	case uint:
		return v == 0
	case uint8:
		return v == 0
	case uint16:
		return v == 0
	case uint32:
		return v == 0
	case uint64:
		return v == 0
	case float32:
		return v == 0
	case float64:
		return v == 0
	case []string:
		return len(v) == 0
	case []int:
		return len(v) == 0
	case []float64:
		return len(v) == 0
	case []any:
		return len(v) == 0

	case LengthGetter:
		return v.Length() == 0

	case Nuller:
		return v.IsNull()

	case Inter:
		return IsZero(v.Int())

	case Floater:
		return IsZero(v.Float())

	case Hexer:
		// Judge the digits, because an ObjectID's 96 bits overflow an int64
		digits := strings.TrimPrefix(strings.ToLower(v.Hex()), "0x")
		return strings.Trim(digits, "0") == ""

	// A type that reports its own zero value, such as a time.Time, is taken at its word
	case zeroer:
		return v.IsZero()

	case Stringer:

		// A named number, such as a time.Duration, is judged by its value and not by how it
		// prints, because a zero duration prints as "0s"
		if valueOf := reflect.ValueOf(value); isNumber(valueOf.Kind()) {
			return valueOf.IsZero()
		}

		return IsZero(v.String())

	case io.Reader:
		return IsZero(convert.String(v))
	}

	// Every other type is judged by reflection. An empty map or list holds nothing, and a
	// named type or a struct is zero when all of it is.
	switch valueOf := reflect.ValueOf(value); valueOf.Kind() {

	case reflect.Map, reflect.Slice:
		return valueOf.Len() == 0

	default:
		return valueOf.IsZero()
	}
}

// NotZero returns TRUE if the value is NOT the zero value for its datatype
func NotZero(value any) bool {
	return !IsZero(value)
}

// isNumber returns TRUE if the kind is an integer, a float, or a complex number
func isNumber(kind reflect.Kind) bool {

	switch kind {

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return true
	}

	return false
}
