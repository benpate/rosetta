package schema

import (
	"encoding/json"
	"reflect"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/internal/describe"
	"github.com/benpate/rosetta/list"
)

// Element interface wraps all of the methods required for schema elements.
type Element interface {

	// DefaultValue returns the default value for this element
	DefaultValue() any

	// IsRequired returns true if this a value is required for this element
	IsRequired() bool

	// MarshalMap populates the object data into a map[string]any
	MarshalMap() map[string]any

	// GetElement returns a named sub-element of this element, if it exists.
	GetElement(string) (Element, bool)

	// Inherit copies any properties that this element does not define from the parent element
	Inherit(Element)

	// AllProperties returns a flat map of every property reachable from this element
	AllProperties() ElementMap

	// validateRequiredIf handles conditional validation of a required field
	validateRequiredIf(schema Schema, path list.List, globalValue any) error
}

// WritableElement represents an Element (usually a pointer to a concrete type) whose value can be changed.
type WritableElement interface {

	// UnmarshalMap tries to populate this object using data from a map[string]any
	UnmarshalMap(map[string]any) error

	// Element provides the read-only half of the contract
	Element
}

// inheritElement merges the parent element into the child, and returns the merged child.
func inheritElement(child Element, parent Element) Element {

	// Elements are values.  One built as a pointer is unwrapped here, once.
	child = unwrapElement(child)

	// RULE: A nil child is an undeclared property, so it is taken from the parent
	if isNil(child) {
		return copyInherited(parent)
	}

	// An Object inherits by writing through its Properties map, but Inherit has a value
	// receiver, so it cannot allocate that map on the caller's behalf.  Allocating here --
	// before delegating -- is what keeps inheritance into an empty Object from being
	// silently discarded.
	if object, isObject := child.(Object); isObject {

		if object.Properties == nil {
			object.Properties = make(ElementMap)
		}

		object.Inherit(parent)
		return object
	}

	// Every other element type inherits in place (all of them are no-ops today)
	child.Inherit(parent)
	return child
}

// unwrapElement returns the element a pointer points to, so that every type switch in this package
// sees a value.  A value, or a nil pointer, is returned as it is, and isNil reads the latter as nil.
func unwrapElement(element Element) Element {

	reflected := reflect.ValueOf(element)

	if (reflected.Kind() != reflect.Pointer) || reflected.IsNil() {
		return element
	}

	// RULE: Every element type satisfies Element by value, so the pointed-to value is one too
	if value, isElement := reflected.Elem().Interface().(Element); isElement {
		return value
	}

	return element
}

// copyInherited returns an element that a child can take from its parent and merge into later.
// An Object gets its own Properties map, at every depth. Every other element is returned as it is.
func copyInherited(element Element) Element {

	// Elements are values.  One built as a pointer is unwrapped here, once.
	element = unwrapElement(element)

	object, isObject := element.(Object)

	if !isObject {
		return element
	}

	// RULE: Only Properties is copied, because it is the only thing inheritance writes into
	properties := make(ElementMap, len(object.Properties))

	for name, property := range object.Properties {
		properties[name] = copyInherited(property)
	}

	object.Properties = properties
	return object
}

// UnmarshalJSON tries to parse a []byte into a schema.Element
func UnmarshalJSON(data []byte) (Element, error) {

	const location = "schema.UnmarshalJSON"

	var result map[string]any

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, derp.Internal(location, "Unmarshalling JSON", describe.JSON(err))
	}

	element, err := UnmarshalMap(result)

	if err != nil {
		return nil, derp.Wrap(err, location, "Unmarshalling map")
	}

	if element == nil {
		return nil, derp.Internal(location, "Unmarshalled element is nil")
	}

	return element, nil
}

// UnmarshalMap tries to parse a map[string]any into a schema.Element
func UnmarshalMap(data any) (Element, error) {

	const location = "schema.UnmarshalMap"

	// NILCHECK: Data cannot be nil
	if data == nil {
		return nil, derp.Internal(location, "Element is nil")
	}

	// Confirm that the data is a map[string]any
	dataMap, isMap := data.(map[string]any)

	if !isMap {
		return nil, derp.Internal(location, "Data is not a map[string]any", typeName(data))
	}

	// Convert the map value into the correct element.
	switch Type(convert.String(dataMap["type"])) {

	case TypeAny:
		result := Any{}
		if err := result.UnmarshalMap(dataMap); err != nil {
			return nil, err
		}
		return result, nil

	case TypeArray:
		result := Array{}
		if err := result.UnmarshalMap(dataMap); err != nil {
			return nil, err
		}
		return result, nil

	case TypeBoolean:
		result := Boolean{}
		if err := result.UnmarshalMap(dataMap); err != nil {
			return nil, err
		}
		return result, nil

	case TypeInteger:
		result := Integer{}
		if err := result.UnmarshalMap(dataMap); err != nil {
			return nil, err
		}
		return result, nil

	case TypeNumber:
		result := Number{}
		if err := result.UnmarshalMap(dataMap); err != nil {
			return nil, err
		}
		return result, nil

	case TypeObject:
		result := Object{}
		if err := result.UnmarshalMap(dataMap); err != nil {
			return nil, err
		}
		return result, nil

	case TypeString:
		result := String{}
		if err := result.UnmarshalMap(dataMap); err != nil {
			return nil, err
		}
		return result, nil
	}

	// Fall through to failure.  You should be disappointed.
	return nil, derp.Internal(location, "Unrecognized data type", typeName(data))
}
