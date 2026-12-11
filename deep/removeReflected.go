package deep

import (
	"reflect"
	"strings"

	"github.com/benpate/derp"
)

// removeReflected deletes the matching properties from a value by its kind, for the types that
// Remove does not list. It returns an error for a kind that it cannot search.
func removeReflected(value any, match Matcher, counter Counter) error {

	const location = "deep.removeReflected"

	// Read the value's type and kind
	target := reflect.ValueOf(value)

	// Types that hold no map, slice, or pointer (such as a database's date and ID types)
	// have no properties to delete, unless a struct field is written out under a matching name
	if isSimpleType(target.Type()) {
		return refuseMatchingField(target.Type(), match)
	}

	// Containers are searched item by item
	switch target.Kind() {

	case reflect.Map:
		return removeReflectedMap(target, match, counter)

	case reflect.Slice, reflect.Array:
		return removeReflectedList(target, match, counter)
	}

	// RULE: Every other pointer, struct, function, or channel is refused, because a
	// property hidden inside one would be left in place without any warning
	message := "Cannot remove properties from unsupported data type"
	return derp.Internal(location, message, typeName(value))
}

// refuseMatchingField returns an error for a simple type that holds a struct field the Matcher
// selects, because a field cannot be deleted and would be written out with its value
func refuseMatchingField(simpleType reflect.Type, match Matcher) error {

	const location = "deep.refuseMatchingField"

	if hasMatchingField(simpleType, match) {
		message := "Cannot remove a property that is a struct field"
		return derp.Internal(location, message, simpleType.String())
	}

	// Nothing to see here
	return nil
}

// removeReflectedMap deletes the matching properties from a map of any type, then from each
// value it holds
func removeReflectedMap(
	target reflect.Value, match Matcher, counter Counter,
) error {

	for iterator := target.MapRange(); iterator.Next(); {

		// Deleting a key while ranging over its map is safe, as it is in a `for range`
		if key := iterator.Key(); isMatchingKey(key, match) {
			target.SetMapIndex(key, reflect.Value{})
			continue
		}

		// Search the values that remain, one level deeper
		child := iterator.Value().Interface()

		if err := removeValue(child, match, counter.Next()); err != nil {
			return err
		}
	}

	// Off the map
	return nil
}

// removeReflectedList deletes the matching properties from every item in a slice or an array
func removeReflectedList(
	target reflect.Value, match Matcher, counter Counter,
) error {

	// Simple items have no properties to delete, unless a struct field has a matching name
	if itemType := target.Type().Elem(); isSimpleType(itemType) {
		return refuseMatchingField(itemType, match)
	}

	// Search each item, one level deeper
	for index := range target.Len() {
		child := target.Index(index).Interface()

		if err := removeValue(child, match, counter.Next()); err != nil {
			return err
		}
	}

	// Checked it twice
	return nil
}

// hasMatchingField returns TRUE if a simple type holds an exported struct field, at any depth,
// whose Go name or JSON or BSON name the Matcher selects
func hasMatchingField(simpleType reflect.Type, match Matcher) bool {

	switch simpleType.Kind() {

	case reflect.Array:
		return hasMatchingField(simpleType.Elem(), match)

	case reflect.Struct:

		for index := range simpleType.NumField() {

			field := simpleType.Field(index)

			// An unexported field is never written out
			if !field.IsExported() {
				continue
			}

			if isMatchingField(field, match) || hasMatchingField(field.Type, match) {
				return true
			}
		}
	}

	// Booleans, numbers, and strings have no fields
	return false
}

// isMatchingKey returns TRUE if a map key is a string that the Matcher selects
func isMatchingKey(key reflect.Value, match Matcher) bool {

	// A key in a map[any]any is read as the value it holds
	if key.Kind() == reflect.Interface {
		key = key.Elem()
	}

	// Only a string can be a property name
	if key.Kind() != reflect.String {
		return false
	}

	return match(key.String())
}

// isMatchingField returns TRUE if the Matcher selects any name a struct field is written under:
// its Go name, that name in lowercase (the BSON default), or the name in its json or bson tag
func isMatchingField(field reflect.StructField, match Matcher) bool {

	if match(field.Name) || match(strings.ToLower(field.Name)) {
		return true
	}

	for _, key := range []string{"json", "bson"} {

		// The name is the part of the tag before its first comma
		name, _, _ := strings.Cut(field.Tag.Get(key), ",")

		if (name != "") && (name != "-") && match(name) {
			return true
		}
	}

	return false
}
