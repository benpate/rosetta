package schema

import (
	"encoding/json"

	"github.com/benpate/derp"
	"github.com/benpate/exp"
	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
	"github.com/benpate/rosetta/null"
)

// Integer represents an integer data type within a JSON-Schema.
type Integer struct {
	Default    null.Int64 `json:"default"`
	Minimum    null.Int64 `json:"minimum"`
	Maximum    null.Int64 `json:"maximum"`
	MultipleOf null.Int64 `json:"multipleOf"`
	BitSize    int        `json:"bitSize"`
	Enum       []int      `json:"enum"`
	Required   bool       `json:"required"`
	RequiredIf string     `json:"required-if"`
}

/******************************************
 * Element Interface
 ******************************************/

// DefaultValue implements the Element interface
// It returns the default value for this element type, sized to the element's
// BitSize. A default that does not fit the declared bit size is clamped to
// that size's range rather than silently wrapping around.
func (element Integer) DefaultValue() any {
	result, _, _ := convert.IntBitsizeOk(element.Default.Int64(), 0, element.BitSize)
	return result
}

// IsRequired implements the Element interface
// It returns TRUE if this element is a required field
func (element Integer) IsRequired() bool {
	return element.Required
}

// Validate validates a value using this schema.
// It is not part of the Element interface
func (element Integer) Validate(value any) error {

	intValue, ok := toInt64(value)

	if !ok {
		return derp.Validation("Must be an integer")
	}

	if element.Required && (intValue == 0) {
		return derp.Validation("Value is required")
	}

	if element.Minimum.IsPresent() && (intValue < element.Minimum.Int64()) {
		return derp.Validation("Minimum integer value is " + convert.String(element.Minimum))

	}

	if element.Maximum.IsPresent() && (intValue > element.Maximum.Int64()) {
		return derp.Validation("Maximum integer value is " + convert.String(element.Maximum))

	}

	if element.MultipleOf.IsPresent() && notMultipleOfInteger(intValue, element.MultipleOf.Int64()) {
		return derp.Validation("Must be a multiple of " + convert.String(element.MultipleOf))
	}

	if (len(element.Enum) > 0) && !compare.Contains(element.Enum, intValue) {
		return derp.Validation("Must be one of the specified values")
	}

	return nil
}

// validateRequiredIf implements the Element interface
// It returns an error if the conditional expression is true but the value is empty
func (element Integer) validateRequiredIf(schema Schema, path list.List, globalValue any) error {

	const location = "schema.Integer.validateRequiredIf"

	// If there's no required-if condition, then skip this step
	if element.RequiredIf == "" {
		return nil
	}

	// Evaluate the condition
	isRequired, err := schema.Match(globalValue, exp.Parse(element.RequiredIf))

	if err != nil {
		return derp.Wrap(err, location, "Evaluating condition")
	}

	if !isRequired {
		return nil
	}

	if localValue, err := schema.Get(globalValue, path.String()); err != nil {
		return derp.Wrap(err, location, "Getting value for path", path.String())
	} else if compare.IsZero(localValue) {
		return derp.Validation("Field: " + path.String() + " is required based on condition: " + element.RequiredIf)
	}

	return nil
}

// GetElement implements the Element interface
// It returns the element at the specified path
func (element Integer) GetElement(name string) (Element, bool) {
	if name == "" {
		return element, true
	}
	return nil, false
}

// Inherit implements the Element interface
// It is a no-op for Integer elements
func (element Integer) Inherit(_ Element) {
	// Do nothing
}

// AllProperties returns a map of all properties for this element
func (element Integer) AllProperties() ElementMap {
	return ElementMap{
		"": element,
	}
}

/***********************************
 * Enumerator Interface
 ***********************************/

// Enumerate implements the "Enumerator" interface
func (element Integer) Enumerate() []string {
	return convert.SliceOfString(element.Enum)
}

/***********************************
 * Marshal / Unmarshal Methods
 ***********************************/

// MarshalJSON implements the json.Marshaler interface
func (element Integer) MarshalJSON() ([]byte, error) {
	return json.Marshal(element.MarshalMap())
}

// MarshalMap populates object data into a map[string]any
func (element Integer) MarshalMap() map[string]any {

	result := map[string]any{
		"type": TypeInteger,
	}

	if element.Default.IsPresent() {
		result["default"] = element.Default.Int64()
	}

	if element.Minimum.IsPresent() {
		result["minimum"] = element.Minimum.Int64()
	}

	if element.Maximum.IsPresent() {
		result["maximum"] = element.Maximum.Int64()
	}

	if element.MultipleOf.IsPresent() {
		result["multipleOf"] = element.MultipleOf.Int64()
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

	return result
}

// UnmarshalMap tries to populate this object using data from a map[string]any
func (element *Integer) UnmarshalMap(data map[string]any) error {

	if convert.String(data["type"]) != "integer" {
		return derp.Internal("schema.Integer.UnmarshalMap", "Data is not type 'integer'")
	}

	element.Default = convert.NullInt64(data["default"])
	element.Minimum = convert.NullInt64(data["minimum"])
	element.Maximum = convert.NullInt64(data["maximum"])
	element.MultipleOf = convert.NullInt64(data["multipleOf"])
	element.BitSize = convert.Int(data["bitSize"])
	if raw, ok := data["enum"]; ok {
		element.Enum = convert.SliceOfInt(raw)
	}
	element.Required = convert.Bool(data["required"])
	element.RequiredIf = convert.String(data["required-if"])

	return nil
}

// toInt64 converts any signed integer type into an int64, returning FALSE for any other
// value, including an unsigned integer.
func toInt64(value any) (int64, bool) {
	switch typed := value.(type) {

	case int:
		return int64(typed), true
	case int8:
		return int64(typed), true
	case int16:
		return int64(typed), true
	case int32:
		return int64(typed), true
	case int64:
		return int64(typed), true
	default:
		return 0, false
	}
}
