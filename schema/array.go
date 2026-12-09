package schema

import (
	"encoding/json"
	"strconv"

	"github.com/benpate/derp"
	"github.com/benpate/exp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
)

// Array represents an array data type within a JSON-Schema.
type Array struct {
	Items      Element `json:"items"`
	MinLength  int     `json:"minLength"`
	MaxLength  int     `json:"maxLength"`
	Required   bool    `json:"required"`
	RequiredIf string  `json:"required-if"`
}

/******************************************
 * Element Interface
 ******************************************/

// DefaultValue implements the Element interface
// It returns the default value for this element type
func (Array) DefaultValue() any {
	return []any{}
}

// IsRequired implements the Element interface
// It returns TRUE if this element is a required field
func (element Array) IsRequired() bool {
	return element.Required
}

// validateRequiredIf implements the Element interface
// It returns an error if the conditional expression is true but the value is empty
func (element Array) validateRequiredIf(schema Schema, path list.List, globalValue any) error {

	const location = "schema.Array.validateRequiredIf"

	// RULE: A `required-if` inside this Array's items is not supported, so this does not look
	// for one. A condition is a path from the schema root, and cannot name "this item".
	if element.RequiredIf == "" {
		return nil
	}

	// Get the value at this path, which is measured from the schema root
	localValue, err := schema.Get(globalValue, path.String())

	if err != nil {
		return derp.Wrap(err, location, "Getting value for path", path.String())
	}

	// Get the length of the value
	length, isLengthGetter := getLength(localValue)

	if !isLengthGetter {
		return derp.Validation("Array must implement LengthGetter interface")
	}

	// If the array is empty, then check for required" conditions
	if length == 0 {
		isRequired, err := schema.Match(globalValue, exp.Parse(element.RequiredIf))

		if err != nil {
			return derp.Wrap(err, location, "Evaluating condition")
		}

		if isRequired {
			return derp.Validation("Field: " + path.String() + " is required based on condition: " + element.RequiredIf)
		}

		return nil
	}

	// Otherwise, validate each item in the array
	for index := range length {
		subPath := path.PushTail(strconv.Itoa(index))

		if element.Items == nil {
			return derp.Internal(location, "Array items cannot be nil", path.String())
		}

		if err := element.Items.validateRequiredIf(schema, subPath, globalValue); err != nil {
			return derp.Wrap(err, "schema.Array.validateRequiredIf", "Validating object at index", index)
		}
	}

	return nil
}

// GetElement implements the Element interface
// It returns the element at the specified path
func (element Array) GetElement(name string) (Element, bool) {

	if name == "" {
		return element, true
	}

	head, tail := list.Split(name, list.DelimiterDot)

	var ok bool

	if element.MaxLength > 0 {
		_, ok = Index(head, element.MaxLength)

	} else {
		_, ok = Index(head)
	}

	// RULE: A nil Items element describes no item, so nothing below this Array can be found
	if !ok || isNil(element.Items) {
		return nil, false
	}

	return element.Items.GetElement(tail)
}

// Inherit implements the Element interface
// It is a no-op for Array elements
func (Array) Inherit(_ Element) {
	// Do nothing
}

// AllProperties implements the Element interface
// It returns a map of all properties for this element
func (element Array) AllProperties() ElementMap {
	return ElementMap{
		"": element,
	}
}

/******************************************
 * Array-Specific Methods
 ******************************************/

// GetLength returns the length of the array value (if the object implements LengthGetter)
func (Array) GetLength(value any) (int, bool) {
	return getLength(value)
}

// GetIndex returns the value at a specific index in the array (if the object implements ArrayGetter)
func (Array) GetIndex(value any, index int) (any, bool) {
	return getIndex(value, index)
}

// SetIndex sets the value at a specific index in the array (if the object implements ArraySetter)
func (Array) SetIndex(value any, index int, item any) bool {

	if setter, ok := value.(ArraySetter); ok {
		return setter.SetIndex(index, item)
	}

	return false
}

// Append adds a new item to the end of the array (if the object implements ArraySetter)
func (element Array) Append(value ArraySetter, item any) error {

	const location = "schema.Array.Append"

	// RULE: A nil list has nowhere to store the item, and its Length would panic
	if isNil(value) {
		return derp.Internal(location, "Cannot append to a nil list", typeName(value))
	}

	// Try to set the value at the end of the array
	if success := value.SetIndex(value.Length(), item); !success {
		return derp.Internal(location, "Setting value at end of array", typeName(value))
	}

	// Success
	return nil
}

/******************************************
 * Marshal / Unmarshal Methods
 ******************************************/

// MarshalJSON implements the json.Marshaler interface
func (element Array) MarshalJSON() ([]byte, error) {
	return json.Marshal(element.MarshalMap())
}

// MarshalMap populates object data into a map[string]any.  A nil Items element is left out.
func (element Array) MarshalMap() map[string]any {

	result := map[string]any{
		"type":        TypeArray,
		"minLength":   element.MinLength,
		"maxLength":   element.MaxLength,
		"required":    element.Required,
		"required-if": element.RequiredIf,
	}

	if !isNil(element.Items) {
		result["items"] = element.Items.MarshalMap()
	}

	return result
}

// UnmarshalMap tries to populate this object using data from a map[string]any
func (element *Array) UnmarshalMap(data map[string]any) error {

	const location = "schema.Array.UnmarshalMap"

	var err error

	// RULE: `type` must be "array"
	if convert.String(data["type"]) != "array" {
		return derp.Internal(location, "Data must be type 'array'")
	}

	// Try to retrieve the array items from the data map
	items, err := UnmarshalMap(data["items"])

	if err != nil {
		return derp.Wrap(err, location, "Unmarshalling 'items'")
	}

	if items == nil {
		return derp.Internal(location, "'items' must not be nil")
	}

	// Populate the element
	element.Items = items
	element.MinLength = convert.Int(data["minLength"])
	element.MaxLength = convert.Int(data["maxLength"])
	element.Required = convert.Bool(data["required"])
	element.RequiredIf = convert.String(data["required-if"])

	return err
}
