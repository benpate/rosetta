package schema

import (
	"net/url"
	"reflect"
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
)

// Set sets the value at the specified path within the object according to this schema
func (schema Schema) Set(object any, path string, value any) error {

	const location = "schema.Schema.Set"

	// RULE: SetProperty walks a path one segment at a time, so an unbounded path could exhaust
	// the stack.  The error never repeats the path, which can be very long.
	if hasTooManySegments(path) {
		return derp.Validation("Field path is too deep", location, maxPathSegments)
	}

	// RULE: A path comes from the client (a form field's name), and the errors below repeat it,
	// so its length is bounded here.  This error never repeats it.
	if len(path) > maxPathLength {
		return derp.Validation("Field path is too long", location, maxPathLength)
	}

	// RULE: An unknown path is a client-input problem (a form posting a field the schema
	// does not define), so it is a validation error that names the field -- not a 400.
	// A path with an empty segment ("name.") names no field at all.
	element, ok := schema.GetElement(path)

	if !ok || hasEmptySegment(path) {
		return derp.Validation("Unknown field: "+path, location, path)
	}

	// Validate the value (and update if necessary) against the schema rules for this element
	elementValue, restore := addressableRoot(element, value)
	validated, _, err := validate(element, elementValue)

	if err != nil {

		// Re-root a validation failure with the failing path prefixed, so handlers that
		// surface the ROOT message of a 422 chain can tell the user WHICH field failed.
		// The original error rides along as a detail (outside the unwrap chain) for the log.
		if derp.IsValidation(err) {
			return derp.Validation(path+": "+derp.RootMessage(err), location, err)
		}

		return derp.Wrap(err, location, "Value is not valid for this schema", path, typeName(value))
	}

	// set the property value in the object
	return SetProperty(schema.Element, object, path, restore(validated))
}

// SetAll sets every value through Set, in path order with list indexes compared as numbers,
// stopping at the first error, then confirms the object's required-if and valid-if conditions.
func (schema Schema) SetAll(object any, values map[string]any) error {

	const location = "schema.Schema.SetAll"

	// Set each value in the schema.  Sorted paths make the first error the same on every run,
	// set a parent ("data") before its children, and fill a list in index order.
	for _, path := range sortedPaths(values) {

		value := values[path]

		// Try to set the value in the object.
		if err := schema.Set(object, path, value); err != nil {
			return derp.Wrap(err, location, "Setting value", pathDetail(path), typeName(value))
		}
	}

	// Confirm required-if constraints once all values are set
	if err := schema.ValidateRequiredIf(object); err != nil {
		return derp.Wrap(err, location, "Validating values", typeName(object))
	}

	// Confirm valid-if constraints, which may compare one field with another
	if err := schema.ValidateValidIf(object); err != nil {
		return derp.Wrap(err, location, "Validating conditions", typeName(object))
	}

	// Success!!
	return nil
}

// SetURLValues sets every form value through Set, in the same path order as SetAll, stopping at
// the first error, then confirms the object's required-if and valid-if conditions.
func (schema Schema) SetURLValues(object any, values url.Values) error {

	const location = "schema.Schema.SetURLValues"

	// Set each value in the schema.  Sorted paths make the first error the same on every run,
	// set a parent ("data") before its children, and fill a list in index order.
	for _, path := range sortedPaths(values) {

		value := values[path]

		// Try to set the value in the object
		if err := schema.Set(object, path, value); err != nil {
			return derp.Wrap(err, location, "Setting value", pathDetail(path), typeName(value))
		}
	}

	// Confirm required-if constraints once all values are set
	if err := schema.ValidateRequiredIf(object); err != nil {
		return derp.Wrap(err, location, "Validating values", typeName(object))
	}

	// Confirm valid-if constraints, which may compare one field with another
	if err := schema.ValidateValidIf(object); err != nil {
		return derp.Wrap(err, location, "Validating conditions", typeName(object))
	}

	// Success!!
	return nil
}

// pathDetail returns a path as an error detail: whole when Set would accept its length, and
// otherwise as its length alone, because a client chooses a path and an error log stores it
func pathDetail(path string) string {

	if len(path) <= maxPathLength {
		return path
	}

	return "path of " + convert.String(len(path)) + " bytes"
}

