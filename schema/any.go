package schema

import (
	"encoding/json"
	"reflect"

	"github.com/benpate/derp"
	"github.com/benpate/exp"
	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
)

// Any represents a schema that accepts any data type
type Any struct {
	Required   bool
	RequiredIf string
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

// validateRequiredIf returns an error if the conditional expression is true but the value is empty
func (element Any) validateRequiredIf(schema Schema, path list.List, value any) error {

	const location = "schema.Any.validateRequiredIf"

	// If RequiredIf is not set, then exit
	if element.RequiredIf == "" {
		return nil
	}

	// Evaluate the RequiredIf expression
	isRequired, err := schema.Match(value, exp.Parse(element.RequiredIf))

	if err != nil {
		return derp.Wrap(err, location, "Evaluating condition")
	}

	// If the expression did not evaluat to TRUE, then exit
	if !isRequired {
		return nil
	}

	// Find the propertyValue in the global object
	propertyValue, err := schema.Get(value, path.String())

	if err != nil {
		return derp.Wrap(err, location, "Getting value for path", path.String())
	}

	// RULE: A struct hands back a pointer to its field, and a pointer that is not nil never
	// reads as zero. The value it points to is what has to be present.
	propertyValue = pointedValue(propertyValue)

	// The value is required, but missing, so.. error.
	if compare.IsZero(propertyValue) {
		return derp.Validation("Field: " + path.String() + " is required based on condition: " + element.RequiredIf)
	}

	// The value is required, but present, so.. success.
	return nil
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

	return map[string]any{
		"type":        TypeAny,
		"required":    element.Required,
		"required-if": element.RequiredIf,
	}
}

// UnmarshalMap tries to populate this object using data from a map[string]any
func (element *Any) UnmarshalMap(data map[string]any) error {

	if convert.String(data["type"]) != "any" {
		return derp.Internal("schema.Any.UnmarshalMap", "Data is not type 'any'")
	}

	element.Required = convert.Bool(data["required"])
	element.RequiredIf = convert.String(data["required-if"])

	return nil
}
