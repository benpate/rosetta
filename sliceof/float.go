package sliceof

import (
	"iter"
	"slices"
	"strconv"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/slice"
)

// Float is a slice of float64 values with typed accessors and schema-traversal support.
type Float []float64

// NewFloat returns a Float slice containing the provided values (or an empty slice if none are given).
func NewFloat(values ...float64) Float {

	if len(values) == 0 {
		return make(Float, 0)
	}

	return values
}

/****************************************
 * Slice Manipulations
 ****************************************/

// Length returns the number of elements in the slice
func (x Float) Length() int {
	return len(x)
}

// Clone returns a copy of this slice that shares no memory with the original.  A nil slice stays nil.
func (x Float) Clone() Float {
	return slices.Clone(x)
}

// IsLength returns TRUE if the slice contains exactly "length" elements
func (x Float) IsLength(length int) bool {
	return len(x) == length
}

// IsZero returns TRUE if the slice contains no elements.
// This is an alias for IsEmpty, and implements the `Zeroer`
// interface used by many packages (including go/json)
func (x Float) IsZero() bool {
	return len(x) == 0
}

// IsEmpty returns TRUE if the slice contains no elements
func (x Float) IsEmpty() bool {
	return len(x) == 0
}

// NotEmpty returns TRUE if the slice contains at least one element
func (x Float) NotEmpty() bool {
	return len(x) > 0
}

// First returns the first element in the slice, or 0 if the slice is empty
func (x Float) First() float64 {
	if len(x) > 0 {
		return x[0]
	}
	return 0
}

// FirstN returns the first "n" elements in the slice, or all elements if "n" is greater than the length of the slice.  A negative "n" returns an empty slice.
func (x Float) FirstN(n int) Float {

	// A negative count would panic the slice expression below
	if n < 0 {
		n = 0
	}

	if n > len(x) {
		n = len(x)
	}

	return x[:n]
}

// Last returns the last element in the slice, or 0 if the slice is empty
func (x Float) Last() float64 {
	if len(x) > 0 {
		return x[len(x)-1]
	}
	return 0
}

// Find returns the first element in the slice that satisfies the provided function.
func (x Float) Find(fn func(float64) bool) (float64, bool) {
	return slice.Find(x, fn)
}

// Filter returns all elements in the slice that satisfies the provided function.
func (x Float) Filter(fn func(float64) bool) Float {
	return slice.Filter(x, fn)
}

// At returns a bound-safe element from the slice.  If the index
// is out of bounds, then `At` returns the zero value for the element type
func (x Float) At(index int) float64 {
	return slice.At(x, index)
}

// Reverse modifies the slice with the elements in reverse order
func (x Float) Reverse() Float {
	for i, j := 0, len(x)-1; i < j; i, j = i+1, j-1 {
		x[i], x[j] = x[j], x[i]
	}

	return x
}

// Range returns an iterator that yields each value in this slice.
func (x Float) Range() iter.Seq2[int, float64] {
	return slice.Range(x)
}

// ContainsFloaterface is a misspelled name for ContainsInterface.
//
// Deprecated: Use ContainsInterface, which compare.Contains recognizes.
func (x Float) ContainsFloaterface(value any) bool {
	return x.ContainsInterface(value)
}

// ContainsInterface returns TRUE if the provided generic value is contained in the slice.
func (x Float) ContainsInterface(value any) bool {

	// Convert the value to an float64
	if value, ok := convert.FloatOk(value, 0); ok {
		return slice.Contains(x, value)
	}

	// If we can't convert the value to a float64, then it is not contained in the slice
	return false
}

// Contains returns TRUE if the slice contains the specified value
func (x Float) Contains(value float64) bool {
	return slice.Contains(x, value)
}

// NotContains returns TRUE if the slice does not contain the provided value.
func (x Float) NotContains(value float64) bool {
	return !slice.Contains(x, value)
}

// ContainsAny returns TRUE if the slice contains any of the specified values
func (x Float) ContainsAny(values ...float64) bool {
	return slice.ContainsAny(x, values...)
}

