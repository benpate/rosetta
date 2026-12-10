package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// storageSchema is an adapter, and a bucket that is required only for S3
func storageSchema() Schema {
	return New(Object{Properties: ElementMap{
		"adapter": String{},
		"bucket":  String{RequiredIf: "adapter is S3"},
		"size":    Integer{},
		"label":   String{RequiredIf: "size > 5"},
	}})
}

// TestRequiredIf_Conditions proves when a conditionally-required field is refused
func TestRequiredIf_Conditions(t *testing.T) {

	schema := storageSchema()

	cases := []struct {
		name     string
		value    mapof.Any
		refusing string
	}{
		{name: "condition holds, value present", value: mapof.Any{"adapter": "S3", "bucket": "b"}},
		{name: "condition holds, value empty", value: mapof.Any{"adapter": "S3", "bucket": ""}, refusing: "bucket"},
		{name: "condition holds, key missing", value: mapof.Any{"adapter": "S3"}, refusing: "bucket"},
		{name: "condition holds, value nil", value: mapof.Any{"adapter": "S3", "bucket": nil}, refusing: "bucket"},
		{name: "condition fails", value: mapof.Any{"adapter": "FILE"}},
		{name: "condition names a missing key", value: mapof.Any{}},
		{name: "condition names a nil value", value: mapof.Any{"adapter": nil}},
		{name: "number literal holds", value: mapof.Any{"size": 10}, refusing: "label"},
		{name: "number literal fails", value: mapof.Any{"size": 3}},
		{name: "number literal compared as a number", value: mapof.Any{"size": 40}, refusing: "label"},
	}

	for _, c := range cases {
		err := schema.ValidateRequiredIf(c.value)

		if c.refusing == "" {
			require.NoError(t, err, c.name)
			continue
		}

		require.Error(t, err, c.name)
		require.True(t, derp.IsValidation(err), c.name)
		require.Equal(t, "Field: "+c.refusing+" is required based on condition: "+
			conditionOf(schema, c.refusing), derp.RootMessage(err), c.name)
	}
}

// TestRequiredIf_Strict proves that a condition that cannot be evaluated is an error, never a
// field that is always or never required
func TestRequiredIf_Strict(t *testing.T) {

	for name, element := range map[string]Element{
		"values that cannot be compared": Object{Properties: ElementMap{
			"size":  Integer{},
			"label": String{RequiredIf: "size = three"},
		}},
		"an undeclared field": Object{Properties: ElementMap{
			"label": String{RequiredIf: "missing is S3"},
		}},
		"an operator that does not compare": Object{Properties: ElementMap{
			"label": String{RequiredIf: "label IN abc"},
		}},
		"a condition that does not parse": Object{Properties: ElementMap{
			"label": String{RequiredIf: "label"},
		}},
		"a condition on an Object": Object{Properties: ElementMap{
			"inner": Object{RequiredIf: "label", Properties: ElementMap{}},
		}},
		"a condition on an Array": Object{Properties: ElementMap{
			"items": Array{RequiredIf: "label", Items: String{}},
		}},
	} {
		err := New(element).ValidateRequiredIf(mapof.Any{"size": 3, "label": "x", "items": []string{"a"}})
		require.Error(t, err, name)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err), name)
	}
}

// TestRequiredIf_FirstFailureIsStable proves that properties are checked in name order
func TestRequiredIf_FirstFailureIsStable(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"adapter": String{},
		"zebra":   String{RequiredIf: "adapter is S3"},
		"apple":   String{RequiredIf: "adapter is S3"},
		"mango":   String{RequiredIf: "adapter is S3"},
	}})

	for range 50 {
		err := schema.ValidateRequiredIf(mapof.Any{"adapter": "S3"})
		require.Equal(t, "Field: apple is required based on condition: adapter is S3", derp.RootMessage(err))
	}
}

// TestRequiredIf_LoadsWhenValid proves that a condition that parses is kept when the schema loads
func TestRequiredIf_LoadsWhenValid(t *testing.T) {

	element, err := UnmarshalJSON([]byte(`{"type":"object","properties":{
		"adapter":{"type":"string"},
		"bucket":{"type":"string","required-if":"adapter is S3"}}}`))

	require.NoError(t, err)
	require.Equal(t, "adapter is S3", element.(Object).Properties["bucket"].(String).RequiredIf)
}

// conditionOf returns the required-if condition of a String property
func conditionOf(schema Schema, name string) string {
	element, _ := schema.GetStringElement(name)
	return element.RequiredIf
}

// TestRequiredIf_NilPointerItems proves that an Array whose Items is a nil pointer is an error, not a panic
func TestRequiredIf_NilPointerItems(t *testing.T) {

	var items *String

	schema := New(Object{Properties: ElementMap{
		"label": String{},
		"list":  Array{Items: items, RequiredIf: "label is x"},
	}})

	err := schema.ValidateRequiredIf(mapof.Any{"label": "x", "list": sliceof.Any{"one"}})
	require.Error(t, err)
	require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))

	// An empty list has no items to check, so it is refused as required, not as a broken schema
	err = schema.ValidateRequiredIf(mapof.Any{"label": "x", "list": sliceof.Any{}})
	require.True(t, derp.IsValidation(err))
}
