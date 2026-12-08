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
// The boolean is TRUE only when every key and value converted without loss.
func MapOfInt32Ok(value any) (map[string]int32, bool) {

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return make(map[string]int32), false
	}

	switch typed := value.(type) {

	case map[string]int:
		// int is 64-bit on most platforms; route through Int32 so large values clamp instead of truncating.
		return mapOfInt32From(typed)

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
		return mapOfInt32From(typed)

	case map[string]any:
		return mapOfInt32From(typed)

	case map[string]string:
		return mapOfInt32From(typed)

	case reflect.Value:
		return MapOfInt32Ok(Interface(typed))

	case MapOfAnyGetter:
		return MapOfInt32Ok(typed.MapOfAny())
	}

	// Last chance, try reflection
	if valueOf := reflect.ValueOf(value); valueOf.Type().Kind() == reflect.Map {

		result := make(map[string]int32, valueOf.Len())
		allOk := true

		for _, reflectKey := range valueOf.MapKeys() {
			key, keyOk := mapKeyOk(reflectKey)
			_, exists := result[key]
			item, ok := Int32Ok(valueOf.MapIndex(reflectKey).Interface(), 0)
			result[key] = item
			allOk = allOk && ok && keyOk && !exists
		}

		return result, allOk
	}

	// Fall through means conversion failed
	return make(map[string]int32), false
}

// mapOfInt32From converts every value in a map, and returns TRUE only if every one converted without loss.
func mapOfInt32From[V any](values map[string]V) (map[string]int32, bool) {

	result := make(map[string]int32, len(values))
	allOk := true

	for key, value := range values {
		item, ok := Int32Ok(value, 0)
		result[key] = item
		allOk = allOk && ok
	}

	return result, allOk
}
