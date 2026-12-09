package schema

import (
	"reflect"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/pointer"
)

// Append appends a value to the array at the specified path within the object according to this schema.
// A value the schema refuses, or one that would make the array too long, leaves the object unchanged.
func (schema Schema) Append(object any, path string, value any) error {

	const location = "schema.Schema.Append"

	element, exists := schema.GetArrayElement(path)

	if !exists {
		return derp.Internal(location, "Schema element must be an array", path)
	}

	// Get Original Value
	originalValue, err := schema.Get(object, path)

	if err != nil {
		return derp.Wrap(err, location, "Getting value", path)
	}

	// RULE: The value is appended to a copy of the list, because a list reached by pointer would
	// otherwise keep the item when Set refuses the result below
	setter, isSetter := copyOfList(originalValue).(ArraySetter)

	if !isSetter {
		return derp.Internal(location, "Value must implement ArraySetter interface", path, typeName(originalValue))
	}

	// Append to the copy
	if err := element.Append(setter, value); err != nil {
		return derp.Wrap(err, location, "Appending value", path)
	}

	// Validate the grown copy and store it where the list was. The pointer is passed, rather than
	// the list it points to, so that Set's validation can treat it as an ArrayGetterSetter.
	if err := schema.Set(object, path, setter); err != nil {
		return derp.Wrap(err, location, "Re-populating value", path)
	}

	return nil
}

// copyOfList returns a pointer to a shallow copy of a list, whether the list arrives by value or by pointer
func copyOfList(value any) any {

	reflected := reflect.ValueOf(value)

	// A list that arrives by pointer is copied from the list it points to
	if (reflected.Kind() == reflect.Pointer) && !reflected.IsNil() {
		return pointer.To(reflected.Elem().Interface())
	}

	return pointer.To(value)
}
