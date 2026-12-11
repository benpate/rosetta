package convert

import (
	"io"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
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
// Floats and integers convert with Ok=true when the float64 holds the same value. Above 2^53
// a float64 skips some integers, and one that it rounds is lossy (Ok=false)
// String values are parsed as a float64; a clean parse is lossless (Ok=true), except for a whole
// number that the float64 has to round. A failed parse returns the default value with Ok=false
// A slice of length 1 carries the Ok of its single element; an empty or longer slice is lossy (Ok=false)
// Known interfaces (Inter, Floater, Stringer) are handled like their corresponding types.
// All other values return the default value with Ok=false
func FloatOk(value any, defaultValue float64) (float64, bool) {
	return floatOk(value, defaultValue, 0)
}

// floatOk is FloatOk for a value nested the given number of levels deep.
func floatOk(value any, defaultValue float64, depth int) (float64, bool) {

	// RULE: A value nested past maxDepth takes the default, which also stops a slice that holds itself
	if depth > maxDepth {
		return defaultValue, false
	}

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
		// Above 2^53 a float64 skips some integers, and a rounded one is lossy.
		return float64(v), int64IsExactFloat64(int64(v))

	case int8:
		return float64(v), true

	case int16:
		return float64(v), true

	case int32:
		return float64(v), true

	case int64:
		// Above 2^53 a float64 skips some integers, and a rounded one is lossy.
		return float64(v), int64IsExactFloat64(v)

	case uint, uint8, uint16, uint32, uint64, uintptr:
		// Above 2^53 a float64 skips some integers, and a rounded one is lossy.
		unsigned := reflect.ValueOf(v).Uint()
		return float64(unsigned), uint64IsExactFloat64(unsigned)

	case float32:
		return float64(v), true

	case float64:
		return v, true

	case string:
		result, err := strconv.ParseFloat(v, 64)

		if err != nil {
			return defaultValue, false
		}

		return result, stringIsExactFloat64(v, result)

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
			return floatOk(v[0], defaultValue, depth+1)
		}
		result, _ := floatOk(v[0], defaultValue, depth+1)
		return result, false

	case reflect.Value:
		return floatOk(Interface(v), defaultValue, depth+1)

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

// int64IsExactFloat64 reports whether an int64 can be represented exactly as a float64.
func int64IsExactFloat64(value int64) bool {

	asFloat := float64(value)

	// RULE: 2^63 is one past the largest int64, so converting it back is undefined.
	if asFloat >= 0x1p63 {
		return false
	}

	return int64(asFloat) == value
}

// uint64IsExactFloat64 reports whether a uint64 can be represented exactly as a float64.
func uint64IsExactFloat64(value uint64) bool {

	asFloat := float64(value)

	// RULE: 2^64 is one past the largest uint64, so converting it back is undefined.
	if asFloat >= 0x1p64 {
		return false
	}

	return uint64(asFloat) == value
}

// stringIsExactFloat64 reports whether the float64 parsed from a string holds the same value.
// Only text written as a whole number is checked; a decimal fraction is rarely exact in binary.
func stringIsExactFloat64(original string, parsed float64) bool {

	// RULE: Only text written as a whole number is checked. A fraction, an exponent, or any
	// other form keeps the "clean parse" rule.
	digits := strings.TrimLeft(strings.TrimLeft(original, "+-"), "0")

	if strings.Trim(digits, "0123456789") != "" {
		return true
	}

	// A whole number below 2^53 always parses exactly, so only larger ones need the comparison
	if math.Abs(parsed) < 0x1p53 {
		return true
	}

	// Write every digit the float64 holds, and compare them with the digits that were given
	exact := new(big.Float).SetFloat64(math.Abs(parsed)).Text('f', 0)
	return exact == digits
}
