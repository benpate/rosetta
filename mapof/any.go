package mapof

import (
	"reflect"
	"time"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/maps"
)

// Any is a map of string keys to arbitrary values with typed, coercing accessors.
type Any map[string]any

// NewAny returns a new, initialized Any map.
func NewAny() Any {
	return make(Any)
}

/******************************************
 * Map Manipulations
 ******************************************/

// Length returns the number of elements in the map
func (x Any) Length() int {
	return len(x)
}

// Keys returns the map's keys in sorted order.
func (x Any) Keys() []string {
	return maps.KeysSorted(x)
}

// IsMap returns TRUE, declaring this type a map for schema traversal. Implements schema.MapTyper.
func (x Any) IsMap() bool {
	return true
}

// Equal returns TRUE if this map deeply equals the provided map.
func (x Any) Equal(value map[string]any) bool {

	// RULE: A map with no entries equals a nil map, as it does for every other mapof type
	if (len(x) == 0) && (len(value) == 0) {
		return true
	}

	return reflect.DeepEqual(x, Any(value))
}

// NotEqual returns TRUE if this map does not deeply equal the provided map.
func (x Any) NotEqual(value map[string]any) bool {
	return !x.Equal(value)
}

// IsEmpty returns TRUE if the map contains no elements.
func (x Any) IsEmpty() bool {
	return len(x) == 0
}

// NotEmpty returns TRUE if the map contains one or more elements.
func (x Any) NotEmpty() bool {
	return len(x) > 0
}

/******************************************
 * Getter Interfaces
 ******************************************/

// GetAny returns the raw value for the key, or nil if the key is not present.
func (x Any) GetAny(key string) any {
	result, _ := x.GetAnyOK(key)
	return result
}

// GetAnyOK returns the raw value for the key and TRUE if it is present, or (nil, false) if not.
func (x Any) GetAnyOK(key string) (any, bool) {
	if value, ok := x[key]; ok {
		return value, true
	}
	return nil, false

}

// GetBool returns the value for the key coerced to bool, or FALSE if absent or not coercible.
func (x Any) GetBool(key string) bool {
	result, _ := x.GetBoolOK(key)
	return result
}

// GetBoolOK returns the key's value as a bool, and TRUE if it was present and converted losslessly.
func (x Any) GetBoolOK(key string) (value bool, ok bool) {
	if value, ok := x[key]; ok {
		return convert.BoolOk(value, false)
	}
	return false, false
}

// GetFloat returns the value for the key coerced to float64, or 0 if absent or not coercible.
func (x Any) GetFloat(key string) float64 {
	result, _ := x.GetFloatOK(key)
	return result
}

// GetFloatOK returns the key's value as a float64, and TRUE if present and converted losslessly.
func (x Any) GetFloatOK(key string) (value float64, ok bool) {
	if value, ok := x[key]; ok {
		return convert.FloatOk(value, 0)
	}
	return 0, false
}

// GetInt returns the value for the key coerced to int, or 0 if absent or not coercible.
func (x Any) GetInt(key string) int {
	result, _ := x.GetIntOK(key)
	return result
}

// GetIntOK returns the key's value as an int, and TRUE if it was present and converted losslessly.
func (x Any) GetIntOK(key string) (value int, ok bool) {
	if value, ok := x[key]; ok {
		return convert.IntOk(value, 0)
	}
	return 0, false
}

// GetInt64 returns the value for the key coerced to int64, or 0 if absent or not coercible.
func (x Any) GetInt64(key string) int64 {
	result, _ := x.GetInt64OK(key)
	return result
}

// GetInt64OK returns the key's value as an int64, and TRUE if present and converted losslessly.
func (x Any) GetInt64OK(key string) (value int64, ok bool) {
	if value, ok := x[key]; ok {
		return convert.Int64Ok(value, 0)
	}
	return 0, false
}

// GetString returns the value for the key coerced to string, or "" if absent or not coercible.
func (x Any) GetString(key string) string {
	result, _ := x.GetStringOK(key)
	return result
}

// GetStringOK returns the key's value as a string, and TRUE if present and converted losslessly.
func (x Any) GetStringOK(key string) (value string, ok bool) {
	if value, ok := x[key]; ok {
		return convert.StringOk(value, "")
	}
	return "", false
}

