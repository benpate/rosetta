package convert

import (
	"io"
	"math"
	"reflect"
	"strconv"
)

// Float forces a conversion from an arbitrary value into a float64.
// If the value cannot be converted, then the zero value for the type (0) is used.
func Float(value any) float64 {
	result, _ := FloatOk(value, 0)
	return result
}

// FloatDefault forces a conversion from an arbitrary value into a float64.
// if the value cannot be converted, then the default value is used.
func FloatDefault(value any, defaultValue float64) float64 {
	result, _ := FloatOk(value, defaultValue)
	return result
}

// FloatOk converts an arbitrary value (passed in the first parameter) into a float64,
// no matter what. The first result is the final converted value, or the default value
// (passed in the second parameter)
// The second result is TRUE if the conversion was lossless (the converted value round-trips
// back to the original input), and FALSE otherwise.
//
// Conversion Rules:
// Nils return default value and Ok=false
// Bools map losslessly to 0/1 with Ok=true
// Floats and small integers convert with Ok=true; integer magnitudes above 2^53 cannot be
// represented exactly and are lossy (Ok=false)
// String values are parsed as a float64; a clean parse is lossless (Ok=true), otherwise the
// default value is returned with Ok=false
// A slice of length 1 carries the Ok of its single element; an empty or longer slice is lossy (Ok=false)
// Known interfaces (Inter, Floater, Stringer) are handled like their corresponding types.
// All other values return the default value with Ok=false
func FloatOk(value any, defaultValue float64) (float64, bool) {

	if isMissing(value) {
		return defaultValue, false
	}

	switch v := value.(type) {

	case bool:
		if v {
			return 1, true
		}
		return 0, true

	case int:
		// Magnitudes above 2^53 cannot be represented exactly in a float64,
		// so the conversion is lossy.
		return float64(v), int64IsExactFloat64(int64(v))

	case int8:
		return float64(v), true

	case int16:
		return float64(v), true

	case int32:
		return float64(v), true

	case int64:
		// Magnitudes above 2^53 cannot be represented exactly in a float64,
		// so the conversion is lossy.
		return float64(v), int64IsExactFloat64(v)

	case float32:
		return float64(v), true

	case float64:
		return v, true

	case string:
		result, err := strconv.ParseFloat(v, 64)

		if err != nil {
			return defaultValue, false
		}

		return result, true

		// []string is useful for parsing url.Values data
	case []string:
		if len(v) == 0 {
			return defaultValue, false
		}
		if len(v) == 1 {
			return FloatOk(v[0], defaultValue)
		}
		return FloatDefault(v[0], defaultValue), false

	case []any:
		if len(v) == 0 {
			return defaultValue, false
		}
		if len(v) == 1 {
			return FloatOk(v[0], defaultValue)
		}
		return FloatDefault(v[0], defaultValue), false

	case reflect.Value:
		return FloatOk(Interface(v), defaultValue)

	// Use standard interfaces, if available
	case Inter:
		i := int64(v.Int())
		return float64(i), int64IsExactFloat64(i)

	case Int64er:
		return FloatOk(v.Int64(), defaultValue)

	case Floater:
		return v.Float(), true

	case Stringer:
		return FloatOk(v.String(), defaultValue)

	case io.Reader:
		return FloatOk(String(v), defaultValue)
	}

	return defaultValue, false
}

// isWholeNumber returns TRUE if the value has no fractional part. It does not check
// range, so callers clamp first: a whole float can still be too large for an integer.
func isWholeNumber(value float64) bool {
	return value == math.Floor(value)
}

// maxExactFloat64Int is 2^53, the largest magnitude for which every integer is
// exactly representable in a float64. Beyond it, integer-to-float64 conversions lose precision.
const maxExactFloat64Int = int64(1) << 53

// int64IsExactFloat64 reports whether an int64 can be represented exactly as a float64.
func int64IsExactFloat64(value int64) bool {
	return value >= -maxExactFloat64Int && value <= maxExactFloat64Int
}
