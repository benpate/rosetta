package schema

import (
	"encoding/json"
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/null"
	"github.com/stretchr/testify/require"
)

// roundTrip marshals an element to a map and unmarshals it back into a fresh
// element, returning the result so callers can assert that no fields were lost.
func roundTrip(t *testing.T, original Element) Element {
	t.Helper()

	result, err := UnmarshalMap(original.MarshalMap())
	require.NoError(t, err)

	return result
}

// TestRoundTrip_String confirms that every String field survives a
// MarshalMap -> UnmarshalMap round trip.
func TestRoundTrip_String(t *testing.T) {

	original := String{
		Default:    "hello",
		MinLength:  3,
		MaxLength:  20,
		MinValue:   "aaa",
		MaxValue:   "zzz",
		Enum:       []string{"hello", "world"},
		Format:     "no-html",
		Pattern:    "^[a-z]+$",
		Required:   true,
		RequiredIf: "other == true",
	}

	require.Equal(t, original, roundTrip(t, original))
}

// TestRoundTrip_StringPatternFromJSON confirms that a schema loaded from JSON enforces its pattern,
// and that a value which fails it is not copied into the error
func TestRoundTrip_StringPatternFromJSON(t *testing.T) {

	var s Schema
	err := json.Unmarshal([]byte(`{"type":"object","properties":{"key":{"type":"string","format":"unsafe-any","pattern":"^pk_[a-z]+$"}}}`), &s)
	require.NoError(t, err)

	err = s.Validate(&mapof.Any{"key": "pk_live"})
	require.NoError(t, err)

	err = s.Validate(&mapof.Any{"key": "sk_SECRET-VALUE"})
	require.Error(t, err)

	encoded, encodeErr := json.Marshal(err)
	require.NoError(t, encodeErr)
	require.NotContains(t, string(encoded), "SECRET-VALUE")
}

// TestRoundTrip_Integer confirms that every Integer field survives a round trip.
func TestRoundTrip_Integer(t *testing.T) {

	original := Integer{
		Default:    null.NewInt64(5),
		Minimum:    null.NewInt64(1),
		Maximum:    null.NewInt64(100),
		MultipleOf: null.NewInt64(5),
		BitSize:    64,
		Enum:       []int{5, 10, 15},
		Required:   true,
		RequiredIf: "other == true",
	}

	require.Equal(t, original, roundTrip(t, original))
}

// TestRoundTrip_Number confirms that every Number field survives a round trip.
func TestRoundTrip_Number(t *testing.T) {

	original := Number{
		Default:    null.NewFloat(2.5),
		Minimum:    null.NewFloat(0.5),
		Maximum:    null.NewFloat(99.5),
		MultipleOf: null.NewFloat(0.5),
		BitSize:    64,
		Enum:       []float64{0.5, 1.5, 2.5},
		Required:   true,
		RequiredIf: "other == true",
	}

	require.Equal(t, original, roundTrip(t, original))
}

// TestRoundTrip_Boolean confirms that every Boolean field survives a round trip.
func TestRoundTrip_Boolean(t *testing.T) {

	original := Boolean{
		Default:    null.NewBool(true),
		Required:   true,
		RequiredIf: "other == true",
	}

	require.Equal(t, original, roundTrip(t, original))
}

// TestRoundTrip_Any confirms that every Any field survives a round trip.
func TestRoundTrip_Any(t *testing.T) {

	original := Any{
		Required:   true,
		RequiredIf: "other == true",
	}

	require.Equal(t, original, roundTrip(t, original))
}

// TestRoundTrip_Array confirms that every Array field survives a round trip.
func TestRoundTrip_Array(t *testing.T) {

	original := Array{
		Items:      String{MaxLength: 10},
		MinLength:  1,
		MaxLength:  5,
		Required:   true,
		RequiredIf: "other == true",
	}

	require.Equal(t, original, roundTrip(t, original))
}

// TestRoundTrip_Object confirms that every Object field, its own Required included, survives a
// round trip along with its nested properties, wildcard, and required-if.
func TestRoundTrip_Object(t *testing.T) {

	original := Object{
		Properties: ElementMap{
			"name": String{MaxLength: 50, Required: true},
			"age":  Integer{Minimum: null.NewInt64(0), BitSize: 32},
		},
		Wildcard:   String{MaxLength: 100},
		Required:   true,
		RequiredIf: "other == true",
	}

	require.Equal(t, original, roundTrip(t, original))
}

// TestRoundTrip_NilEnum confirms that an element with no enum round-trips back
// to a nil (not empty) slice, preserving exact identity.
func TestRoundTrip_NilEnum(t *testing.T) {

	result := roundTrip(t, String{MaxLength: 10})

	require.Equal(t, String{MaxLength: 10}, result)
	require.Nil(t, result.(String).Enum)
}

// TestRoundTrip_RequiredObject proves that a required Object comes back with each property's
// own Required unchanged, whatever the property's type, where some used to come back required.
func TestRoundTrip_RequiredObject(t *testing.T) {

	original := Object{
		Required: true,
		Properties: ElementMap{
			"any":     Any{},
			"array":   Array{Items: String{}},
			"boolean": Boolean{},
			"integer": Integer{},
			"number":  Number{},
			"string":  String{},
			"object": Object{Properties: ElementMap{
				"deep": Number{},
			}},
			"requiredInteger": Integer{Required: true},
			"requiredObject": Object{Required: true, Properties: ElementMap{
				"deep":         Boolean{},
				"requiredDeep": Boolean{Required: true},
			}},
		},
	}

	require.Equal(t, original, roundTrip(t, original))

	// The same holds through JSON text, which is how a schema is stored
	encoded, err := json.Marshal(New(original))
	require.NoError(t, err)

	var decoded Schema
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	require.Equal(t, original, decoded.Element)
}

// TestObject_UnmarshalMap_RequiredDefault pins the rule the round trip has to live with: a
// hand-written required Object makes each property required unless the property says otherwise.
func TestObject_UnmarshalMap_RequiredDefault(t *testing.T) {

	data := map[string]any{
		"type":     "object",
		"required": true,
		"properties": map[string]any{
			"silent":   map[string]any{"type": "integer"},
			"optional": map[string]any{"type": "integer", "required": false},
		},
	}

	var object Object
	require.NoError(t, object.UnmarshalMap(data))

	silent, isDeclared := object.Properties["silent"]
	require.True(t, isDeclared)
	require.True(t, silent.IsRequired())

	optional, isDeclared := object.Properties["optional"]
	require.True(t, isDeclared)
	require.False(t, optional.IsRequired())

	// A property whose map is nil is skipped, and does not panic
	require.NotPanics(t, func() {
		var empty Object
		_ = empty.UnmarshalMap(map[string]any{
			"type":       "object",
			"required":   true,
			"properties": map[string]any{"nothing": map[string]any(nil)},
		})
	})

	// The caller's own map is not written into
	_, isStated := data["properties"].(map[string]any)["silent"].(map[string]any)["required"]
	require.False(t, isStated)
}