// ContainsAll returns TRUE if the slice contains all of the specified values
func (x Float) ContainsAll(values ...float64) bool {
	return slice.ContainsAll(x, values...)
}

// Equal returns TRUE if the slice contains exactly the same elements as the "value" slice
func (x Float) Equal(value []float64) bool {
	return slice.Equal(x, value)
}

// NotEqual returns TRUE if the slice DOES NOT contain exactly the same elements as the "value" slice
func (x Float) NotEqual(value []float64) bool {
	return !slice.Equal(x, value)
}

// Append adds one or more elements to the end of the slice
func (x *Float) Append(values ...float64) {

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return
	}

	*x = append(*x, values...)
}

// Shuffle randomizes the order of the elements in the slice
func (x Float) Shuffle() Float {
	return slice.Shuffle(x)
}

// Keys returns a slice of strings representing the indexes of this slice
func (x Float) Keys() []string {
	keys := make([]string, len(x))

	for i := range x {
		keys[i] = strconv.Itoa(i)
	}

	return keys
}

/****************************************
 * Getter Interfaces/Setters
 ****************************************/

// GetAny returns the rquested property as an any type
func (x Float) GetAny(key string) any {
	result, _ := x.GetFloatOK(key)
	return result
}

// GetAnyOK returns the requested property as an any type
// and a boolean TRUE/FALSE value indicating whether the value was found
func (x Float) GetAnyOK(key string) (any, bool) {
	return x.GetFloatOK(key)
}

// GetFloat returns the requested property as a float64 type
func (x Float) GetFloat(key string) float64 {
	result, _ := x.GetFloatOK(key)
	return result
}

// GetFloatOK returns the requested property as a float64 type
// and a boolean TRUE/FALSE value indicating whether the value was found
func (x Float) GetFloatOK(key string) (float64, bool) {

	if index, ok := sliceStringIndex(key, x.Length()); ok {
		return x[index], true
	}

	// RULE: An empty list has no last item
	if (key == "last") && (len(x) > 0) {
		return x.Last(), true
	}

	return 0, false
}

// SetIndex sets the value at the specified index, growing the slice if necessary
func (s *Float) SetIndex(index int, value any) bool {

	// RULE: A nil receiver has no slice to change
	if s == nil {
		return false
	}

	// RULE: A negative index names no item
	if index < 0 {
		return false
	}

	growSlice(s, index)
	(*s)[index] = convert.Float(value)
	return true
}

// GetIndex returns the value at the specified index, and a boolean indicating success
func (x Float) GetIndex(index int) (any, bool) {
	return slice.AtOK(x, index)
}

// SetFloat sets the value at the specified key, growing the slice if necessary
func (s *Float) SetFloat(key string, value float64) bool {

	// RULE: A nil receiver has no slice to change
	if s == nil {
		return false
	}

	if index, ok := sliceStringIndex(key); ok {
		growSlice(s, index)
		(*s)[index] = value
		return true
	}

	switch key {

	case "last":
		return s.SetFloat(strconv.Itoa(s.Length()-1), value)
	case "next":
		return s.SetFloat(strconv.Itoa(s.Length()), value)
	}

	return false
}

// SetValue replaces the entire slice with the provided value, converted to float64s
func (s *Float) SetValue(value any) error {

	const location = "sliceof.Float.SetValue"

	// RULE: A nil receiver has no slice to change
	if s == nil {
		return derp.Internal(location, "Receiver must not be nil")
	}

	*s = convert.SliceOfFloat(value)
	return nil
}

// Remove deletes the element at the specified key
func (s *Float) Remove(key string) bool {

	// RULE: A nil receiver has no slice to change
	if s == nil {
		return false
	}

	if index, ok := sliceStringIndex(key, s.Length()); ok {
		*s = append((*s)[:index], (*s)[index+1:]...)
		return true
	}

	return false
}

// RemoveAt deletes the element at the specified index
func (x *Float) RemoveAt(index int) bool {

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
