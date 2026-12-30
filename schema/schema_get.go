package schema

import (
	"strings"

	"github.com/benpate/derp"
)

// Get retrieves a generic value from the object.  It never returns a schema default: a read past
// the end of a list returns the zero value of the path's element, and a missing value is an error.
func (schema Schema) Get(object any, path string) (any, error) {

	const location = "schema.Schema.Get"

	// RULE: Schema element cannot be nil
	if isNil(schema.Element) {
		return nil, derp.Internal(location, "Schema must not be nil")
	}

	// RULE: A path with an empty segment ("name.", ".name") names no field, as in Set and Remove
	if hasEmptySegment(path) {
		return nil, derp.BadRequest(location, "Invalid property", path)
	}

	return getPropertyRecursive(schema.Element, object, path)
}

// getPropertyRecursive walks the path one segment at a time, descending through the schema
// and the object together, and returns the value found at the end of the path.
func getPropertyRecursive(element Element, object any, path string) (any, error) {

	const location = "schema.getPropertyRecursive"

	// If the path is empty, then try to get the value of the entire object.
	if path == "" {
		return wholeValue(object), nil
	}

	// Split the path into head and tail
	head, tail, _ := strings.Cut(path, ".")

	// RULE: Reading past the end of a list returns the zero value, and never calls a getter,
	// because sliceof's GetPointer grows the list (and allocates) to reach an index
	if isListPastEnd(object, head) {
		return zeroValueAt(element, path)
	}

	// Get the property value from the object
	result, err := getProperty(element, object, head)

	if err != nil {
		return nil, derp.Wrap(err, location, "Getting property", typeName(object), head)
	}

	// If this is the end of the path, then return the result
	if tail == "" {
		return result, nil
	}

	// Otherwise, get the property definition for the intermediate result we have right now.
	subElement, ok := element.GetElement(head)

	if !ok {
		return nil, derp.BadRequest(location, "Invalid property", head)
	}

	// Continue digging until we exhaust the path.
	return getPropertyRecursive(subElement, result, tail)
}

// wholeValue returns the value of an entire object, through ValueGetter when it has one
func wholeValue(object any) any {

	if getter, ok := object.(ValueGetter); ok {
		return getter.GetValue()
	}

	return object
}

// getProperty retrieves a generic value from the object.
func getProperty(element Element, object any, name string) (any, error) {

	const location = "schema.getProperty"

	// Find the property definition for the first path segment
	subElement, ok := element.GetElement(name)

	if !ok {
		return nil, derp.BadRequest(location, "Invalid property", name)
	}

	return getPropertyAs(subElement, object, name)
}

// getPropertyAs reads the key from the object with the getter that the element's type calls for.
// The key is used as given, so a dot or an empty string is part of the key, not a path.
func getPropertyAs(subElement Element, object any, name string) (any, error) {

	const location = "schema.getPropertyAs"

	// RULE: A nil object, typed or not, has no properties, and its getters would panic
	if isNil(object) {
		return nil, derp.Internal(location, "Object must not be nil", name, typeName(object))
	}

	// A list or map held by value is read through a pointer to a copy
	object = readableObject(object)

	// Use the element type to find the correct property getter.  An element built as a pointer is
	// unwrapped so that the switch sees it.
	switch typed := unwrapElement(subElement).(type) {

	case Any, Array, Object:
		return getProperty_PointerOnly(object, name)

	case Boolean:
		return getProperty_Boolean(object, name)

	case Integer:

		if typed.BitSize == 64 {
			return getProperty_Integer64(object, name)
		}

		return getProperty_Integer32(object, name)

	case Number:
		return getProperty_Number(object, name)

	case String:
		return getProperty_String(object, name)
	}

	// Fall-through: the element is not one of the known schema types.
	return nil, derp.Internal(location, "Getting property", name, typeName(object))
}

// getProperty_PointerOnly retrieves a value from the object using only the PointerGetter interface.
func getProperty_PointerOnly(object any, name string) (any, error) {

	const location = "schema.getProperty_PointerOnly"

	// Try to make a PointerGetter
	getter, ok := object.(PointerGetter)
	if !ok {
		return nil, derp.Internal(location, "Object must be a PointerGetter", typeName(object))
	}

	// Use the PointerGetter to retrieve the value for this property
	result, ok := getter.GetPointer(name)

	if !ok {
		return nil, derp.Internal(location, "Getting pointer to property", name, typeName(object))
	}

	// A list's GetPointer returns a pointer to a copy of a scalar item, so return the item itself
	if _, isList := object.(ArrayGetter); isList {
		return scalarValue(result), nil
	}

	return result, nil
}

// getProperty_Boolean reads a named boolean property from the object.
func getProperty_Boolean(object any, name string) (any, error) {

	const location = "schema.getProperty_Boolean"

	// Track whether the object actually implements one of the required interfaces,
	// so that we can tell "object can't do booleans at all" apart from
	// "object does booleans, but not this property".
	satisfied := false

	// If this is a BoolGetter, then try to retrieve the value using that interface
	if getter, ok := object.(BoolGetter); ok {
		satisfied = true
		if result, ok := getter.GetBoolOK(name); ok {
			return result, nil
		}
	}

	// If this is a PointerGetter, then try to retrieve the value using that interface
	if getter, ok := object.(PointerGetter); ok {
		satisfied = true
		if pointer, ok := getter.GetPointer(name); ok {
			// RULE: A nil pointer holds no value to read
			if value, ok := pointer.(*bool); ok && value != nil {
				return *value, nil
			}
		}
	}

	// If the object DID satisfy an interface, then the property itself is the problem.
	if satisfied {
		return nil, derp.Internal(
			location, "Object does not support this boolean property", name, typeName(object),
		)
	}

	// Otherwise, the object doesn't implement the required interfaces at all.
	return nil, derp.Internal(
		location, "Object must be a BoolGetter or a PointerGetter", typeName(object),
	)
}