// GetTime returns the value for the key coerced to time.Time, or the zero time if absent or not coercible.
func (x Any) GetTime(key string) time.Time {
	result, _ := x.GetTimeOK(key)
	return result
}

// GetTimeOK returns the value for the key coerced to time.Time, with TRUE if it was present and coercible.
func (x Any) GetTimeOK(key string) (value time.Time, ok bool) {
	if value, ok := x[key]; ok {
		return convert.TimeOk(value, time.Time{})
	}
	return time.Time{}, false
}

/****************************************
 * Setter Interfaces
 ****************************************/

// SetAny stores a non-zero value at the key (deleting the key when the value is zero to keep the map sparse).
func (x *Any) SetAny(key string, value any) bool {

	// RULE: A nil receiver has no map to change
	if x == nil {
		return false
	}

	x.makeNotNil()
	if compare.IsZero(value) {
		delete(*x, key)
	} else {
		(*x)[key] = value
	}
	return true
}

// SetBool stores a bool value at the key.
func (x *Any) SetBool(key string, value bool) bool {

	// RULE: A nil receiver has no map to change
	if x == nil {
		return false
	}

	x.makeNotNil()
	(*x)[key] = value
	return true
}

// SetFloat stores a non-zero float64 at the key (deleting the key when the value is zero).
func (x *Any) SetFloat(key string, value float64) bool {

	// RULE: A nil receiver has no map to change
	if x == nil {
		return false
	}

	x.makeNotNil()
	if value == 0 {
		delete(*x, key)
	} else {
		(*x)[key] = value
	}
	return true
}

// SetInt stores a non-zero int at the key (deleting the key when the value is zero).
func (x *Any) SetInt(key string, value int) bool {

	// RULE: A nil receiver has no map to change
	if x == nil {
		return false
	}

	x.makeNotNil()
	if value == 0 {
		delete(*x, key)
	} else {
		(*x)[key] = value
	}
	return true
}

// SetInt64 stores a non-zero int64 at the key (deleting the key when the value is zero).
func (x *Any) SetInt64(key string, value int64) bool {

	// RULE: A nil receiver has no map to change
	if x == nil {
		return false
	}

	x.makeNotNil()
	if value == 0 {
		delete(*x, key)
	} else {
		(*x)[key] = value
	}
	return true
}

// SetString stores a non-empty string at the key (deleting the key when the value is empty).
func (x *Any) SetString(key string, value string) bool {

	// RULE: A nil receiver has no map to change
	if x == nil {
		return false
	}

	x.makeNotNil()
	if value == "" {
		delete(*x, key)
	} else {
		(*x)[key] = value
	}
	return true
}

// SetValue replaces the entire map with the provided value, if it can be converted to a mapof.Any.
func (x *Any) SetValue(value any) error {

	const location = "mapof.Any.SetValue"

	// RULE: A nil receiver has no map to change
	if x == nil {
		return derp.Internal(location, "Receiver must not be nil")
	}

	if mapOfAny, ok := MapOfAny(value); ok {
		*x = mapOfAny
		return nil
	}

	return derp.Internal(location, "Cannot convert value to mapof.Any", typeName(value))
}

// makeNotNil allocates the backing map if the receiver currently points to a nil map.
func (x *Any) makeNotNil() {
	if *x == nil {
		*x = make(Any)
	}
}

/****************************************
 * Tree Traversal
 ****************************************/

// GetPointer returns the raw value for the key (implements the schema PointerGetter interface).
func (x Any) GetPointer(key string) (any, bool) {
	result, ok := x[key]
	return result, ok
}

// SetKey stores the value under the key exactly as given, including a zero value (implements
// the schema KeySetter interface).
func (x *Any) SetKey(key string, value any) error {

	const location = "mapof.Any.SetKey"

	// RULE: A nil receiver has no map to change
	if x == nil {
		return derp.Internal(location, "Receiver must not be nil")
	}

	x.makeNotNil()
	(*x)[key] = value
	return nil
}

// Remove deletes the key from the map.
func (x *Any) Remove(key string) bool {

	// RULE: A nil receiver has no map to change
	if x == nil {
		return false
	}

	x.makeNotNil()
	delete(*x, key)
	return true
}

/******************************************
 * Other Getter Interfaces
 ******************************************/

