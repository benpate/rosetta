package sliceof

import (
	"iter"
	"slices"
	"strconv"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/slice"
)

// Int is a slice of int values with typed accessors and schema-traversal support.
type Int []int

// NewInt returns an Int slice containing the provided values (or an empty slice if none are given).
func NewInt(values ...int) Int {

	if len(values) == 0 {
		return make(Int, 0)
	}

	return values
}

/****************************************
 * Slice Manipulations
 ****************************************/

// Length returns the number of elements in the slice
func (x Int) Length() int {
	return len(x)
}

// Clone returns a copy of this slice that shares no memory with the original.  A nil slice stays nil.
func (x Int) Clone() Int {
	return slices.Clone(x)
}

// IsLength returns TRUE if the slice contains exactly "length" elements
func (x Int) IsLength(length int) bool {
	return len(x) == length
}

// IsZero returns TRUE if the slice contains no elements.
// This is an alias for IsEmpty, and implements the `Zeroer`
// interface used by many packages (including go/json)
func (x Int) IsZero() bool {
	return len(x) == 0
}

// IsEmpty returns TRUE if the slice contains no elements
func (x Int) IsEmpty() bool {
	return len(x) == 0
}

// NotEmpty returns TRUE if the slice contains at least one element
func (x Int) NotEmpty() bool {
	return len(x) > 0
}

// First returns the first element in the slice, or 0 if the slice is empty
func (x Int) First() int {
	if len(x) > 0 {
		return x[0]
	}
	return 0
}

// FirstN returns the first "n" elements in the slice, or all elements if "n" is greater than the length of the slice.  A negative "n" returns an empty slice.
func (x Int) FirstN(n int) Int {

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
func (x Int) Last() int {
	if len(x) > 0 {
		return x[len(x)-1]
	}
	return 0
}

// Find returns the first element in the slice that satisfies the provided function.
func (x Int) Find(fn func(int) bool) (int, bool) {
	return slice.Find(x, fn)
}

// Filter returns all elements in the slice that satisfies the provided function.
func (x Int) Filter(fn func(int) bool) Int {
	return slice.Filter(x, fn)
}

// At returns a bound-safe element from the slice.  If the index
// is out of bounds, then `At` returns the zero value for the element type
func (x Int) At(index int) int {
	return slice.At(x, index)
}

// Reverse modifies the slice with the elements in reverse order
func (x Int) Reverse() Int {
	for i, j := 0, len(x)-1; i < j; i, j = i+1, j-1 {
		x[i], x[j] = x[j], x[i]
	}

	return x
}

// Range returns an iterator that yields each value in this slice.
func (x Int) Range() iter.Seq2[int, int] {
	return slice.Range(x)
}

// ContainsInterface returns TRUE if the provided generic value is contained in the slice.
func (x Int) ContainsInterface(value any) bool {

	// Convert the value to an int
	if value, ok := convert.IntOk(value, 0); ok {
		return slice.Contains(x, value)
	}

	// If we can't convert the value to an int, then it is not contained in the slice
	return false
}

// Contains returns TRUE if the slice contains the specified value
func (x Int) Contains(value int) bool {
	return slice.Contains(x, value)
}

// NotContains returns TRUE if the slice does not contain the provided value.
func (x Int) NotContains(value int) bool {
	return !slice.Contains(x, value)
}

// ContainsAny returns TRUE if the slice contains any of the specified values
func (x Int) ContainsAny(values ...int) bool {
	return slice.ContainsAny(x, values...)
}

// ContainsAll returns TRUE if the slice contains all of the specified values
func (x Int) ContainsAll(values ...int) bool {
	return slice.ContainsAll(x, values...)
}

// Equal returns TRUE if the slice contains exactly the same elements as the "value" slice
func (x Int) Equal(value []int) bool {
	return slice.Equal(x, value)
}

// NotEqual returns TRUE if the slice DOES NOT contain exactly the same elements as the "value" slice
func (x Int) NotEqual(value []int) bool {
	return !slice.Equal(x, value)
}

// Append adds one or more elements to the end of the slice
func (x *Int) Append(values ...int) {

	// RULE: A nil receiver has no slice to change
	if x == nil {
		return
	}

	*x = append(*x, values...)
}

// Shuffle randomizes the order of the elements in the slice
func (x Int) Shuffle() Int {
	return slice.Shuffle(x)
}

// Keys returns a slice of strings representing the indexes of this slice
func (x Int) Keys() []string {
	keys := make([]string, len(x))

	for i := range x {
		keys[i] = strconv.Itoa(i)
	}

	return keys
}

/****************************************
 * Getter Interfaces/Setters
 ****************************************/

// GetAny returns the value for the key index, or 0 if absent.
func (x Int) GetAny(key string) any {
	result, _ := x.GetIntOK(key)
	return result
}

// GetAnyOK returns the value for the key index and TRUE if present.
func (x Int) GetAnyOK(key string) (any, bool) {
	return x.GetIntOK(key)
}

// GetInt returns the value for the key index coerced to int, or 0 if absent.
func (x Int) GetInt(key string) int {
	result, _ := x.GetIntOK(key)
	return result
}

// GetIntOK returns the value for the key index coerced to int, with TRUE if present.
func (x Int) GetIntOK(key string) (int, bool) {

	if index, ok := sliceStringIndex(key, x.Length()); ok {
		return x[index], true
	}

	// RULE: An empty list has no last item
	if (key == "last") && (len(x) > 0) {
		return x.Last(), true
	}

	return 0, false
}

// SetIndex stores the value at the index, growing the slice to fit if necessary.
func (s *Int) SetIndex(index int, value any) bool {

	// RULE: A nil receiver has no slice to change
	if s == nil {
		return false
	}

	// RULE: A negative index names no item
	if index < 0 {
		return false
	}

	growSlice(s, index)
	(*s)[index] = convert.Int(value)
	return true
}

// GetIndex returns the value at the specified index, and a boolean indicating success
func (x Int) GetIndex(index int) (any, bool) {
	return slice.AtOK(x, index)
}

// SetInt stores an int value at the key index.
func (s *Int) SetInt(key string, value int) bool {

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
		return s.SetInt(strconv.Itoa(s.Length()-1), value)
	case "next":
		return s.SetInt(strconv.Itoa(s.Length()), value)
	}

	return false
}

// SetValue replaces the entire slice with the provided value, converted to ints.
func (s *Int) SetValue(value any) error {

	const location = "sliceof.Int.SetValue"

	// RULE: A nil receiver has no slice to change
	if s == nil {
		return derp.Internal(location, "Receiver must not be nil")
	}

	*s = convert.SliceOfInt(value)
	return nil
}

// Remove deletes the element identified by the key index.
func (s *Int) Remove(key string) bool {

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

// RemoveAt deletes the element at the given index.
func (x *Int) RemoveAt(index int) bool {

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
