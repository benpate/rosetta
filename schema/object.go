package schema

import (
	"maps"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
)

// Object represents an object data type within a JSON-Schema.
type Object struct {
	Properties ElementMap `json:"properties"`
	Wildcard   Element    `json:"wildcard"`
	Required   bool       `json:"required"`
	RequiredIf string     `json:"required-if"`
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

	if child, ok := element.Properties[head]; ok {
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
		result[key] = element.DefaultValue()
	}

	return result
}

// IsRequired implements the Element interface
// returns TRUE if this element is a required field
func (element Object) IsRequired() bool {
	return element.Required
}

// validateRequiredIf implements the Element interface
// It returns an error if the conditional expression is true but the value is empty
func (element Object) validateRequiredIf(schema Schema, path list.List, globalValue any) error {

	const location = "schema.Object.validateRequiredIf"

	for name, subElement := range element.Properties {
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
	parentObject, isObject := parent.(Object)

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

// MarshalMap populates object data into a map[string]any
func (element Object) MarshalMap() map[string]any {

	properties := make(map[string]any, len(element.Properties))

	for key, property := range element.Properties {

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

	return result
}

// UnmarshalMap tries to populate this object using data from a map[string]any
func (element *Object) UnmarshalMap(data map[string]any) error {

	const location = "schema.Object.UnmarshalMap"

	if convert.String(data["type"]) != "object" {
		return derp.Internal(location, "Data must be a type 'object'")
	}

	// Handle "simple" required as a boolean
	if required, isBool := data["required"].(bool); isBool {
		element.Required = required
	}

	element.RequiredIf = convert.String(data["required-if"])

	// Handle property map
	if properties, isMap := data["properties"].(map[string]any); isMap {

		element.Properties = make(map[string]Element, len(properties))

		for key, value := range properties {

			if propertyMap, ok := value.(map[string]any); ok {

				// A required Object makes each property required, unless the property says
				// otherwise. The default goes into a copy, never into the caller's own map.
				if _, isStated := propertyMap["required"]; !isStated && element.Required {
					withDefault := make(map[string]any, len(propertyMap)+1)
					maps.Copy(withDefault, propertyMap)
					withDefault["required"] = true
					propertyMap = withDefault
				}

				// Errors are intentionally tolerated: a property using an unsupported construct
				// (e.g. a "$ref" reference this package does not resolve) is skipped so the rest of
				// the schema still loads, rather than failing the whole document.
				if propertyObject, err := UnmarshalMap(propertyMap); err == nil {
					element.Properties[key] = propertyObject
				}
			}
		}
	}

	// Handle other "wildcard" properties. As with properties above, an unsupported wildcard schema
	// is skipped rather than failing the whole document.
	if wildcard, ok := data["wildcard"].(map[string]any); ok {
		if wildcardObject, err := UnmarshalMap(wildcard); err == nil {
			element.Wildcard = wildcardObject
		}
	}

	return nil
}
