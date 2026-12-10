package schema

import (
	"maps"
	"slices"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
)

/******************************************
 * valid-if Conditions
 *
 * A valid-if condition must hold whenever its field
 * has a value.  It is checked against the whole value,
 * after every field is set, wherever required-if is.
 ******************************************/

// ValidateValidIf returns an error if any field in the schema holds a value that fails its
// valid-if condition.  An empty field is not checked.
func (schema Schema) ValidateValidIf(value any) error {

	const location = "schema.Schema.ValidateValidIf"

	// RULE: Schema element cannot be nil
	if isNil(schema.Element) {
		return derp.Internal(location, "Schema must not be nil")
	}

	return validateValidIf(schema, schema.Element, list.ByDot(""), value)
}

// validateValidIf checks an element's own valid-if condition, then its properties' conditions
func validateValidIf(schema Schema, element Element, path list.List, globalValue any) error {

	const location = "schema.validateValidIf"

	// Elements are values.  One built as a pointer is unwrapped here, once.
	element = unwrapElement(element)

	// RULE: A nil element is an undeclared one, and has no condition
	if isNil(element) {
		return nil
	}

	// Check this element's own condition before its properties' conditions
	if err := validateOwnValidIf(schema, element, path, globalValue); err != nil {
		return err
	}

	// RULE: Array items and Wildcard values are not walked, because a condition is a
	// path from the schema root and cannot name "this item"
	object, isObject := element.(Object)

	if !isObject {
		return nil
	}

	if err := validateValidIfProperties(schema, object, path, globalValue); err != nil {
		return derp.Wrap(err, location, "Validating properties", path.String())
	}

	// All in good standing
	return nil
}

// validateValidIfProperties checks the valid-if conditions of an Object's properties, in name order
func validateValidIfProperties(
	schema Schema, object Object, path list.List, globalValue any,
) error {

	const location = "schema.validateValidIfProperties"

	// Walk the properties in a fixed order, so that the first failure is always the same one
	for _, name := range slices.Sorted(maps.Keys(object.Properties)) {

		// RULE: A nil child is an undeclared property, and has no condition
		property, exists := object.Properties[name]

		if !exists || isNil(property) {
			continue
		}

		subPath := path.PushTail(name)

		if err := validateValidIf(schema, property, subPath, globalValue); err != nil {
			return derp.Wrap(err, location, "Validating property", subPath.String())
		}
	}

	// Nothing to see here
	return nil
}

// validateOwnValidIf returns an error if this element's value is present and fails its condition
func validateOwnValidIf(schema Schema, element Element, path list.List, globalValue any) error {

	const location = "schema.validateOwnValidIf"

	condition, message := validIfOf(element)

	if condition == "" {
		return nil
	}

	// RULE: An empty field is not checked, so an optional field needs no condition about itself
	isPresent, err := hasValue(schema, element, path, globalValue)

	if err != nil {
		return derp.Wrap(err, location, "Getting value for path", path.String())
	}

	if !isPresent {
		return nil
	}

	// Evaluate the condition against the whole value
	isValid, err := schema.evaluateCondition(globalValue, condition)

	if err != nil {
		return derp.Wrap(err, location, "Evaluating valid-if condition", path.String())
	}

	if isValid {
		return nil
	}

	// RULE: The schema's own message is the root, because it is what a form shows its visitor
	if message == "" {
		message = "Field: " + path.String() + " is not valid"
	}

	return derp.Validation(message, path.String())
}

// validIfOf returns an element's valid-if condition and message
func validIfOf(element Element) (condition, message string) {

	switch typed := element.(type) {

	case Any:
		return typed.ValidIf, typed.ValidIfMessage

	case Array:
		return typed.ValidIf, typed.ValidIfMessage

	case Boolean:
		return typed.ValidIf, typed.ValidIfMessage

	case Integer:
		return typed.ValidIf, typed.ValidIfMessage

	case Number:
		return typed.ValidIf, typed.ValidIfMessage

	case Object:
		return typed.ValidIf, typed.ValidIfMessage

	case String:
		return typed.ValidIf, typed.ValidIfMessage
	}

	return "", ""
}

// marshalValidIf writes an element's valid-if condition and message into its map, when it has them
func marshalValidIf(result map[string]any, condition, message string) {

	if condition != "" {
		result["valid-if"] = condition
	}

	if message != "" {
		result["valid-if-message"] = message
	}
}

// unmarshalValidIf reads an element's valid-if condition and message from its map, and refuses a
// condition that cannot be parsed
func unmarshalValidIf(data map[string]any) (condition, message string, err error) {

	condition, err = unmarshalCondition(data, "valid-if")

	if err != nil {
		return "", "", derp.Wrap(err, "schema.unmarshalValidIf", "Reading valid-if condition")
	}

	return condition, convert.String(data["valid-if-message"]), nil
}
