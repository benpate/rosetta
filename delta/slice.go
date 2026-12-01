package delta

import (
	"encoding/json"
	"slices"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/internal/describe"
	"github.com/benpate/rosetta/slice"
)

// Slice tracks changes to a slice of generic values.  As items are added or removed from the slice,
// they are tracked in the "Added" and "Deleted" lists.
type Slice[T comparable] struct {
	Values  []T `json:"values" bson:"values"`
	Added   []T `json:"-"      bson:"-"`
	Deleted []T `json:"-"      bson:"-"`
}

// NewSlice returns a fully initialized Slice object
func NewSlice[T comparable](values ...T) Slice[T] {

	if values == nil {
		values = make([]T, 0)
	}

	return Slice[T]{
		Values:  values,
		Added:   make([]T, 0),
		Deleted: make([]T, 0),
	}
}

// Length returns the number of values in the slice
func (s Slice[T]) Length() int {
	return len(s.Values)
}

// IsChanged returns TRUE if the slice has been modified
func (s Slice[T]) IsChanged() bool {

	if len(s.Added) > 0 {
		return true
	}

	if len(s.Deleted) > 0 {
		return true
	}

	return false
}

// Unchanged returns the values that have not been added or removed
func (s Slice[T]) Unchanged() []T {
	return slice.Difference(s.Values, s.Added)
}

// Reset resets all of the added/deleted values
func (s *Slice[T]) Reset() {
	s.Added = make([]T, 0)
	s.Deleted = make([]T, 0)
}

/******************************************
 * Schema Interfaces
 ******************************************/

// GetValue implements schema.ValueGetter and returns the current value
func (s Slice[T]) GetValue() any {
	return s.Values
}

// GetIndex implements schema.ArrayGetter, returning the value at the provided index
// and TRUE, or (nil, false) if the index is out of range.
func (s Slice[T]) GetIndex(index int) (any, bool) {

	if (index < 0) || (index >= len(s.Values)) {
		return nil, false
	}

	return s.Values[index], true
}

// SetIndex implements schema.ArraySetter, storing a value at the provided index (growing the
// slice to fit if necessary) and tracking any newly-added value. Returns FALSE if the value
// is not assignable to the slice's element type.
func (s *Slice[T]) SetIndex(index int, value any) bool {

	typed, ok := value.(T)

	if !ok {
		return false
	}

	if index < 0 {
		return false
	}

	// Grow the slice to fit, recording each appended slot as a new value.
	var zero T
	for index >= len(s.Values) {
		s.Values = append(s.Values, zero)
	}

	// Record the new value in the "added" list unless it was already present.
	if slices.Index(s.Values, typed) == -1 {
		s.Added = append(s.Added, typed)
	}

	s.Values[index] = typed
	return true
}

// SetValue implements schema.ValueSetter and updates the current value,
// tracking changes to the added and deleted lists.
func (s *Slice[T]) SetValue(value any) error {

	const location = "delta.Slice.SetValue"

	// The value is CONVERTED, never asserted: multi-value form widgets hand rosetta a
	// *sliceof.String rather than a plain []T, since that is the only shape satisfying the
	// ArrayGetterSetter validation schema.validate_Array requires. A strict assertion here
	// silently discarded every one of those writes.

	// RULE: A nil value clears the slice. convert reports nil as unconvertible, but an
	// absent value is a legitimate way to say "nothing is selected any more".
	if value == nil {
		value = make([]T, 0)
	}

	// RULE: Refuse a value that is not a collection BEFORE touching any state, so that it
	// leaves this Slice -- and its change lists -- exactly as they were. SliceOfAnyOk answers
	// the question without converting anything, so it cannot confuse "lossy" with "no good".
	if _, isCollection := convert.SliceOfAnyOk(value); !isCollection {
		return derp.BadRequest(location, "Unable to convert value into a slice", typeName(value))
	}

	// A LOSSY conversion is kept: whatever convert can render is a value this Slice will hold.
	// The lossless flag is deliberately discarded -- refusing on it would reject usable input
	// like a float rendered to two decimal places.
	newValues := convert.SliceOf[T](value)

	// Reset added/deleted lists.  Deleted must be a COPY of the previous values: the loop
	// below compacts it in place, which would otherwise write through to the caller's slice.
	// Appending onto a fresh slice (rather than slices.Clone, which returns nil for a nil
	// input) keeps both lists non-nil, matching what NewSlice and Reset guarantee.
	s.Added = make([]T, 0)
	s.Deleted = append(make([]T, 0, len(s.Values)), s.Values...)

	// RULE: Values must also be a COPY. The caller's slice reaches us straight from a
	// url.Values entry (by way of form.schemaSafeValue), and must never become the
	// backing array that this object goes on to mutate.
	s.Values = append(make([]T, 0, len(newValues)), newValues...)

	// Find all values that are in the new list, but not in the existing list
	for _, newValue := range s.Values {

		// If the new value is found in the list of "old" values,
		// then remove it from the "deleted" list
		if index := slices.Index(s.Deleted, newValue); index > -1 {
			s.Deleted = append(s.Deleted[:index], s.Deleted[index+1:]...)
			continue
		}

		// Otherise, add the new value to the "added" list
		s.Added = append(s.Added, newValue)
	}

	// Everything is different now, but nothing has changed
	return nil
}

/******************************************
 * JSON Serialization
 ******************************************/

// MarshalJSON implements the json.Marshaler interface
// and serializes the Slice into a JSON array
func (s Slice[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.Values)
}

// UnmarshalJSON implements the json.Unmarshaler interface
// and deserializes the Slice from a JSON array
func (s *Slice[T]) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &s.Values); err != nil {
		return derp.Internal("delta.Slice.UnmarshalJSON", "Error unmarshalling JSON data", describe.JSON(err))
	}

	s.Reset()
	return nil
}
