package schema

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestSet_PathDepthIsBounded confirms that Set refuses a path with more than maxPathSegments
// segments as a validation error, and does not repeat the path in that error
func TestSet_PathDepthIsBounded(t *testing.T) {

	s := New(Object{Properties: ElementMap{"data": Object{Wildcard: Any{}}}})

	// "data", the segments in between, then "x"
	deepest := "data." + strings.Repeat("a.", maxPathSegments-2) + "x"
	require.NoError(t, s.Set(&mapof.Any{}, deepest, "v"))

	tooDeep := "data." + strings.Repeat("a.", maxPathSegments-1) + "x"
	require.True(t, derp.IsValidation(s.Set(&mapof.Any{}, tooDeep, "v")))

	// Before 2026-10-22, about 1 MB of such a path overflowed the stack, which no recover catches
	long := "data." + strings.Repeat("a.", 50_000) + "x"
	err := s.Set(&mapof.Any{}, long, "v")
	require.True(t, derp.IsValidation(err))

	encoded, _ := json.Marshal(err)
	require.Less(t, len(encoded), 1000, "the error does not repeat the path")
}

// TestSet_ValidationErrorNamesField confirms that a validation failure in Set is
// re-rooted with the failing path prefixed, so handlers that surface the ROOT
// message of a 422 chain can tell the user WHICH field failed.
func TestSet_ValidationErrorNamesField(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"masterKey": String{MinLength: 64, MaxLength: 64},
	}})

	object := mapStringObject{}

	err := schema.Set(&object, "masterKey", "")
	require.Error(t, err)
	require.True(t, derp.IsValidation(err))
	require.Equal(t, "masterKey: Minimum length is 64", derp.RootMessage(err))
}

// TestSet_ValidationErrorSurvivesWrapping confirms that the field-named root message
// still surfaces after the error is wrapped by pipeline layers (the shape produced by
// SetAll and its callers).
func TestSet_ValidationErrorSurvivesWrapping(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"masterKey": String{MinLength: 64, MaxLength: 64},
	}})

	object := mapStringObject{}

	err := schema.SetAll(&object, map[string]any{"masterKey": ""})
	require.Error(t, err)

	// Mimic a handler-level wrap on top of SetAll's own wrap
	wrapped := derp.Wrap(err, "handler.Location", "Setting config values")

	require.True(t, derp.IsValidation(wrapped))
	require.Equal(t, "masterKey: Minimum length is 64", derp.RootMessage(wrapped))
}

// TestSet_UnknownPathIsValidation confirms that setting an unknown path reports a
// validation error that names the field, rather than a generic 400.
func TestSet_UnknownPathIsValidation(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"name": String{},
	}})

	object := mapStringObject{}

	err := schema.Set(&object, "missing", "x")
	require.Error(t, err)
	require.True(t, derp.IsValidation(err))
	require.Equal(t, "Unknown field: missing", derp.RootMessage(err))
}

// TestSet_ValidValueStillSets confirms the happy path is unchanged by the error
// re-rooting: a valid value lands in the object with no error.
func TestSet_ValidValueStillSets(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"name": String{MaxLength: 16},
	}})

	object := mapStringObject{}

	require.NoError(t, schema.Set(&object, "name", "Sarah Connor"))
	require.Equal(t, "Sarah Connor", object["name"])
}

// mapStringObject is a minimal StringSetter/PointerGetter target for Set tests.
type mapStringObject map[string]string

func (object *mapStringObject) GetPointer(name string) (any, bool) {
	value := (*object)[name]
	return &value, true
}

func (object *mapStringObject) SetString(name string, value string) bool {
	if *object == nil {
		*object = mapStringObject{}
	}
	(*object)[name] = value
	return true
}

// emptyRequiredSchema has three required strings, so posting all three empty fails on each
func emptyRequiredSchema() Schema {
	return New(Object{Properties: ElementMap{
		"delta":   String{Required: true},
		"alpha":   String{Required: true},
		"charlie": String{Required: true},
	}})
}

