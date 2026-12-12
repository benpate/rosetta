package schema

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
)

// Object represents an object data type within a JSON-Schema.
type Object struct {
	Properties     ElementMap `json:"properties"`
	Wildcard       Element    `json:"wildcard"`
	Required       bool       `json:"required"`
	RequiredIf     string     `json:"required-if"`
	ValidIf        string     `json:"valid-if"`
	ValidIfMessage string     `json:"valid-if-message"`
}

/***********************************
 * Container Interface
 ***********************************/

// GetElement returns the element at the specified path within the object
func (element Object) GetElement(name string) (Element, bool) {

	if name == "" {
		return element, true
	}

	head, tail := list.Split(name, list.DelimiterDot)

	// RULE: A nil child is an undeclared property, so neither it nor anything below it is found
	if child, ok := element.Properties[head]; ok {

		if isNil(child) {
			return nil, false
		}

		return child.GetElement(tail)
	}

	if element.Wildcard != nil {
		return element.Wildcard.GetElement(tail)
	}

	return nil, false
}

/***********************************
 * Element Interface
 ***********************************/

// DefaultValue implements the Element interface
// It returns the default value for this element type.  In a special case for objects,
// which can be represented as both Go structs and maps, this returns a map[string]any that has been
// populated with any known default keys.
func (element Object) DefaultValue() any {
	result := make(map[string]any)

	for key, element := range element.Properties {

		// A nil child is an undeclared property, and has no default
		if isNil(element) {
			continue
		}

		result[key] = element.DefaultValue()
	}

	return result
}

// IsRequired implements the Element interface
// returns TRUE if this element is a required field
func (element Object) IsRequired() bool {
	return element.Required
}

// validateRequiredIf implements the Element interface.  It returns an error if the Object's
// required-if condition holds but it is absent, then checks its properties' conditions.
func (element Object) validateRequiredIf(schema Schema, path list.List, globalValue any) error {

	const location = "schema.Object.validateRequiredIf"

	// Check this Object's own condition before its properties' conditions
	if err := validateOwnRequiredIf(schema, element, element.RequiredIf, path, globalValue); err != nil {
		return err
	}

	// RULE: A Wildcard's condition is not evaluated, as with an Array's items, because a
	// condition is a path from the schema root and cannot name "this key"
	for _, name := range slices.Sorted(maps.Keys(element.Properties)) {

		// A nil child is an undeclared property, and has no condition
		subElement, exists := element.Properties[name]

		if !exists || (subElement == nil) || isNil(subElement) {
			continue
		}

		subPath := path.PushTail(name)

		if err := subElement.validateRequiredIf(schema, subPath, globalValue); err != nil {
			return derp.Wrap(err, location, "Validating property", subPath.String())
		}
	}

	return nil
}

// Inherit implements the Element interface
// It inherits properties from the parent element
func (element Object) Inherit(parent Element) {

	// RULE: Only an Object can pass properties down to another Object
	parentObject, isObject := unwrapElement(parent).(Object)

	if !isObject {
		return
	}

	// RULE: Inheritance works by writing through the Properties map, and this value
	// receiver cannot hand a freshly allocated map back to its caller.  Every call site
	// inside this package goes through inheritElement, which allocates the map first,
	// so a nil map here means a caller reached past that and there is nowhere to write.
	if element.Properties == nil {
		return
	}

	// Inherit each property from the parent
	for propertyName, parentProperty := range parentObject.Properties {

		property, isPresent := element.Properties[propertyName]

		// A property the child does not declare is taken from the parent. It is a copy, so that
		// a later merge into the child cannot write into the parent's own Properties.
		if !isPresent {
			element.Properties[propertyName] = copyInherited(parentProperty)
			continue
		}

		// Otherwise, merge the parent's definition into the child's
		element.Properties[propertyName] = inheritElement(property, parentProperty)
	}
}