// SetProperty sets the value at the specified path within the object according to the provided schema
func SetProperty(element Element, object any, path string, value any) (err error) {

	const location = "schema.SetProperty"

	// RULE: Each segment is one more level of recursion, and a stack overflow cannot be
	// recovered, so this exported entry bounds the path as Set does
	if hasTooManySegments(path) {
		return derp.Validation("Field path is too deep", location, maxPathSegments)
	}

	// RULE: The errors below repeat the path, so its length is bounded here, as in Set
	if len(path) > maxPathLength {
		return derp.Validation("Field path is too long", location, maxPathLength)
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			err = derp.Internal(
				location, "Panic while setting value", path, typeName(value), typeName(recovered),
			)
		}
	}()

	// In rare cases, we may need to set an entire element in one call (for instance,
	// when a nested Object property was rewritten during validation and must be written
	// back to its parent).  The path is empty because we have already descended to the
	// target.
	if path == "" {

		// A value that knows how to set itself is always preferred.
		if setter, ok := object.(ValueSetter); ok {
			if err := setter.SetValue(value); err != nil {
				return derp.Wrap(err, location, "Setting value", typeName(object), typeName(value))
			}
			return nil
		}

		// Otherwise, if we hold an addressable pointer to the target (the usual case for
		// struct fields reached via PointerGetter), assign the value through it using
		// reflection.  For pointer-backed properties the value was already mutated in
		// place during validation, so this is typically a harmless self-assignment -- but
		// it also correctly handles the case where validation returned a NEW value.
		if err := setByReflection(object, value); err != nil {
			return derp.Wrap(
				err, location,
				"Setting value on empty path", typeName(object), typeName(element), typeName(value),
			)
		}

		return nil
	}

	// Split the path into head and tail
	head, tail, _ := strings.Cut(path, ".")

	// FInd the property definition for the first path segment
	subElement, ok := element.GetElement(head)

	if !ok {
		return derp.Internal(location, "Property does not exist in schema", head, path)
	}

	return setPropertyAs(element, subElement, object, path, head, tail, value)
}

// setPropertyKey writes the value to one key of the object, described by subElement.  The key is
// used as given, so a dot or an empty string is part of the key, not a path.
func setPropertyKey(
	element Element, subElement Element, object any, key string, value any,
) (err error) {

	const location = "schema.setPropertyKey"

	defer func() {
		if recovered := recover(); recovered != nil {
			err = derp.Internal(
				location, "Panic while setting value", key, typeName(value), typeName(recovered),
			)
		}
	}()

	return setPropertyAs(element, subElement, object, key, key, "", value)
}

// setPropertyAs writes the value at head.tail with the setter that subElement's type calls for
func setPropertyAs(
	element Element, subElement Element, object any,
	path string, head string, tail string, value any,
) error {

	const location = "schema.setPropertyAs"

	// Use the element type to find the correct property setter.  An element built as a pointer is
	// unwrapped so that the switch sees it.
	switch typed := unwrapElement(subElement).(type) {

	case Any, Array, Object:
		return setProperty_Object(element, typed, object, path, head, tail, value)

	case Boolean:
		return setProperty_Boolean(object, path, value)

	case Integer:
		if typed.BitSize == 64 {
			return setProperty_Integer64(object, path, value)
		}

		return setProperty_Integer32(object, path, value)

	case Number:
		return setProperty_Number(object, path, value)

	case String:
		return setProperty_String(object, path, value)
	}

	return derp.Internal(location, "Unsupported element type", path, typeName(subElement), typeName(object))
}

// setProperty_Object sets a value beneath an Any, Array, or Object element.  Schema walks into
// a map's children itself; structs and lists hand back each child through PointerGetter.
func setProperty_Object(parentElement Element, childElement Element, object any, path string, head string, tail string, value any) error {

	// Maps store one key at a time, and schema chooses the container for each child
	if setter, ok := object.(KeySetter); ok {
		return setMapChild(setter, childElement, object, head, tail, value)
	}

	// A typed map, such as mapof.String, stores a single key through its own setter
	if (tail == "") && setTypedMapKey(object, head, value) {
		return nil
	}

	return setOtherChild(parentElement, childElement, object, path, head, tail, value)
}

// setProperty_Boolean sets a boolean value in the object.
func setProperty_Boolean(object any, path string, value any) error {

	const location = "schema.setProperty_Boolean"

	// Convert the value to a bool
	boolValue := convert.Bool(value)

	// Try to set the value using the BoolSetter interface
	if setter, ok := object.(BoolSetter); ok {
		if setter.SetBool(path, boolValue) {
			return nil
		}
	}

	// Try to set the value using the PointerGetter interface
	if getter, ok := object.(PointerGetter); ok {
		if pointer, ok := getter.GetPointer(path); ok {
			if value, ok := pointer.(*bool); ok {
				*value = boolValue
				return nil
			}
		}
	}

	// Cannot set the value
	return derp.Internal(
		location, "Target Object must be a BoolSetter or PointerGetter", path, typeName(object),
	)
}

