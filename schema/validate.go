package schema

import (
	"reflect"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
)

// Validate checks a value against a schema, and returns an error when it does not conform as given.
// A value that a format or a limit would rewrite is not valid as given; Normalize rewrites it instead.
func Validate(schema Schema, value any) error {

	const location = "schema.Validate"

	// RULE: Schema element cannot be nil
	if isNil(schema.Element) {
		return derp.Internal(location, "Schema must not be nil")
	}

	// Validate the value using the schema's element
	rootValue, restore := addressableRoot(schema.Element, value)
	result, rewrites, err := validate(schema.Element, rootValue)

	// On error, name the ORIGINAL value's type: validate() can return nil, or a wrapped copy.
	if err != nil {
		return derp.Wrap(err, location, "Value is not valid for this schema", typeName(value))
	}

	// RULE: A value that had to be rewritten (clamped or formatted) is not valid as-given, because
	// Validate() answers whether the value already conforms.  The error details name each
	// rewritten path, and never its value.
	if len(rewrites) > 0 {
		return derp.Validation("Value is not valid for this schema", rewrites.details())
	}

	// Handle special cases for "required-if" fields
	if err := schema.ValidateRequiredIf(restore(result)); err != nil {
		return derp.Wrap(err, location, "Validating `required-if` fields", typeName(value))
	}

	// Handle conditions that may compare one field with another
	if err := schema.ValidateValidIf(restore(result)); err != nil {
		return derp.Wrap(err, location, "Validating `valid-if` fields", typeName(value))
	}

	return nil
}

// addressableRoot prepares the top-level value for validation: a map or a list held by value is
// validated through a pointer to a copy, as a nested one is, and anything else is unchanged
func addressableRoot(element Element, value any) (any, func(any) any) {

	// RULE: Only a map or a list.  A struct held by value stays unwritable, because Emissary's
	// newStartupStream relies on SetAll refusing a whole model.Content
	if kind := reflect.ValueOf(value).Kind(); (kind != reflect.Map) && (kind != reflect.Slice) {
		return value, func(validated any) any { return validated }
	}

	return addressableItem(element, value)
}

// validate checks a value against a schema element and updates it where necessary,
// returning a rewriteList that records every value that had to be modified
func validate(element Element, value any) (any, rewriteList, error) {

	const location = "schema.validate"

	// Elements are values.  One built as a pointer is unwrapped here, once, so the switch sees it.
	element = unwrapElement(element)

	// Leaf validators report only a changed flag.  It becomes a rewrite record here, where
	// both the before and after values are in hand.

	switch typedElement := element.(type) {

	case Any:
		result, changed, err := validate_Any(typedElement, value)
		return result, newRewriteList(changed), err

	case Array:
		return validate_Array(typedElement, value)

	case Boolean:
		result, changed, err := validate_Boolean(typedElement, value)
		return result, newRewriteList(changed), err

	case Integer:
		result, changed, err := validate_Integer(typedElement, value)
		return result, newRewriteList(changed), err

	case Number:
		result, changed, err := validate_Number(typedElement, value)
		return result, newRewriteList(changed), err

	case Object:

		// RULE: An Object describes a map or a struct, so a single value or a list is refused
		if err := requireMapKind(value); err != nil {
			return nil, nil, err
		}

		return validate_Object(typedElement, value)

	case String:
		result, changed, err := validate_String(typedElement, stringOf(value))
		return result, newRewriteList(changed), err
	}

	// This is an invalid element type (this should never happen)
	return nil, nil, derp.Internal(location, "Invalid element type", typeName(element))
}

// stringOf reads a value as a string.  A named string type is read by its kind, because
// convert.String returns "" for a type it does not list.
func stringOf(value any) string {

	result, ok := convert.StringOk(value, "")

	if ok {
		return result
	}

	if reflected := reflect.ValueOf(value); reflected.Kind() == reflect.String {
		return reflected.String()
	}

	return result
}