// AllProperties implements the Element interface
// It returns a flat map of the named properties, with nested Objects flattened into dotted keys
func (element Object) AllProperties() ElementMap {

	result := make(ElementMap, len(element.Properties))

	for name, property := range element.Properties {

		// A nil child is an undeclared property, and is left out
		if isNil(property) {
			continue
		}

		// Elements are values.  One built as a pointer is unwrapped here, once.
		property = unwrapElement(property)

		if object, ok := property.(Object); ok {

			for subName, subProperty := range object.AllProperties() {
				result[name+"."+subName] = subProperty
			}

		} else {
			result[name] = property
		}
	}

	return result
}

/***********************************
 * Marshal / Unmarshal Methods
 ***********************************/

// MarshalJSON implements the json.Marshaler interface
func (element Object) MarshalJSON() ([]byte, error) {
	return json.Marshal(element.MarshalMap())
}

// MarshalMap populates object data into a map[string]any
func (element Object) MarshalMap() map[string]any {

	properties := make(map[string]any, len(element.Properties))

	for key, property := range element.Properties {

		// A nil child is an undeclared property, and is left out
		if isNil(property) {
			continue
		}

		propertyMap := property.MarshalMap()

		// RULE: Beneath a required Object, every property states its own "required". A
		// property that left it out would be read back as required (see UnmarshalMap).
		if element.Required {
			if _, isStated := propertyMap["required"]; !isStated {
				propertyMap["required"] = false
			}
		}

		properties[key] = propertyMap
	}

	result := map[string]any{
		"type":       TypeObject,
		"properties": properties,
	}

	if element.Wildcard != nil {
		result["wildcard"] = element.Wildcard.MarshalMap()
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
func (element *Object) UnmarshalMap(data map[string]any) error {

	const location = "schema.Object.UnmarshalMap"

	// RULE: A nil Object has nowhere to store the element
	if element == nil {
		return derp.Internal(location, "Object must not be nil")
	}

	if convert.String(data["type"]) != "object" {
		return derp.Internal(location, "Data must be a type 'object'")
	}

	// Handle "simple" required as a boolean
	if required, isBool := data["required"].(bool); isBool {
		element.Required = required
	}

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

	// Handle property map
	if properties, isMap := data["properties"].(map[string]any); isMap {

		unmarshalled, err := unmarshalProperties(properties, element.propertyDefaults())

		if err != nil {
			return derp.Wrap(err, location, "Unmarshalling properties")
		}

		element.Properties = unmarshalled
	}

	// Handle other "wildcard" properties. As with properties above, an unsupported wildcard schema
	// is skipped rather than failing the whole document.
	if wildcard, ok := data["wildcard"].(map[string]any); ok {
		wildcardObject, err := unmarshalOptional(wildcard)

		if err != nil {
			return derp.Wrap(err, location, "Unmarshalling wildcard")
		}

		if wildcardObject != nil {
			element.Wildcard = wildcardObject
		}
	}

	return nil
}

// propertyDefaults returns the values each property takes unless it states its own: a
// required Object makes each of its properties required.
func (element Object) propertyDefaults() map[string]any {

	if element.Required {
		return map[string]any{"required": true}
	}

	return nil
}

// unmarshalProperties reads an Object's property map.  A property that uses an unsupported
// construct (e.g. a "$ref" this package does not resolve) is skipped, so the rest still loads.
func unmarshalProperties(properties, defaults map[string]any) (map[string]Element, error) {

	const location = "schema.unmarshalProperties"

	result := make(map[string]Element, len(properties))

	for key, value := range properties {

		propertyMap, isMap := value.(map[string]any)

		if !isMap {
			continue
		}

		propertyObject, err := unmarshalOptional(withDefaults(propertyMap, defaults))

		if err != nil {
			return nil, derp.Wrap(err, location, "Unmarshalling property", key)
		}

		if propertyObject != nil {
			result[key] = propertyObject
		}
	}

	return result, nil
}

// withDefaults returns the property map with each default it does not state.  The defaults go
// into a copy, never into the caller's own map.
func withDefaults(propertyMap, defaults map[string]any) map[string]any {

	if len(defaults) == 0 {
		return propertyMap
	}

	result := make(map[string]any, len(propertyMap)+len(defaults))
	maps.Copy(result, defaults)
	maps.Copy(result, propertyMap)

	return result
}
