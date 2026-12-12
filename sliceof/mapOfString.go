package sliceof

import (
	"iter"
	"math/rand/v2"
	"strconv"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/slice"
)

// MapOfString is a slice of mapof.String objects with typed accessors and schema-traversal support.
type MapOfString []mapof.String

// NewMapOfString returns a MapOfString slice containing the provided values (or an empty slice if none are given).
func NewMapOfString(values ...mapof.String) MapOfString {

	if len(values) == 0 {
		return make(MapOfString, 0)
	}

	return values
}

/******************************************
 * Slice Manipulations
 ******************************************/

// Length returns the number of elements in the slice
func (x MapOfString) Length() int {
	return len(x)
}

// IsLength returns TRUE if the slice contains exactly "length" elements
func (x MapOfString) IsLength(length int) bool {
	return len(x) == length
}

// IsZero returns TRUE if the slice contains no elements.
// This is an alias for IsEmpty, and implements the `Zeroer`
// interface used by many packages (including go/json)
func (x MapOfString) IsZero() bool {
	return len(x) == 0
}

// IsEmpty returns TRUE if the slice contains no elements
func (x MapOfString) IsEmpty() bool {
	return len(x) == 0
}

// NotEmpty returns TRUE if the slice contains at least one element
func (x MapOfString) NotEmpty() bool {
	return len(x) > 0
}

// First returns the first element in the slice, or an empty map if the slice is empty
func (x MapOfString) First() mapof.String {
	if len(x) > 0 {
		return x[0]
	}
	return mapof.NewString()
}

// FirstN returns the first "n" elements in the slice, or all elements if "n" is greater than the length of the slice.  A negative "n" returns an empty slice.
func (x MapOfString) FirstN(n int) MapOfString {

	// A negative count would panic the slice expression below
	if n < 0 {
		n = 0
	}

	if n > len(x) {
		n = len(x)
	}

	return x[:n]
}

// Last returns the last element in the slice, or an empty map if the slice is empty
func (x MapOfString) Last() mapof.String {
	if len(x) > 0 {
		return x[len(x)-1]
	}

	return mapof.NewString()
}

// Find returns the first element in the slice that satisfies the provided function.
func (x MapOfString) Find(fn func(mapof.String) bool) (mapof.String, bool) {
	return slice.Find(x, fn)
}

// Filter returns all elements in the slice that satisfies the provided function.
func (x MapOfString) Filter(fn func(mapof.String) bool) MapOfString {
	return slice.Filter(x, fn)
}

// At returns a bound-safe element from the slice.  If the index
// is out of bounds, then `At` returns the zero value for the element type
func (x MapOfString) At(index int) mapof.String {
	return slice.At(x, index)
}

// AtOK returns the element at the index and TRUE, or the zero value and FALSE if out of range.
func (x MapOfString) AtOK(index int) (mapof.String, bool) {
	return slice.AtOK(x, index)
}

// Reverse reverses the order of the elements in the slice in place, and returns it
func (x MapOfString) Reverse() MapOfString {
	for i, j := 0, len(x)-1; i < j; i, j = i+1, j-1 {
		x[i], x[j] = x[j], x[i]
	}

	return x
}

// Contains returns TRUE if the "match" function returns TRUE for any element in the slice
func (x MapOfString) Contains(match func(mapof.String) bool) bool {

	// RULE: A nil predicate matches nothing
	if match == nil {
		return false
	}

	for _, value := range x {
		if match(value) {
			return true
		}
	}

	return false
}

// Range returns an iterator that yields each value in this slice.
func (x MapOfString) Range() iter.Seq2[int, mapof.String] {
	return slice.Range(x)
}

// Append adds one or more elements to the end of the slice
func (x *MapOfString) Append(values ...mapof.String) {

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return
	}

	*x = append(*x, values...)
}

// Shuffle randomizes the order of the elements in the slice
func (x MapOfString) Shuffle() MapOfString {
	rand.Shuffle(len(x), func(i, j int) { // #nosec G404 -- shuffle order does not need to be cryptographically secure. NOSONAR
		x[i], x[j] = x[j], x[i]
	})
	return x
}

// Keys returns a slice of strings representing the indexes of this slice
func (x MapOfString) Keys() []string {
	keys := make([]string, len(x))

	for i := range x {
		keys[i] = strconv.Itoa(i)
	}

	return keys
}

/******************************************
 * Getter Interfaces
 ******************************************/

// GetAny returns the value for the key index, or nil if absent.
func (x MapOfString) GetAny(key string) any {
	result, _ := x.GetAnyOK(key)
	return result
}

// GetAnyOK returns the value for the key index and TRUE if present.
func (x MapOfString) GetAnyOK(key string) (any, bool) {
	if index, ok := sliceStringIndex(key, x.Length()); ok {
		return x[index], true
	}

	// RULE: "last" on an empty list, and "next" on any list, name no item, so they are nil
	if key == "last" {
		if value, ok := x.AtOK(x.Length() - 1); ok {
			return value, true
		}
	}

	return nil, false
}

// GetPointer returns a pointer to the element at the key index, growing the slice as needed (implements schema PointerGetter).
func (x *MapOfString) GetPointer(name string) (any, bool) {

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return nil, false
	}

	// Get a valid index for the slice
	if index, ok := sliceStringIndex(name); ok {
		growSlice(x, index)

		// Return result
		return &(*x)[index], true
	}

	switch name {

	case "last":
		return x.GetPointer(strconv.Itoa(x.Length() - 1))
	case "next":
		return x.GetPointer(strconv.Itoa(x.Length()))
	}

	// Failure!!
	return nil, false
}

/******************************************
 * Setter Interfaces
 ******************************************/

// SetIndex stores the value at the index, growing the slice to fit if necessary.
func (s *MapOfString) SetIndex(index int, value any) bool {

	// RULE: A nil receiver has no slice to change
	if s == nil {
		return false
	}

	// RULE: A negative index names no item
	if index < 0 {
		return false
	}

	mapValue := convert.MapOfString(value)

	growSlice(s, index)
	(*s)[index] = mapValue
	return true
}

// GetIndex returns the value at the specified index, and a boolean indicating success
func (x MapOfString) GetIndex(index int) (any, bool) {
	return slice.AtOK(x, index)
}

// SetValue replaces the entire slice with the provided value, if it can be converted.
func (s *MapOfString) SetValue(value any) error {

	const location = "sliceof.MapOfString.SetValue"

	// RULE: A nil receiver has no slice to change
	if s == nil {
		return derp.Internal(location, "Receiver must not be nil")
	}

	if typed, ok := value.(MapOfString); ok {
		*s = typed
		return nil
	}

	return derp.BadRequest(location, "Unable to convert value to Map", typeName(value))
}

// Remove deletes the element identified by the key index.
func (x *MapOfString) Remove(key string) bool {

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return false
	}

	if index, ok := sliceStringIndex(key, x.Length()); ok {
		*x = append((*x)[:index], (*x)[index+1:]...)
		return true
	}

	return false
}

// RemoveAt deletes the element at the given index.
func (x *MapOfString) RemoveAt(index int) bool {

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return false
	}

	if index, ok := sliceIndex(index, x.Length()); ok {
		*x = append((*x)[:index], (*x)[index+1:]...)
		return true
	}

	return false
}