// getProperty_Integer32 retrieves an int value from the object.
func getProperty_Integer32(object any, name string) (any, error) {

	const location = "schema.getProperty_Integer32"

	// Track whether the object actually implements one of the required interfaces,
	// so that we can tell "object can't do integers at all" apart from
	// "object does integers, but not this property".
	satisfied := false

	// If this is an IntGetter, then try to retrieve the value using that interface
	if getter, ok := object.(IntGetter); ok {
		satisfied = true
		if result, ok := getter.GetIntOK(name); ok {
			return result, nil
		}
	}

	// If this is a PointerGetter, then try to retrieve the value using that interface
	if getter, ok := object.(PointerGetter); ok {
		satisfied = true
		if pointer, ok := getter.GetPointer(name); ok {
			// RULE: A nil pointer holds no value to read
			if value, ok := pointer.(*int); ok && value != nil {
				return *value, nil
			}
		}
	}

	// If the object DID satisfy an interface, then the property itself is the problem.
	if satisfied {
		return nil, derp.Internal(
			location, "Object does not support this integer property", name, typeName(object),
		)
	}

	// Otherwise, the object doesn't implement the required interfaces at all.
	return nil, derp.Internal(
		location, "Object must be an IntGetter or PointerGetter", typeName(object),
	)
}

// getProperty_Integer64 retrieves an int64 value from the object.
func getProperty_Integer64(object any, name string) (any, error) {

	const location = "schema.getProperty_Integer64"

	// Track whether the object actually implements one of the required interfaces,
	// so that we can tell "object can't do integers at all" apart from
	// "object does integers, but not this property".
	satisfied := false

	// If this is an Int64Getter, then try to retrieve the value using that interface
	if getter, ok := object.(Int64Getter); ok {
		satisfied = true
		if result, ok := getter.GetInt64OK(name); ok {
			return result, nil
		}
	}

	// If this is a PointerGetter, then try to retrieve the value using that interface
	if getter, ok := object.(PointerGetter); ok {
		satisfied = true
		if pointer, ok := getter.GetPointer(name); ok {
			// RULE: A nil pointer holds no value to read
			if value, ok := pointer.(*int64); ok && value != nil {
				return *value, nil
			}
		}
	}

	// If the object DID satisfy an interface, then the property itself is the problem.
	if satisfied {
		return nil, derp.Internal(
			location, "Object does not support this integer property", name, typeName(object),
		)
	}

	// Otherwise, the object doesn't implement the required interfaces at all.
	return nil, derp.Internal(
		location, "Object must be an Int64Getter or PointerGetter", typeName(object),
	)
}

// getProperty_Number retrieves a number value from the object.
func getProperty_Number(object any, name string) (any, error) {

	const location = "schema.getProperty_Number"

	// Track whether the object actually implements one of the required interfaces,
	// so that we can tell "object can't do numbers at all" apart from
	// "object does numbers, but not this property".
	satisfied := false

	// If this is a FloatGetter, then try to retrieve the value using that interface
	if getter, ok := object.(FloatGetter); ok {
		satisfied = true
		if result, ok := getter.GetFloatOK(name); ok {
			return result, nil
		}
	}

	// If this is a PointerGetter, then try to retrieve the value using that interface
	if getter, ok := object.(PointerGetter); ok {
		satisfied = true
		if pointer, ok := getter.GetPointer(name); ok {
			// RULE: A nil pointer holds no value to read
			if value, ok := pointer.(*float64); ok && value != nil {
				return *value, nil
			}
		}
	}

	// If the object DID satisfy an interface, then the property itself is the problem.
	if satisfied {
		return nil, derp.Internal(
			location, "Object does not support this number property", name, typeName(object),
		)
	}

	// Otherwise, the object doesn't implement the required interfaces at all.
	return nil, derp.Internal(
		location, "Object must be a FloatGetter or PointerGetter", typeName(object),
	)
}

// getProperty_String retrieves a string value from the object.
func getProperty_String(object any, name string) (any, error) {

	const location = "schema.getProperty_String"

	// Track whether the object actually implements one of the required interfaces,
	// so that we can tell "object can't do strings at all" apart from
	// "object does strings, but not this property".
	satisfied := false

	// If this is a StringGetter, then try to retrieve the value using that interface
	if getter, ok := object.(StringGetter); ok {
		satisfied = true
		if result, ok := getter.GetStringOK(name); ok {
			return result, nil
		}
	}

	// If this is a PointerGetter, then try to retrieve the value using that interface
	if getter, ok := object.(PointerGetter); ok {
		satisfied = true
		if pointer, ok := getter.GetPointer(name); ok {
			// RULE: A nil pointer holds no value to read
			if value, ok := pointer.(*string); ok && value != nil {
				return *value, nil
			}
		}
	}

	// If the object DID satisfy an interface, then the property itself is the problem.
	if satisfied {
		return nil, derp.Internal(
			location, "Object does not support this string property", name, typeName(object),
		)
	}

	// Otherwise, the object doesn't implement the required interfaces at all.
	return nil, derp.Internal(
		location, "Object must be a StringGetter or PointerGetter", typeName(object),
	)
}
