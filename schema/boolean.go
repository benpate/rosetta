package schema

import (
	"encoding/json"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
	"github.com/benpate/rosetta/null"
)

// Boolean represents a boolean data type within a JSON-Schema.
type Boolean struct {
	Default        null.Bool `json:"default"`
	Required       bool      `json:"required"`
	RequiredIf     string    `json:"required-if"`
	ValidIf        string    `json:"valid-if"`
	ValidIfMessage string    `json:"valid-if-message"`
}

/***********************************
 * Element Interface
 ***********************************/

// DefaultValue is a part of the Element interface
func (element Boolean) DefaultValue() any {
	return element.Default.Bool()
}

// IsRequired is a part of the Element interface
// it returns TRUE if this element is a required field
func (element Boolean) IsRequired() bool {
	return element.Required
}

// Validate validates a generic value using this schema.
// It is not part of the Element interface
func (element Boolean) Validate(object any) error {

	boolValue, ok := object.(bool)

	if !ok {
		return derp.Validation("Must be a boolean")
	}

	if element.Required && (!boolValue) {
		return derp.Validation("Value is required")
	}

	return nil
}

// validateRequiredIf implements the Element interface.  It returns an error if the
// required-if condition holds but the value is empty.
func (element Boolean) validateRequiredIf(schema Schema, path list.List, globalValue any) error {
	return validateOwnRequiredIf(schema, element, element.RequiredIf, path, globalValue)
}

// GetElement implements the Element interface
// It returns the element at the specified path
func (element Boolean) GetElement(name string) (Element, bool) {

	if name == "" {
		return element, true
	}
	return nil, false
}

// Inherit implements the Element interface
// It is a no-op for Boolean elements
func (Boolean) Inherit(_ Element) {
	// Do nothing
}

// AllProperties returns a map of all properties for this element
func (element Boolean) AllProperties() ElementMap {
	return ElementMap{
		"": element,
	}
}

/***********************************
 * Marshal / Unmarshal Methods
 ***********************************/

// MarshalJSON implements the json.Marshaler interface
func (element Boolean) MarshalJSON() ([]byte, error) {
	return json.Marshal(element.MarshalMap())
}

// MarshalMap populates object data into a map[string]any
func (element Boolean) MarshalMap() map[string]any {

	result := map[string]any{
		"type": TypeBoolean,
	}

	if element.Default.IsPresent() {
		result["default"] = element.Default.Bool()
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
func (element *Boolean) UnmarshalMap(data map[string]any) error {

	const location = "schema.Boolean.UnmarshalMap"

	// RULE: A nil Boolean has nowhere to store the element
	if element == nil {
		return derp.Internal(location, "Boolean must not be nil")
	}

	if convert.String(data["type"]) != "boolean" {
		return derp.Internal(location, "Data is not type 'boolean'")
	}

	element.Default = convert.NullBool(data["default"])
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
