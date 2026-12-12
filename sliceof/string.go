package sliceof

import (
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/slice"
)

// String is a slice of string values with typed accessors and schema-traversal support.
type String []string

// NewString returns a String slice containing the provided values (or an empty slice if none are given).
func NewString(values ...string) String {
	if len(values) == 0 {
		return make(String, 0)
	}
	return values
}

/****************************************
 * Slice Manipulations
 ****************************************/

// Length returns the number of elements in the slice
func (x String) Length() int {
	return len(x)
}

// Clone returns a copy of this slice that shares no memory with the original.  A nil slice stays nil.
func (x String) Clone() String {
	return slices.Clone(x)
}

// IsLength returns TRUE if the slice contains exactly "length" elements
func (x String) IsLength(length int) bool {
	return len(x) == length
}

// IsZero returns TRUE if the slice contains no elements.
// This is an alias for IsEmpty, and implements the `Zeroer`
// interface used by many packages (including go/json)
func (x String) IsZero() bool {
	return len(x) == 0
}

// IsEmpty returns TRUE if the slice contains no elements
func (x String) IsEmpty() bool {
	return len(x) == 0
}

// NotEmpty returns TRUE if the slice contains at least one element
func (x String) NotEmpty() bool {
	return len(x) > 0
}

// First returns the first element in the slice, or "" if the slice is empty
func (x String) First() string {
	if len(x) > 0 {
		return x[0]
	}
	return ""
}

// FirstN returns the first "n" elements in the slice, or all elements if "n" is greater than the length of the slice.  A negative "n" returns an empty slice.
func (x String) FirstN(n int) String {

	// A negative count would panic the slice expression below
	if n < 0 {
		n = 0
	}

	if n > len(x) {
		n = len(x)
	}

	return x[:n]
}

// Last returns the last element in the slice, or "" if the slice is empty
func (x String) Last() string {
	if len(x) > 0 {
		return x[len(x)-1]
	}
	return ""
}

// Find returns the first element in the slice that satisfies the provided function.
func (x String) Find(fn func(string) bool) (string, bool) {
	return slice.Find(x, fn)
}

// At returns a bound-safe element from the slice.  If the index
// is out of bounds, then `At` returns the zero value for the element type
func (x String) At(index int) string {
	return slice.At(x, index)
}

// Reverse modifies the slice with the elements in reverse order
func (x String) Reverse() String {
	for i, j := 0, len(x)-1; i < j; i, j = i+1, j-1 {
		x[i], x[j] = x[j], x[i]
	}

	return x
}

// Range returns an iterator that yields each value in this slice.
func (x String) Range() iter.Seq2[int, string] {
	return slice.Range(x)
}

// ContainsInterface returns TRUE if the provided generic value is contained in the slice.
func (x String) ContainsInterface(value any) bool {

	// Convert the value to a string
	if value, ok := convert.StringOk(value, ""); ok {
		return slice.Contains(x, value)
	}

	// If we can't convert the value to a string, then it is not contained in the slice
	return false
}

// Contains returns TRUE if the slice contains the specified value
func (x String) Contains(value string) bool {
	return slice.Contains(x, value)
}

// NotContains returns TRUE if the slice does not contain the provided value.
func (x String) NotContains(value string) bool {
	return !slice.Contains(x, value)
}

// ContainsAny returns TRUE if the slice contains any of the specified values
func (x String) ContainsAny(values ...string) bool {
	return slice.ContainsAny(x, values...)
}

// ContainsAll returns TRUE if the slice contains all of the specified values
func (x String) ContainsAll(values ...string) bool {
	return slice.ContainsAll(x, values...)
}

// Equal returns TRUE if the slice contains exactly the same elements as the "value" slice
func (x String) Equal(value []string) bool {
	return slice.Equal(x, value)
}

// NotEqual returns TRUE if the slice DOES NOT contain exactly the same elements as the "value" slice
func (x String) NotEqual(value []string) bool {
	return !slice.Equal(x, value)
}

// Join concatenates all elements of the slice into a single string, separated by the specified delimiter
func (x String) Join(delimiter string) string {
	return strings.Join(x, delimiter)
}

// Append adds one or more elements to the end of the slice
func (x *String) Append(values ...string) {

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return
	}

	*x = append(*x, values...)
}

// Shuffle randomizes the order of the elements in the slice
func (x String) Shuffle() String {
	return slice.Shuffle(x)
}

// Keys returns a slice of strings representing the indexes of this slice
func (x String) Keys() []string {
	keys := make([]string, len(x))

	for i := range x {
		keys[i] = strconv.Itoa(i)
	}

	return keys
}

/****************************************
 * Getter Interfaces/Setters
 ****************************************/

// GetAny returns the value at the specified key as an "any" type
func (x String) GetAny(key string) any {
	result, _ := x.GetStringOK(key)
	return result
}

// GetAnyOK returns the value at the specified key as an "any" type, along with a boolean indicating success
func (x String) GetAnyOK(key string) (any, bool) {
	return x.GetStringOK(key)
}

// GetString returns the string value at the specified key
func (x String) GetString(key string) string {
	result, _ := x.GetStringOK(key)
	return result
}

// GetStringOK returns the string value at the specified key, along with a boolean indicating success
func (x String) GetStringOK(key string) (string, bool) {

	if index, ok := sliceStringIndex(key, x.Length()); ok {
		return x[index], true
	}

	// RULE: An empty list has no last item
	if (key == "last") && (len(x) > 0) {
		return x.Last(), true
	}

	return "", false
}

// SetIndex sets the value at the specified index
func (x *String) SetIndex(index int, value any) bool {

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return false
	}

	// RULE: A negative index names no item
	if index < 0 {
		return false
	}

	growSlice(x, index)
	(*x)[index] = convert.String(value)
	return true
}

// GetIndex returns the value at the specified index, and a boolean indicating success
func (x String) GetIndex(index int) (any, bool) {
	return slice.AtOK(x, index)
}

// SetString sets the string value at the specified key
func (x *String) SetString(key string, value string) bool {

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return false
	}

	if index, ok := sliceStringIndex(key); ok {
		growSlice(x, index)
		(*x)[index] = value
		return true
	}

	switch key {

	case "last":
		return x.SetString(strconv.Itoa(x.Length()-1), value)
	case "next":
		return x.SetString(strconv.Itoa(x.Length()), value)
	}

	return false
}

// SetValue sets the value of this slice to the provided value
func (x *String) SetValue(value any) error {

	const location = "sliceof.String.SetValue"

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return derp.Internal(location, "Receiver must not be nil")
	}

	*x = convert.SliceOfString(value)
	return nil
}

// Remove removes the element with the specified key
func (x *String) Remove(key string) bool {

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

// RemoveAt removes the element at the specified index
func (x *String) RemoveAt(index int) bool {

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
