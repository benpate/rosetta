package convert

import (
	"reflect"
)

// MapOfInt attempts to convert the generic value into a map[string]int
func MapOfInt(value any) map[string]int {
	if result, _ := MapOfIntOk(value); result != nil {
		return result
	}

	return make(map[string]int)
}

// MapOfIntOk attempts to convert the generic value into a map[string]int
// The boolean result value returns TRUE if successful.  FALSE otherwise
func MapOfIntOk(value any) (map[string]int, bool) {

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return make(map[string]int), false
	}

	switch typed := value.(type) {

	case map[string]int:
		return typed, true

	case map[string]int8:
		result := make(map[string]int, len(typed))
		for key, value := range typed {
			result[key] = int(value)
		}
		return result, true

	case map[string]int16:
		result := make(map[string]int, len(typed))
		for key, value := range typed {
			result[key] = int(value)
		}
		return result, true

	case map[string]int32:
		result := make(map[string]int, len(typed))
		for key, value := range typed {
			result[key] = int(value)
		}
		return result, true

	case map[string]int64:
		// int64 -> int narrows on 32-bit platforms; route through Int so large values clamp instead of truncating.
		result := make(map[string]int, len(typed))
		for key, value := range typed {
			result[key] = Int(value)
		}
		return result, true

	case map[string]any:
		result := make(map[string]int, len(typed))
		for key, value := range typed {
			result[key] = Int(value)
		}
		return result, false

	case map[string]string:
		result := make(map[string]int, len(typed))
		for key, value := range typed {
			result[key] = Int(value)
		}
		return result, false

	case reflect.Value:
		return MapOfIntOk(Interface(typed))

	case MapOfAnyGetter:
		return MapOfIntOk(typed.MapOfAny())
	}

	// Last chance, try reflection
	if valueOf := reflect.ValueOf(value); valueOf.Type().Kind() == reflect.Map {

		result := make(map[string]int)

		for _, reflectKey := range valueOf.MapKeys() {
			key := String(reflectKey)
			value := Int(valueOf.MapIndex(reflectKey).Interface())
			result[key] = value
		}

		return result, true
	}

	// Fall through means conversion failed
	return make(map[string]int), false
}
