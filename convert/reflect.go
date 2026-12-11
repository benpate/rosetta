package convert

import (
	"math"
	"reflect"
	"strconv"
)

// ReflectValue returns the reflect.Value of the given argument.
// If the argument is already a reflect.Value, then it is returned as-is.
func ReflectValue(value any) reflect.Value {

	if valueOf, ok := value.(reflect.Value); ok {
		return valueOf
	}

	return reflect.ValueOf(value)
}

// ReflectType returns the reflect.Type of the given argument.
// If the argument is already a reflect.Type, then it is returned as-is.
func ReflectType(value any) reflect.Type {

	if typeOf, ok := value.(reflect.Type); ok {
		return typeOf
	}

	return reflect.TypeOf(value)
}

// Interface returns the value of a reflect.Value, unwrapping one that holds another, or nil if it
// cannot be read. If the value is not a reflect.Value, then it is returned as-is.
func Interface(value any) any {

	// RULE: A reflect.Value that holds itself is unwrapped no more than maxDepth times
	for range maxDepth {

		valueOf, ok := value.(reflect.Value)

		// Otherwise, just return the value
		if !ok {
			return value
		}

		if valueOf.Kind() == reflect.Invalid {
			return nil
		}

		// RULE: A value read from an unexported struct field panics in Interface(), so it reads as nil
		if !valueOf.CanInterface() {
			return nil
		}

		value = valueOf.Interface()
	}

	return nil
}

// isNil returns TRUE if the value is nil or a nil pointer, which has no receiver
// for a getter interface to be called on.
func isNil(value any) bool {

	if value == nil {
		return true
	}

	if reflect.TypeOf(value).Kind() != reflect.Pointer {
		return false
	}

	return reflect.ValueOf(value).IsNil()
}

// isMissing returns TRUE if there is no value to convert: nil, a nil pointer, or a nullable
// value (such as a null.Int) that was never set
func isMissing(value any) bool {

	if isNil(value) {
		return true
	}

	if nuller, ok := value.(Nuller); ok {
		return nuller.IsNull()
	}

	return false
}

// BaseTypeOK attempts to convert a value into a base type (bool, int, float, string, slice, map).
// The boolean result value returns TRUE if successful.  FALSE otherwise
func BaseTypeOK(value any) (any, bool) {
	return baseTypeOk(ReflectValue(value), 0)
}

// baseTypeOk is BaseTypeOK for a value nested the given number of levels deep.
func baseTypeOk(reflectValue reflect.Value, depth int) (any, bool) {

	// RULE: A value nested past maxDepth has no base type, which also stops one that holds itself
	if depth > maxDepth {
		return nil, false
	}

	switch reflectValue.Kind() {

	// Unwrap a value held as `any`, which adds no level.  A nil one holds no base type.
	case reflect.Interface:

		if reflectValue.IsNil() {
			return nil, false
		}

		return baseTypeOk(reflectValue.Elem(), depth)

	// Unwrap a value behind a pointer, which is one level down.  A nil one holds no base type.
	case reflect.Pointer:

		if reflectValue.IsNil() {
			return nil, false
		}

		return baseTypeOk(reflectValue.Elem(), depth+1)

	case reflect.Bool:
		return reflectValue.Bool(), true

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		return int(reflectValue.Int()), true

	case reflect.Int64:
		return reflectValue.Int(), true

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:

		// RULE: A value too large for an int64 is refused, never wrapped to a negative number
		if reflectValue.Uint() > math.MaxInt64 {
			return nil, false
		}

		return baseUint(reflectValue), true

	case reflect.Float32:
		return float32(reflectValue.Float()), true

	case reflect.Float64:
		return reflectValue.Float(), true

	case reflect.String:
		return reflectValue.String(), true

	case reflect.Slice, reflect.Array:
		result := make([]any, reflectValue.Len())
		for i := 0; i < reflectValue.Len(); i++ {
			if value, ok := baseTypeOk(reflectValue.Index(i), depth+1); ok {
				result[i] = value
			} else {
				return nil, false
			}
		}
		return result, true

	case reflect.Map:
		result := make(map[string]any)
		for _, key := range reflectValue.MapKeys() {

			// Name the key by its value: reflect's own String() gives "<int Value>" for every int
			keyName, ok := mapKeyOk(key)

			if !ok {
				return nil, false
			}

			if _, exists := result[keyName]; exists {
				return nil, false
			}

			if value, ok := baseTypeOk(reflectValue.MapIndex(key), depth+1); ok {
				result[keyName] = value
			} else {
				return nil, false
			}
		}

		return result, true

	}

	// Fall through is failure
	return nil, false
}

// baseUint returns an unsigned value that fits an int64 as an int64 when its kind is uint64 or
// uintptr, and otherwise as an int when it fits one
func baseUint(value reflect.Value) any {

	unsigned := value.Uint()
	isWide := (value.Kind() == reflect.Uint64) || (value.Kind() == reflect.Uintptr)

	// A uint32 or uint does not fit a 32-bit int once it passes MaxInt32, so it widens instead
	if !isWide && (unsigned <= math.MaxInt) {
		return int(unsigned) // #nosec G115 -- guarded on this line: the value is at most MaxInt
	}

	return int64(unsigned) // #nosec G115 -- the only caller refuses a value above MaxInt64
}

// mapKeyOk names a map key of any type as a string, and returns TRUE if the name is exact.
func mapKeyOk(key reflect.Value) (string, bool) {

	// A key that converts cleanly, or presents itself as a string, uses that name
	if result, ok := StringOk(key, ""); ok {
		return result, true
	}

	// A named string, integer, or boolean type is read by its underlying kind
	switch key.Kind() {

	case reflect.String:
		return key.String(), true

	case reflect.Bool:
		return strconv.FormatBool(key.Bool()), true

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(key.Int(), 10), true

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(key.Uint(), 10), true
	}

	// Any other key keeps its inexact name, which may collide with another key
	return String(key), false
}
