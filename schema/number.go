package schema

import (
	"encoding/json"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
	"github.com/benpate/rosetta/null"
)

// Number represents a number data type within a JSON-Schema.
type Number struct {
	Default        null.Float `json:"default"`
	Minimum        null.Float `json:"minimum"`
	Maximum        null.Float `json:"maximum"`
	MultipleOf     null.Float `json:"multipleOf"`
	BitSize        int        `json:"bitSize"`
	Enum           []float64  `json:"enum"`
	Required       bool       `json:"required"`
	RequiredIf     string     `json:"required-if"`
	ValidIf        string     `json:"valid-if"`
	ValidIfMessage string     `json:"valid-if-message"`
}

/***********************************
 * Element Interface
 ***********************************/

// DefaultValue returns the default value for this element type
func (element Number) DefaultValue() any {

	switch element.BitSize {
	case 32:
		return float32(element.Default.Float())
	case 64:
		return float64(element.Default.Float())
	default:
		return float64(element.Default.Float())
	}
}

// IsRequired returns TRUE if this element is a required field
func (element Number) IsRequired() bool {
	return element.Required
}

// Validate validates a value against this schema
func (element Number) Validate(value any) error {

	floatValue, ok := toFloat(value)

	if !ok {
		return derp.Validation("Must be a number")
	}

	if element.Required {
		if floatValue == 0 {
			return derp.Validation("Value is required")
		}
	}

	if element.Minimum.IsPresent() {
		if floatValue < element.Minimum.Float() {
			return derp.Validation("Minimum number value is " + convert.String(element.Minimum))
		}
	}

	if element.Maximum.IsPresent() {
		if floatValue > element.Maximum.Float() {
			return derp.Validation("Maximum number value is " + convert.String(element.Maximum))
		}
	}

	if element.MultipleOf.IsPresent() {
		if notMultipleOfFloat(floatValue, element.MultipleOf.Float()) {
			return derp.Validation("Must be a multiple of " + convert.String(element.MultipleOf))
		}
	}

	if len(element.Enum) > 0 {
		if !compare.Contains(element.Enum, floatValue) {
			return derp.Validation("Must be one of the specified values")
		}
	}

	return nil
}

// validateRequiredIf implements the Element interface.  It returns an error if the
// required-if condition holds but the value is empty.
func (element Number) validateRequiredIf(schema Schema, path list.List, globalValue any) error {
	return validateOwnRequiredIf(schema, element, element.RequiredIf, path, globalValue)
}

// GetElement implements the Element interface
// It returns the element at the specified path
func (element Number) GetElement(name string) (Element, bool) {
	if name == "" {
		return element, true
	}
	return nil, false
}

// Inherit implements the Element interface
// It is a no-op for Number elements
func (element Number) Inherit(_ Element) {
	// Do nothing
}

// AllProperties returns a map of all properties for this element
func (element Number) AllProperties() ElementMap {
	return ElementMap{
		"": element,
	}
}

/***********************************
 * Enumerator Interface
 ***********************************/

// Enumerate implements the "Enumerator" interface
func (element Number) Enumerate() []string {
	return convert.SliceOfString(element.Enum)
}

/***********************************
 * Marshal / Unmarshal Methods
 ***********************************/

// MarshalJSON implements the json.Marshaler interface
func (element Number) MarshalJSON() ([]byte, error) {
	return json.Marshal(element.MarshalMap())
}

// MarshalMap populates object data into a map[string]any
func (element Number) MarshalMap() map[string]any {

	result := map[string]any{
		"type": TypeNumber,
	}

	if element.Default.IsPresent() {
		result["default"] = element.Default.Float()
	}

	if element.Minimum.IsPresent() {
		result["minimum"] = element.Minimum.Float()
	}

	if element.Maximum.IsPresent() {
		result["maximum"] = element.Maximum.Float()
	}

	if element.MultipleOf.IsPresent() {
		result["multipleOf"] = element.MultipleOf.Float()
	}

	if element.BitSize != 0 {
		result["bitSize"] = element.BitSize
	}

	if len(element.Enum) > 0 {
		result["enum"] = element.Enum
	}

	if element.Required {
		result["required"] = true
	}

	if element.RequiredIf != "" {
		result["required-if"] = element.RequiredIf
	}

	marshalValidIf(result, element.ValidIf, element.ValidIfMessage)

	return result
}

// UnmarshalMap tries to populate this object using data from a map[string]any
func (element *Number) UnmarshalMap(data map[string]any) error {

	const location = "schema.Number.UnmarshalMap"

	// RULE: A nil Number has nowhere to store the element
	if element == nil {
		return derp.Internal(location, "Number must not be nil")
	}

	if convert.String(data["type"]) != "number" {
		return derp.Internal(location, "Data must be type 'number'")
	}

	element.Default = convert.NullFloat(data["default"])
	element.Minimum = convert.NullFloat(data["minimum"])
	element.Maximum = convert.NullFloat(data["maximum"])
	element.MultipleOf = convert.NullFloat(data["multipleOf"])
	element.BitSize = convert.Int(data["bitSize"])
	if raw, ok := data["enum"]; ok {
		element.Enum = convert.SliceOfFloat(raw)
	}
	element.Required = convert.Bool(data["required"])

	// RULE: A required-if condition must parse, so that a typo fails when the schema loads
	requiredIf, err := unmarshalCondition(data, "required-if")

	if err != nil {
		return derp.Wrap(err, location, "Reading required-if")
	}

	element.RequiredIf = requiredIf

	// RULE: A valid-if condition must parse, so that a typo fails when the schema loads
	validIf, validIfMessage, err := unmarshalValidIf(data)

	if err != nil {
		return derp.Wrap(err, location, "Reading valid-if")
	}

	element.ValidIf = validIf
	element.ValidIfMessage = validIfMessage

	return nil
}

// toFloat converts any signed integer or float type into a float64, returning FALSE for
// any other value, including an unsigned integer.
func toFloat(value any) (float64, bool) {

	switch v := value.(type) {
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}
