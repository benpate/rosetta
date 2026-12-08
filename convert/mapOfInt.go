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
// The boolean is TRUE only when every key and value converted without loss.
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
		return mapOfIntFrom(typed)

	case map[string]any:
		return mapOfIntFrom(typed)

	case map[string]string:
		return mapOfIntFrom(typed)

	case reflect.Value:
		return MapOfIntOk(Interface(typed))

	case MapOfAnyGetter:
		return MapOfIntOk(typed.MapOfAny())
	}

	// Last chance, try reflection
	if valueOf := reflect.ValueOf(value); valueOf.Type().Kind() == reflect.Map {

		result := make(map[string]int, valueOf.Len())
		allOk := true

		for _, reflectKey := range valueOf.MapKeys() {
			key, keyOk := mapKeyOk(reflectKey)
			_, exists := result[key]
			item, ok := IntOk(valueOf.MapIndex(reflectKey).Interface(), 0)
			result[key] = item
			allOk = allOk && ok && keyOk && !exists
		}

		return result, allOk
	}

	// Fall through means conversion failed
	return make(map[string]int), false
}

// mapOfIntFrom converts every value in a map, and returns TRUE only if every one converted without loss.
func mapOfIntFrom[V any](values map[string]V) (map[string]int, bool) {

	result := make(map[string]int, len(values))
	allOk := true

	for key, value := range values {
		item, ok := IntOk(value, 0)
		result[key] = item
		allOk = allOk && ok
	}

	return result, allOk
}
