package null

import "github.com/benpate/derp"

// Bool provides a nullable bool
type Bool struct {
	value   bool
	present bool
}

// NewBool returns a fully populated, nullable bool
func NewBool(value bool) Bool {
	return Bool{
		value:   value,
		present: true,
	}
}

// Bool returns the actual value of this object
func (b Bool) Bool() bool {
	return b.value
}

// String returns "true" or "false" for a present value, or an empty string when null
func (b Bool) String() string {

	if b.present {

		if b.value {
			return "true"
		}
		return "false"
	}
	return ""
}

// Interface returns the boolean value (if present) or NIL
func (b Bool) Interface() any {

	if b.present {
		return b.value
	}

	return nil
}

// Set applies a new value to the nullable item
func (b *Bool) Set(value bool) {

	// RULE: A nil Bool has nowhere to store the value
	if b == nil {
		return
	}

	b.value = value
	b.present = true
}

// Unset removes the value from this item, and sets it to null
func (b *Bool) Unset() {

	// RULE: A nil Bool has nowhere to store the value
	if b == nil {
		return
	}

	b.value = false
	b.present = false
}

// IsNull returns TRUE if this value is null
func (b Bool) IsNull() bool {
	return !b.present
}

// IsNil returns TRUE if this value is null.  It is an alias for IsNull
func (b Bool) IsNil() bool {
	return b.IsNull()
}

// IsZero returns TRUE if this value is null, or contains the zero value for its data type
func (b Bool) IsZero() bool {

	// A null value is always zero
	if b.IsNull() {
		return true
	}

	return !b.value
}

// IsPresent returns TRUE if this value is present
func (b Bool) IsPresent() bool {
	return b.present
}

// MarshalJSON implements the json.Marshaller interface
func (b Bool) MarshalJSON() ([]byte, error) {

	if b.present {
		if b.value {
			return []byte("true"), nil
		}
		return []byte("false"), nil
	}
	return []byte("null"), nil
}

// UnmarshalJSON implements the json.Unmarshaller interface
func (b *Bool) UnmarshalJSON(value []byte) error {

	const location = "null.Bool.UnmarshalJSON"

	// RULE: A nil Bool has nowhere to store the value
	if b == nil {
		return derp.Internal(location, "Bool must not be nil")
	}

	switch string(value) {
	case "true":
		b.Set(true)
		return nil
	case "false":
		b.Set(false)
		return nil
	case "null":
		b.Unset()
		return nil
	}

	return derp.Internal(location, "Invalid boolean value")
}