// IsZeroValue returns TRUE if the named property is absent or holds a zero value.
func (m Any) IsZeroValue(name string) bool {
	return compare.IsZero(m[name])
}

// GetSliceOfAny returns a named property as a slice of any values
func (m Any) GetSliceOfAny(name string) []any {
	return convert.SliceOfAny(m[name])
}

// GetSliceOfString returns a named property as a slice of strings
func (m Any) GetSliceOfString(name string) []string {
	return convert.SliceOfString(m[name])
}

// GetSliceOfInt returns a named property as a slice of int values
func (m Any) GetSliceOfInt(name string) []int {
	return convert.SliceOfInt(m[name])
}

// GetSliceOfFloat returns a named property as a slice of float64 values
func (m Any) GetSliceOfFloat(name string) []float64 {
	return convert.SliceOfFloat(m[name])
}

// GetMap returns a named property as a mapof.Any, as GetMapOfAny does.
func (m Any) GetMap(name string) Any {
	return m.GetMapOfAny(name)
}

// GetMapOfAny returns a named property as a mapof.Any, or an empty map if it is not a map.
// A stored mapof.Any or map[string]any is returned shared; any other map is returned as a copy.
func (m Any) GetMapOfAny(name string) Any {

	// A stored nil map reads as an empty map, so a caller can write into the result
	if value, ok := singleMap(m[name]); ok && (value != nil) {
		return value
	}

	return NewAny()
}

// GetMapOfString returns a named property as a mapof.String, converting each value to a string.
// A stored mapof.String or map[string]string is returned shared; any other map is returned as a copy.
func (m Any) GetMapOfString(name string) String {

	switch typed := m[name].(type) {

	case String:
		if typed != nil {
			return typed
		}

	case map[string]string:
		if typed != nil {
			return String(typed)
		}
	}

	if value, ok := singleMap(m[name]); ok {
		return String(convert.MapOfString(map[string]any(value)))
	}

	return NewString()
}

// GetSliceOfMap returns a named property as a slice of mapof.Any objects.
// A single map of any type is a list of one.
func (m Any) GetSliceOfMap(name string) []Any {

	value := m[name]

	if value == nil {
		return make([]Any, 0)
	}

	// A single object is a list of one
	if single, ok := singleMap(value); ok {
		return []Any{single}
	}

	switch typed := value.(type) {

	case []Any:
		return typed

	case *[]Any:

		// NILCHECK: a nil pointer holds no list
		if typed == nil {
			return make([]Any, 0)
		}

		return *typed
	}

	// Re-cast the value in a slice of Any objects
	mapOfAny := convert.SliceOfMap(value)
	result := make([]Any, len(mapOfAny))

	for index := range mapOfAny {
		result[index] = Any(mapOfAny[index])
	}

	return result
}

// GetSliceOfPlainMap returns a named property as a slice of plain map[string]any objects.
// A single map of any type is a list of one.
func (m Any) GetSliceOfPlainMap(name string) []map[string]any {

	value := m[name]

	// A single object is a list of one
	if single, ok := singleMap(value); ok {
		return []map[string]any{single}
	}

	switch typed := value.(type) {

	case []Any:
		result := make([]map[string]any, len(typed))
		for index, value := range typed {
			result[index] = map[string]any(value)
		}
		return result

	case []map[string]any:
		return typed
	}

	return convert.SliceOfMap(value)
}

// singleMap reads a value that is one map, of any map type, as a mapof.Any.
// A mapof.Any or map[string]any is returned shared; any other map is returned as a copy.
func singleMap(value any) (Any, bool) {

	// NILCHECK: a missing key holds no map
	if value == nil {
		return nil, false
	}

	switch typed := value.(type) {

	case Any:
		return typed, true

	case map[string]any:
		return Any(typed), true
	}

	// The typed maps of this package, and pointers to them
	if result, ok := MapOfAny(value); ok {
		return result, true
	}

	// Every other map type
	if result, ok := convert.MapOfAnyOk(value); ok {
		return Any(result), true
	}

	return nil, false
}

// MapOfAny implements the convert.MapOfAnyGetter interface.
// It returns this value as a map[string]any
func (m Any) MapOfAny() map[string]any {
	return m
}

// MapOfString returns this value as a map[string]string, converting each value to a string
func (m Any) MapOfString() map[string]string {
	return convert.MapOfString(m.MapOfAny())
}
