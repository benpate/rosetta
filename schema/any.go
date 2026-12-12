package schema

import (
	"encoding/json"
	"reflect"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
)

// Any represents a schema that accepts any data type
type Any struct {
	Required       bool
	RequiredIf     string
	ValidIf        string
	ValidIfMessage string
}

// DefaultValue returns the default value for this element
func (element Any) DefaultValue() any {
	return nil
}

// IsRequired returns true if this a value is required for this element
func (element Any) IsRequired() bool {
	return element.Required
}

// Validate validates the provided value
func (element Any) Validate(_ any) error {
	return nil
}

// validateRequiredIf implements the Element interface.  It returns an error if the
// required-if condition holds but the value is empty.
func (element Any) validateRequiredIf(schema Schema, path list.List, globalValue any) error {
	return validateOwnRequiredIf(schema, element, element.RequiredIf, path, globalValue)
}

// pointedValue returns the value that a pointer points to, and any other value unchanged.
// A nil pointer is returned as it is.
func pointedValue(value any) any {

	reflected := reflect.ValueOf(value)

	if (reflected.Kind() != reflect.Pointer) || reflected.IsNil() {
		return value
	}

	return reflected.Elem().Interface()
}

// GetElement implements the Element interface
// It returns the element at the specified path
func (element Any) GetElement(_ string) (Element, bool) {
	return element, true
}

// Inherit implements the Element interface
// It is a no-op for Any elements
func (element Any) Inherit(_ Element) {
	// Do nothing
}

// AllProperties implements the Element interface
// It returns a map of all properties for this element
func (element Any) AllProperties() ElementMap {
	return ElementMap{
		"": element,
	}
}

/***********************************
 * Marshal / Unmarshal Methods
 ***********************************/

// MarshalJSON implements the json.Marshaler interface
func (element Any) MarshalJSON() ([]byte, error) {
	return json.Marshal(element.MarshalMap())
}

// MarshalMap populates the object data into a map[string]any
func (element Any) MarshalMap() map[string]any {

	result := map[string]any{
		"type":        TypeAny,
		"required":    element.Required,
		"required-if": element.RequiredIf,
	}

	marshalValidIf(result, element.ValidIf, element.ValidIfMessage)

	return result
}

// UnmarshalMap tries to populate this object using data from a map[string]any
func (element *Any) UnmarshalMap(data map[string]any) error {

	const location = "schema.Any.UnmarshalMap"

	// RULE: A nil Any has nowhere to store the element
	if element == nil {
		return derp.Internal(location, "Any must not be nil")
	}

	if convert.String(data["type"]) != "any" {
		return derp.Internal(location, "Data is not type 'any'")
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
