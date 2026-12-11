package deep

import (
	"encoding/json"
	"time"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
)

// Remove deletes the named properties from every map within a value, changing it in place.
// A value that it cannot search, such as a function or a struct that holds a map, is an error.
func Remove(value any, propertyNames ...string) error {

	const location = "deep.Remove"

	// The names are not copied, because nothing keeps the Matcher once this call returns
	match := matchNames(propertyNames)

	// RULE: The error is wrapped here and nowhere deeper, so that its length does not
	// grow with the depth of the value
	if err := removeValue(value, match, newCounter()); err != nil {
		return derp.Wrap(err, location, "Unable to remove properties")
	}

	// Gone, baby, gone
	return nil
}

// RemoveFunc deletes every property that the Matcher selects from every map within a value,
// changing it in place. It returns the same errors as Remove, and one for a nil Matcher.
func RemoveFunc(value any, match Matcher) error {

	const location = "deep.RemoveFunc"

	// RULE: A nil Matcher is refused, because removing nothing would look like success
	if match == nil {
		return derp.Internal(location, "Matcher must not be nil")
	}

	// RULE: The error is wrapped here and nowhere deeper, so that its length does not
	// grow with the depth of the value
	if err := removeValue(value, match, newCounter()); err != nil {
		return derp.Wrap(err, location, "Unable to remove properties")
	}

	// Poof
	return nil
}

// RemoveWith continues a removal that is already under way. It is for a Remover, which
// passes counter.Next() for each value that it holds.
func RemoveWith(value any, counter Counter, match Matcher) error {

	const location = "deep.RemoveWith"

	// RULE: A nil Matcher is refused, because removing nothing would look like success
	if match == nil {
		return derp.Internal(location, "Matcher must not be nil")
	}

	// RULE: A Remover must pass on the Counter it was given, one level deeper
	if err := counter.validate(location); err != nil {
		return err
	}

	// The error is returned as it is, because Remove wraps it at the top of the walk
	return removeValue(value, match, counter)
}

// removeValue deletes the matching properties from a value at one level of nesting
func removeValue(value any, match Matcher, counter Counter) error {

	const location = "deep.removeValue"

	// RULE: A walk stops at the maximum depth, which also stops a value that contains itself
	if counter.Done() {
		return derp.Internal(location, "Max Depth Exceeded", "Check value for cycles")
	}

	// Simple types pass through (no properties to remove)
	switch value.(type) {

	case nil, bool, float32, float64, int, int8, int16, int32, int64, string, time.Time:
		return nil

	// RULE: Raw JSON is refused, because it is written out as an object that was never searched
	case json.RawMessage:
		return derp.Internal(location, "Cannot remove properties from raw JSON", typeName(value))
	}

	// Maps get cleansed of matching properties
	switch typed := value.(type) {

	case map[string]any:
		return recursiveRemoveFromMap(typed, match, counter)

	case map[string]mapof.Any:
		return recursiveRemoveFromMap(typed, match, counter)

	case map[string]bool:
		removeFromMap(typed, match)
		return nil

	case map[string]int:
		removeFromMap(typed, match)
		return nil

	case map[string]int8:
		removeFromMap(typed, match)
		return nil

	case map[string]int16:
		removeFromMap(typed, match)
		return nil

	case map[string]int32:
		removeFromMap(typed, match)
		return nil

	case map[string]int64:
		removeFromMap(typed, match)
		return nil

	case map[string]float32:
		removeFromMap(typed, match)
		return nil

	case map[string]float64:
		removeFromMap(typed, match)
		return nil

	case map[string]string:
		removeFromMap(typed, match)
		return nil

	case mapof.Any:
		return recursiveRemoveFromMap(typed, match, counter)

	case mapof.Float:
		removeFromMap(typed, match)
		return nil

	case mapof.Int:
		removeFromMap(typed, match)
		return nil

	case mapof.Int64:
		removeFromMap(typed, match)
		return nil

	case mapof.Bool:
		removeFromMap(typed, match)
		return nil

	case mapof.String:
		removeFromMap(typed, match)
		return nil
	}

	// Slices of simple types have no properties to remove
	switch value.(type) {

	case []bool, []byte, []float32, []float64, []int, []int8, []int16, []int32, []int64, []string,
		sliceof.Float, sliceof.Int, sliceof.String:
		return nil
	}

	// Slices of other values get each item scanned
	switch typed := value.(type) {

	case []any:
		return removeFromSlice(typed, match, counter)

	case sliceof.Any:
		return removeFromSlice(typed, match, counter)

	case []map[string]any:
		return removeFromSlice(typed, match, counter)

	case []map[string]string:
		return removeFromSlice(typed, match, counter)

	case []mapof.Any:
		return removeFromSlice(typed, match, counter)

	case sliceof.MapOfAny:
		return removeFromSlice(typed, match, counter)

	case sliceof.MapOfString:
		return removeFromSlice(typed, match, counter)

	case *sliceof.Any:
		return removeFromSlicePointer(typed, match, counter)
	}

	// Values that know how to remove their own properties
	if typed, isRemover := value.(Remover); isRemover {

		// RULE: A nil pointer leads to nothing, and has no receiver to call Remove() on
		if isNilPointer(value) {
			return nil
		}

		// RULE: The Remover is handed the Counter, so that a cycle which passes through it still ends
		return typed.DeepRemove(counter.issue(), match)
	}

	// Every other map, slice, and array is searched by reflection
	return removeReflected(value, match, counter)
}

// recursiveRemoveFromMap deletes the matching properties from a map, then from each value
// it holds
func recursiveRemoveFromMap[V any](value map[string]V, match Matcher, counter Counter) error {

	for key, property := range value {

		// Deleting a key while ranging over its map is safe in Go
		if match(key) {
			delete(value, key)
			continue
		}

		// Search the values that remain, one level deeper
		if err := removeValue(property, match, counter.Next()); err != nil {
			return err
		}
	}

	// Nothing left to lose
	return nil
}

// removeFromMap deletes the matching properties from a map whose values hold no other maps
func removeFromMap[V any](value map[string]V, match Matcher) {

	// Deleting a key while ranging over its map is safe in Go
	for key := range value {
		if match(key) {
			delete(value, key)
		}
	}
}

// removeFromSlice deletes the matching properties from every item in a slice
func removeFromSlice[T any](value []T, match Matcher, counter Counter) error {

	for index := range value {
		if err := removeValue(value[index], match, counter.Next()); err != nil {
			return err
		}
	}

	// Silence is golden
	return nil
}

// removeFromSlicePointer deletes the matching properties from the slice that a pointer leads to
func removeFromSlicePointer[S ~[]T, T any](value *S, match Matcher, counter Counter) error {

	// A nil pointer leads to nothing
	if value == nil {
		return nil
	}

	// Search the slice itself, at the pointer's own depth
	return removeFromSlice(*value, match, counter)
}
