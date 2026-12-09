package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// testNilTags is a struct whose list field is a pointer, which GetPointer returns even when it is nil
type testNilTags struct{ Tags *sliceof.Any }

// GetPointer returns the Tags pointer as it is
func (r *testNilTags) GetPointer(name string) (any, bool) {
	if name == "tags" {
		return r.Tags, true
	}
	return nil, false
}

// TestValidateArray_TypedNil pins that a nil pointer to a list is treated as JSON null is: a list with
// no items, which only a required Array or a minimum length refuses, without a panic
func TestValidateArray_TypedNil(t *testing.T) {

	var value *sliceof.Any

	t.Run("optional", func(t *testing.T) {
		s := New(Array{Items: String{}})

		require.NotPanics(t, func() {
			require.NoError(t, s.Validate(value))

			rewrites, err := s.Normalize(value)
			require.NoError(t, err)
			require.Empty(t, rewrites)
		})
	})

	t.Run("required", func(t *testing.T) {
		s := New(Array{Items: String{}, Required: true})

		require.NotPanics(t, func() {
			err := s.Validate(value)
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))

			_, err = s.Normalize(value)
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
		})
	})

	t.Run("minimum length", func(t *testing.T) {
		s := New(Array{Items: String{}, MinLength: 1})

		require.NotPanics(t, func() {
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(s.Validate(value)))
		})
	})

	t.Run("nested", func(t *testing.T) {
		s := New(Object{Properties: ElementMap{"tags": Array{Items: String{}}}})

		require.NotPanics(t, func() {
			require.NoError(t, s.Validate(&testNilTags{}))
		})
	})
}

// TestTypedNilList_Accessors pins that Get, Remove, and Append reach a nil list pointer without a
// panic: a read past its end returns the zero value, a removal removes nothing, and an append is a 500
func TestTypedNilList_Accessors(t *testing.T) {

	s := New(Object{Properties: ElementMap{"tags": Array{Items: String{}}}})
	value := &testNilTags{}

	require.NotPanics(t, func() {

		// Every index is past the end of a nil list, so Get returns the zero value and calls no getter
		result, err := s.Get(value, "tags.0")
		require.NoError(t, err)
		require.Equal(t, "", result)

		result, err = s.Get(value, "tags.5")
		require.NoError(t, err)
		require.Equal(t, "", result)

		// A nil list has nothing to remove
		require.False(t, s.Remove(value, "tags.0"))

		// A nil list has nowhere to store an item, so Append is the model's mistake
		err = s.Append(value, "tags", "x")
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
		require.Nil(t, value.Tags)

		// The Array element's own accessors answer for a nil list too
		var list *sliceof.Any

		length, ok := Array{}.GetLength(list)
		require.True(t, ok)
		require.Zero(t, length)

		_, ok = Array{}.GetIndex(list, 0)
		require.False(t, ok)

		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(Array{}.Append(list, "x")))
	})
}
