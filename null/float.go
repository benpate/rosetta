package null

import (
	"math"
	"strconv"

	"github.com/benpate/derp"
)

// Float provides a nullable float64
type Float struct {
	value   float64
	present bool
}

// NewFloat returns a fully populated, nullable float64
func NewFloat(value float64) Float {
	return Float{
		value:   value,
		present: true,
	}
}

// Float returns the actual value of this object
func (f Float) Float() float64 {
	return f.value
}

// String returns a string representation of this value
func (f Float) String() string {

	if f.present {
		return strconv.FormatFloat(f.value, 'f', -2, 64)
	}

	return ""
}

// Interface returns the float64 value (if present) or NIL
func (f Float) Interface() any {

	if f.present {
		return f.value
	}

	return nil
}

// Set applies a new value to the nullable item
func (f *Float) Set(value float64) {

	// RULE: A nil Float has nowhere to store the value
	if f == nil {
		return
	}

	f.value = value
	f.present = true
}

// Unset removes the value from this item, and sets it to null
func (f *Float) Unset() {

	// RULE: A nil Float has nowhere to store the value
	if f == nil {
		return
	}

	f.value = 0
	f.present = false
}

// IsNull returns TRUE if this value is null
func (f Float) IsNull() bool {
	return !f.present
}

// IsNil returns TRUE if this value is null.  It is an alias for IsNull
func (f Float) IsNil() bool {
	return f.IsNull()
}

// IsZero returns TRUE if this value is null, or contains the zero value for its data type
func (f Float) IsZero() bool {

	// A null value is always zero
	if f.IsNull() {
		return true
	}

	return f.value == 0
}

// IsPresent returns TRUE if this value is present
func (f Float) IsPresent() bool {
	return f.present
}

// MarshalJSON implements the json.Marshaller interface
func (f Float) MarshalJSON() ([]byte, error) {

	if f.present {
		return []byte(f.String()), nil
	}

	return []byte("null"), nil
}

// UnmarshalJSON implements the json.Unmarshaller interface
func (f *Float) UnmarshalJSON(value []byte) error {

	const location = "null.Float.UnmarshalJSON"

	// RULE: A nil Float has nowhere to store the value
	if f == nil {
		return derp.Internal(location, "Float must not be nil")
	}

	valueStr := string(value)

	// Allow null values to be null
	if (valueStr == "") || (valueStr == "null") {
		f.Unset()
		return nil
	}

	// Try to convert the value to a float
	result, err := strconv.ParseFloat(valueStr, 64)

	if err != nil {
		// The strconv error quotes its input, so it is not passed along
		return derp.Internal(location, "Invalid float value")
	}

	// RULE: JSON has no NaN or infinity, and MarshalJSON could not write one back
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return derp.Internal(location, "Float value must be a finite number")
	}

	f.Set(result)
	return nil
}
