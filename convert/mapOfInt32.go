package convert

import (
	"reflect"
)

// MapOfInt32 attempts to convert the generic value into a map[string]int32
func MapOfInt32(value any) map[string]int32 {
	if result, _ := MapOfInt32Ok(value); result != nil {
		return result
	}

	return make(map[string]int32)
}

// MapOfInt32Ok attempts to convert the generic value into a map[string]int32
// The boolean result value returns TRUE if successful.  FALSE otherwise
func MapOfInt32Ok(value any) (map[string]int32, bool) {

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return make(map[string]int32), false
	}

	switch typed := value.(type) {

	case map[string]int:
		// int is 64-bit on most platforms; route through Int32 so large values clamp instead of truncating.
		result := make(map[string]int32, len(typed))
		for key, value := range typed {
			result[key] = Int32(value)
		}
		return result, true

	case map[string]int8:
		result := make(map[string]int32, len(typed))
		for key, value := range typed {
			result[key] = int32(value)
		}
		return result, true

	case map[string]int16:
		result := make(map[string]int32, len(typed))
		for key, value := range typed {
			result[key] = int32(value)
		}
		return result, true

	case map[string]int32:
		return typed, true

	case map[string]int64:
		result := make(map[string]int32, len(typed))
		for key, value := range typed {
			result[key] = Int32(value)
		}
		return result, true

	case map[string]any:
		result := make(map[string]int32, len(typed))
		for key, value := range typed {
			result[key] = Int32(value)
		}
		return result, false

	case map[string]string:
		result := make(map[string]int32, len(typed))
		for key, value := range typed {
			result[key] = Int32(value)
		}
		return result, false

	case reflect.Value:
		return MapOfInt32Ok(Interface(typed))

	case MapOfAnyGetter:
		return MapOfInt32Ok(typed.MapOfAny())
	}

	// Last chance, try reflection
	if valueOf := reflect.ValueOf(value); valueOf.Type().Kind() == reflect.Map {

		result := make(map[string]int32)

		for _, reflectKey := range valueOf.MapKeys() {
			key := String(reflectKey)
			value := Int32(valueOf.MapIndex(reflectKey).Interface())
			result[key] = value
		}

		return result, true
	}

	// Fall through means conversion failed
	return make(map[string]int32), false
}
