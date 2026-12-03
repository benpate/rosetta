package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// Integer.validateRequiredIf -------------------------------------------------

func TestRequiredIf_Integer_ConditionFalse(t *testing.T) {
	// The condition is false, so the (empty) value is not required
	schema := New(Object{Properties: ElementMap{
		"name": String{},
		"age":  Integer{BitSize: 32, RequiredIf: "name is Bob"},
	}})

	require.NoError(t, schema.ValidateRequiredIf(testStructB{Name: "Alice", Age: 0}))
}

func TestRequiredIf_Integer_RequiredButMissing(t *testing.T) {
	// The condition is true and the value is zero, so validation fails
	schema := New(Object{Properties: ElementMap{
		"name": String{},
		"age":  Integer{BitSize: 32, RequiredIf: "name is Bob"},
	}})

	require.Error(t, schema.ValidateRequiredIf(testStructB{Name: "Bob", Age: 0}))
}

func TestRequiredIf_Integer_RequiredAndPresent(t *testing.T) {
	// The condition is true and the value is present, so validation passes
	schema := New(Object{Properties: ElementMap{
		"name": String{},
		"age":  Integer{BitSize: 32, RequiredIf: "name is Bob"},
	}})

	require.NoError(t, schema.ValidateRequiredIf(testStructB{Name: "Bob", Age: 42}))
}

// Boolean.validateRequiredIf -------------------------------------------------

func TestRequiredIf_Boolean_RequiredButMissing(t *testing.T) {
	schema := New(Object{Properties: ElementMap{
		"name":   String{},
		"active": Boolean{RequiredIf: "name is Bob"},
	}})

	require.Error(t, schema.ValidateRequiredIf(testStructA{Name: "Bob", Active: false}))
}

func TestRequiredIf_Boolean_RequiredAndPresent(t *testing.T) {
	schema := New(Object{Properties: ElementMap{
		"name":   String{},
		"active": Boolean{RequiredIf: "name is Bob"},
	}})

	require.NoError(t, schema.ValidateRequiredIf(testStructA{Name: "Bob", Active: true}))
}

func TestRequiredIf_Boolean_ConditionFalse(t *testing.T) {
	schema := New(Object{Properties: ElementMap{
		"name":   String{},
		"active": Boolean{RequiredIf: "name is Bob"},
	}})

	require.NoError(t, schema.ValidateRequiredIf(testStructA{Name: "Alice", Active: false}))
}

// Number.validateRequiredIf --------------------------------------------------

func TestRequiredIf_Number_RequiredButMissing(t *testing.T) {
	schema := New(Object{Properties: ElementMap{
		"name":     String{},
		"latitude": Number{BitSize: 64, RequiredIf: "name is Bob"},
	}})

	require.Error(t, schema.ValidateRequiredIf(testStructA{Name: "Bob", Latitude: 0}))
}

func TestRequiredIf_Number_RequiredAndPresent(t *testing.T) {
	schema := New(Object{Properties: ElementMap{
		"name":     String{},
		"latitude": Number{BitSize: 64, RequiredIf: "name is Bob"},
	}})

	require.NoError(t, schema.ValidateRequiredIf(testStructA{Name: "Bob", Latitude: 45.5}))
}

func TestRequiredIf_Number_ConditionFalse(t *testing.T) {
	schema := New(Object{Properties: ElementMap{
		"name":     String{},
		"latitude": Number{BitSize: 64, RequiredIf: "name is Bob"},
	}})

	require.NoError(t, schema.ValidateRequiredIf(testStructA{Name: "Alice", Latitude: 0}))
}

// String.validateRequiredIf --------------------------------------------------

func TestRequiredIf_String_RequiredButMissing(t *testing.T) {
	schema := New(Object{Properties: ElementMap{
		"name":     String{},
		"optional": String{RequiredIf: "name is Bob"},
	}})

	require.Error(t, schema.ValidateRequiredIf(testStructA{Name: "Bob", Optional: ""}))
}

// Array.validateRequiredIf ---------------------------------------------------

func TestRequiredIf_Array_NoCondition(t *testing.T) {
	// With no condition, ValidateRequiredIf returns immediately
	schema := New(Object{Properties: ElementMap{
		"array": Array{Items: String{}},
	}})

	value := testStructA{Array: testArrayA{}}
	require.NoError(t, schema.ValidateRequiredIf(&value))
}

// TestRequiredIf_Array_Nested confirms that a nested Array resolves its own path from the
// schema root, so its condition is judged instead of failing as an invalid property.
func TestRequiredIf_Array_Nested(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"name":  String{},
		"array": Array{Items: String{}, RequiredIf: "name is Bob"},
	}})

	// The condition is true and the array is empty, so the array is required
	empty := testStructA{Name: "Bob", Array: testArrayA{}}
	err := schema.ValidateRequiredIf(&empty)
	require.Error(t, err)
	require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
	require.Contains(t, derp.RootMessage(err), "array is required")

	// The condition is true and the array has items
	full := testStructA{Name: "Bob", Array: testArrayA{"a"}}
	require.NoError(t, schema.ValidateRequiredIf(&full))

	// The condition is false, so the array may be empty or not
	other := testStructA{Name: "Alice", Array: testArrayA{}}
	require.NoError(t, schema.ValidateRequiredIf(&other))

	other.Array = testArrayA{"a"}
	require.NoError(t, schema.ValidateRequiredIf(&other))

	// A map holding a typed list reads the same way
	inMap := mapof.Any{"name": "Bob", "array": sliceof.String{"a"}}
	require.NoError(t, schema.ValidateRequiredIf(&inMap))

	inMap["array"] = sliceof.String{}
	require.Error(t, schema.ValidateRequiredIf(&inMap))
}

// TestRequiredIf_Array_ItemConditionsAreNotEvaluated pins a documented limit: a `required-if`
// on a field inside an Array's items is never evaluated, while the same condition on an Object
// at a fixed path is.
func TestRequiredIf_Array_ItemConditionsAreNotEvaluated(t *testing.T) {

	item := Object{Properties: ElementMap{
		"adapter": String{},
		"bucket":  String{RequiredIf: "single.adapter is S3"},
	}}

	schema := New(Object{Properties: ElementMap{
		"single": item,
		"list":   Array{Items: item},
	}})

	// An Object at a fixed path: the condition is true and the field is empty, so it is required
	fixed := mapof.Any{
		"single": mapof.Any{"adapter": "S3", "bucket": ""},
		"list":   sliceof.Any{},
	}
	err := schema.ValidateRequiredIf(&fixed)
	require.Error(t, err)
	require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
	require.Contains(t, derp.RootMessage(err), "single.bucket is required")

	// The same empty field inside a list item is not checked
	listed := mapof.Any{
		"single": mapof.Any{"adapter": "S3", "bucket": "present"},
		"list":   sliceof.Any{mapof.Any{"adapter": "S3", "bucket": ""}},
	}
	require.NoError(t, schema.ValidateRequiredIf(&listed))
}
