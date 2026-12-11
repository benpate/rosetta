package deep

import (
	"reflect"

	"github.com/benpate/derp"
)

// cloneReflected deep-copies a value by its kind, for the types that cloneValue does not list.
// It keeps the value's own type, and returns an error for a kind that it cannot copy.
func cloneReflected(value any, counter Counter) (any, error) {

	const location = "deep.cloneReflected"

	// Read the value's type and kind
	original := reflect.ValueOf(value)

	// Types that hold no map, slice, or pointer (such as a database's date and ID types)
	// were already copied when they were passed by value
	if isSimpleType(original.Type()) {
		return value, nil
	}

	// Containers are copied item by item
	switch original.Kind() {

	case reflect.Map:
		return cloneReflectedMap(original, counter)

	case reflect.Slice:
		return cloneReflectedSlice(original, counter)

	case reflect.Array:
		return cloneReflectedArray(original, counter)
	}

	// RULE: Every other pointer, struct, function, or channel is refused, because a copy
	// that still shared it would not be a deep copy
	return nil, derp.Internal(location, "Cannot deep copy unsupported data type", typeName(value))
}

// clonerType and removerType are the Cloner and Remover interfaces, as reflection names them
var (
	clonerType  = reflect.TypeFor[Cloner]()
	removerType = reflect.TypeFor[Remover]()
)

// isSimpleType returns TRUE for a type that holds no map, slice, pointer, or interface at any
// level: a boolean, number, or string, and an array or struct made only of simple types
func isSimpleType(valueType reflect.Type) bool {

	// RULE: A type that copies or searches itself is never skipped as simple, so that its
	// own method is called wherever it is held
	if valueType.Implements(clonerType) || valueType.Implements(removerType) {
		return false
	}

	// Booleans, numbers, and strings are simple, and so is anything made only of them
	switch valueType.Kind() {

	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Uintptr, reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return true

	case reflect.Array:
		return isSimpleType(valueType.Elem())

	case reflect.Struct:
		return hasSimpleFields(valueType)
	}

	// Maps, slices, pointers, interfaces, functions, and channels are not
	return false
}

// hasSimpleFields returns TRUE if every field of a struct type is a simple type
func hasSimpleFields(structType reflect.Type) bool {

	for index := range structType.NumField() {
		if !isSimpleType(structType.Field(index).Type) {
			return false
		}
	}

	// Nothing to hide
	return true
}

// cloneReflectedMap deep-copies a map of any type, keeping a nil map nil
func cloneReflectedMap(original reflect.Value, counter Counter) (any, error) {

	// A nil map stays nil
	if original.IsNil() {
		return original.Interface(), nil
	}

	// Make a new map of the same type and size
	result := reflect.MakeMapWithSize(original.Type(), original.Len())

	// Iterate over each item in the map
	for itemType, iterator := original.Type().Elem(), original.MapRange(); iterator.Next(); {

		duplicate, err := cloneReflectedItem(iterator.Value(), itemType, counter.Next())

		if err != nil {
			return nil, err
		}

		result.SetMapIndex(iterator.Key(), duplicate)
	}

	// Mapped out
	return result.Interface(), nil
}

// cloneReflectedSlice deep-copies a slice of any type, keeping a nil slice nil
func cloneReflectedSlice(original reflect.Value, counter Counter) (any, error) {

	// A nil slice stays nil
	if original.IsNil() {
		return original.Interface(), nil
	}

	// Make a new slice of the same type and length
	itemType := original.Type().Elem()
	result := reflect.MakeSlice(original.Type(), original.Len(), original.Len())

	// Simple items have nothing deeper to copy
	if isSimpleType(itemType) {
		reflect.Copy(result, original)
		return result.Interface(), nil
	}

	// Iterate over each item in the slice
	for index := range original.Len() {

		duplicate, err := cloneReflectedItem(original.Index(index), itemType, counter.Next())

		if err != nil {
			return nil, err
		}

		result.Index(index).Set(duplicate)
	}

	return result.Interface(), nil
}

// cloneReflectedArray deep-copies an array of any type
func cloneReflectedArray(original reflect.Value, counter Counter) (any, error) {

	// Make a new array of the same type. An array of simple items never arrives here,
	// because cloneReflected returns it first.
	itemType := original.Type().Elem()
	result := reflect.New(original.Type()).Elem()

	// Iterate over each item in the array
	for index := range original.Len() {

		duplicate, err := cloneReflectedItem(original.Index(index), itemType, counter.Next())

		if err != nil {
			return nil, err
		}

		result.Index(index).Set(duplicate)
	}

	return result.Interface(), nil
}

// cloneReflectedItem deep-copies one item of a container, as a value its container can hold
func cloneReflectedItem(
	item reflect.Value, itemType reflect.Type, counter Counter,
) (reflect.Value, error) {

	const location = "deep.cloneReflectedItem"

	// Deep-copy the item
	duplicate, err := cloneValue(item.Interface(), counter)

	if err != nil {
		return reflect.Value{}, err
	}

	// A nil copy (a JSON `null`) is stored as the container's zero value
	if duplicate == nil {
		return reflect.Zero(itemType), nil
	}

	// RULE: A Cloner can return any type, and storing the wrong one would panic
	result := reflect.ValueOf(duplicate)

	if !result.Type().AssignableTo(itemType) {
		message := "Duplicated value is wrong type"
		return reflect.Value{}, derp.Internal(location, message, typeName(duplicate))
	}

	// A perfect fit
	return result, nil
}