// TestSetURLValues_FirstErrorIsStable confirms that several invalid values fail on the first
// path in sorted order, on every call
func TestSetURLValues_FirstErrorIsStable(t *testing.T) {

	s := emptyRequiredSchema()
	values := url.Values{"delta": {""}, "alpha": {""}, "charlie": {""}}

	// Go ranges over a map from a random start, so repeat the call to see more than one order
	for range 50 {
		object := mapof.NewString()
		err := s.SetURLValues(&object, values)
		require.True(t, derp.IsValidation(err))
		require.Equal(t, "alpha: Value is required", derp.RootMessage(err))
		require.Empty(t, object, "nothing is set before the first path fails")
	}
}

// TestSetURLValues_AbsentRequiredIsNotChecked pins that SetURLValues checks only the values it
// is given, so a caller that needs every required field calls Validate afterward
func TestSetURLValues_AbsentRequiredIsNotChecked(t *testing.T) {

	s := emptyRequiredSchema()
	object := mapof.NewString()

	require.NoError(t, s.SetURLValues(&object, url.Values{"charlie": {"here"}}))
	require.Equal(t, mapof.String{"charlie": "here"}, object)

	err := s.Validate(object)
	require.Equal(t, "alpha: Required property is missing", derp.RootMessage(err))
}

// TestSetAll_FirstErrorIsStable confirms that several invalid values fail on the first path in
// sorted order, on every call
func TestSetAll_FirstErrorIsStable(t *testing.T) {

	s := emptyRequiredSchema()
	values := map[string]any{"delta": "", "alpha": "", "charlie": ""}

	for range 50 {
		object := mapof.NewString()
		err := s.SetAll(&object, values)
		require.True(t, derp.IsValidation(err))
		require.Equal(t, "alpha: Value is required", derp.RootMessage(err))
	}
}

// TestSetAll_ParentBeforeChild confirms that a parent path is set before its children, so a
// child value is not overwritten by its parent's
func TestSetAll_ParentBeforeChild(t *testing.T) {

	s := New(Object{Properties: ElementMap{
		"data": Object{Wildcard: String{}},
	}})

	values := map[string]any{
		"data.name": "child",
		"data":      map[string]any{"name": "parent", "other": "kept"},
	}

	for range 50 {
		object := mapof.Any{}
		require.NoError(t, s.SetAll(&object, values))

		name, err := s.Get(&object, "data.name")
		require.NoError(t, err)
		require.Equal(t, "child", name)

		other, err := s.Get(&object, "data.other")
		require.NoError(t, err)
		require.Equal(t, "kept", other)
	}
}

// TestSetURLValues_LongListInIndexOrder confirms that a list of more than ten items beneath an
// Any is filled in index order, so "tags.10" is never set before "tags.2"
func TestSetURLValues_LongListInIndexOrder(t *testing.T) {

	s := New(Object{Properties: ElementMap{"tags": Any{}}})
	values := url.Values{}

	for index := range 12 {
		values.Set("tags."+strconv.Itoa(index), "tag"+strconv.Itoa(index))
	}

	// Repeat the call, because Go ranges over a map from a random start
	for range 20 {
		object := mapof.NewAny()
		require.NoError(t, s.SetURLValues(&object, values))

		tag, err := s.Get(&object, "tags.11")
		require.NoError(t, err)
		require.Equal(t, &[]string{"tag11"}, tag)
	}
}

// TestComparePaths confirms the order that SetAll and SetURLValues set their paths in
func TestComparePaths(t *testing.T) {

	ordered := []string{
		"",
		"alpha",
		"data",
		"data.name",
		"tags",
		"tags.0",
		"tags.2",
		"tags.2.name",
		"tags.10",
		"tags.99999999999999999999999",
		"tags.1a",
		"tags.name",
	}

	for index := range ordered {
		require.Zero(t, comparePaths(ordered[index], ordered[index]), ordered[index])

		for later := index + 1; later < len(ordered); later++ {
			require.Negative(t, comparePaths(ordered[index], ordered[later]), ordered[index]+" < "+ordered[later])
			require.Positive(t, comparePaths(ordered[later], ordered[index]), ordered[later]+" > "+ordered[index])
		}
	}
}