// setProperty_Integer32 sets a 32-bit integer value in the object.
func setProperty_Integer32(object any, path string, value any) error {

	const location = "schema.setProperty_Integer32"

	// Convert the value to an int
	intValue := convert.Int(value)

	// Try to set the value using the IntSetter interface
	if setter, ok := object.(IntSetter); ok {
		if setter.SetInt(path, intValue) {
			return nil
		}
	}

	// Try to set the value using the PointerGetter interface
	if getter, ok := object.(PointerGetter); ok {
		if pointer, ok := getter.GetPointer(path); ok {
			if value, ok := pointer.(*int); ok {
				*value = intValue
				return nil
			}
		}
	}

	// Cannot set the value
	return derp.Internal(
		location, "Target Object must be an IntSetter or PointerGetter", path, typeName(object),
	)
}

// setProperty_Integer64 sets a 64-bit integer value in the object.
func setProperty_Integer64(object any, path string, value any) error {

	const location = "schema.setProperty_Integer64"

	// Convert the value to an int64
	int64Value := convert.Int64(value)

	// Try to set the value using the Int64Setter interface
	if setter, ok := object.(Int64Setter); ok {
		if setter.SetInt64(path, int64Value) {
			return nil
		}
	}

	// Try to set the value using the PointerGetter interface
	if getter, ok := object.(PointerGetter); ok {
		if pointer, ok := getter.GetPointer(path); ok {
			if value, ok := pointer.(*int64); ok {
				*value = int64Value
				return nil
			}
		}
	}

	// Cannot set the value
	return derp.Internal(
		location, "Target Object must be an Int64Setter or PointerGetter", path, typeName(object),
	)
}

// setProperty_Number writes a float64 value into the named property of the object.
func setProperty_Number(object any, path string, value any) error {

	const location = "schema.setProperty_Number"

	// Convert the value to a float
	floatValue := convert.Float(value)

	// Try to set the value using the FloatSetter interface
	if setter, ok := object.(FloatSetter); ok {
		if setter.SetFloat(path, floatValue) {
			return nil
		}
	}

	// Try to set the value using the PointerGetter interface
	if getter, ok := object.(PointerGetter); ok {
		if pointer, ok := getter.GetPointer(path); ok {
			if value, ok := pointer.(*float64); ok {
				*value = floatValue
				return nil
			}
		}
	}

	// Cannot set the value
	return derp.Internal(
		location, "Target Object must be a FloatSetter or PointerGetter", path, typeName(object),
	)
}

// setProperty_String writes a string value into the named property of the object.
func setProperty_String(object any, path string, value any) error {

	const location = "schema.setProperty_String"

	// Convert the value to a string
	stringValue := convert.String(value)

	// Try to set the value using the StringSetter interface
	if setter, ok := object.(StringSetter); ok {
		if setter.SetString(path, stringValue) {
			return nil
		}
	}

	// Try to set the value using the PointerGetter interface
	if getter, ok := object.(PointerGetter); ok {
		if pointer, ok := getter.GetPointer(path); ok {
			if value, ok := pointer.(*string); ok {
				*value = stringValue
				return nil
			}
		}
	}

	// Cannot set the value
	return derp.Internal(
		location, "Target Object must be a StringSetter or PointerGetter", path, typeName(object),
	)
}

// setByReflection assigns `value` to the target that `object` points to, which must be a
// non-nil pointer to a settable target.  `value` may be a T or a *T.
func setByReflection(object any, value any) error {

	// This writes a whole element back to its parent (an empty path) when the target is not a
	// ValueSetter, such as a struct field reached through PointerGetter.  A *T is dereferenced
	// first, so a validated *Content can be written into a Content field.

	const location = "schema.setByReflection"

	target := reflect.ValueOf(object)

	// The target must be a non-nil pointer we can write through.
	if target.Kind() != reflect.Pointer || target.IsNil() {
		return derp.Internal(
			location, "Target must be a non-nil pointer", typeName(object), typeName(value),
		)
	}

	target = target.Elem()

	if !target.CanSet() {
		return derp.Internal(location, "Target is not settable", typeName(object), typeName(value))
	}

	// Unwrap a pointer value (*T) down to its element (T) so it matches the target type.
	source := reflect.ValueOf(value)
	if source.Kind() == reflect.Pointer {

		if source.IsNil() {
			return derp.Internal(
				location, "Cannot set target from a nil pointer value",
				typeName(object), typeName(value),
			)
		}

		source = source.Elem()
	}

	// The (unwrapped) value must be assignable to the target.
	if !source.Type().AssignableTo(target.Type()) {
		return derp.Internal(location, "Value type is not assignable to target", target.Type().String(), source.Type().String())
	}

	target.Set(source)
	return nil
}
