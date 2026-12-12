package null

import (
	"strconv"

	"github.com/benpate/derp"
)

// Int provides a nullable int
type Int struct {
	value   int
	present bool
}

// NewInt returns a fully populated, nullable int
func NewInt(value int) Int {
	return Int{
		value:   value,
		present: true,
	}
}

// Int returns the actual value of this object
func (i Int) Int() int {
	return i.value
}

// String returns a string representation of this value
func (i Int) String() string {

	if i.present {
		return strconv.Itoa(i.value)
	}

	return ""
}

// Set applies a new value to the nullable item
func (i *Int) Set(value int) {

	// RULE: A nil Int has nowhere to store the value
	if i == nil {
		return
	}

	i.value = value
	i.present = true
}

// Unset removes the value from this item, and sets it to null
func (i *Int) Unset() {

	// RULE: A nil Int has nowhere to store the value
	if i == nil {
		return
	}

	i.value = 0
	i.present = false
}

// IsNull returns TRUE if this value is null
func (i Int) IsNull() bool {
	return !i.present
}

// IsNil returns TRUE if this value is null.  It is an alias for IsNull
func (i Int) IsNil() bool {
	return i.IsNull()
}

// IsZero returns TRUE if this value is null, or contains the zero value for its data type
func (i Int) IsZero() bool {

	// A null value is always zero
	if i.IsNull() {
		return true
	}

	return i.value == 0
}

// Interface returns the int value (if present) or NIL
func (i Int) Interface() any {

	if i.present {
		return i.value
	}

	return nil
}

// IsPresent returns TRUE if this value is present
func (i Int) IsPresent() bool {
	return i.present
}

// MarshalJSON implements the json.Marshaller interface
func (i Int) MarshalJSON() ([]byte, error) {

	if i.present {
		return []byte(strconv.Itoa(i.value)), nil
	}

	return []byte("null"), nil
}

// UnmarshalJSON implements the json.Unmarshaller interface
func (i *Int) UnmarshalJSON(value []byte) error {

	const location = "null.Int.UnmarshalJSON"

	// RULE: A nil Int has nowhere to store the value
	if i == nil {
		return derp.Internal(location, "Int must not be nil")
	}

	valueStr := string(value)

	// Allow null values to be null
	if (valueStr == "") || (valueStr == "null") {
		i.Unset()
		return nil
	}

	// Try to convert the value to an integer
	if result, err := strconv.Atoi(valueStr); err == nil {
		i.Set(result)
		return nil
	}

	// Fall through means error
	// The strconv error quotes its input, so it is not passed along
	return derp.Internal(location, "Invalid int value")
}
