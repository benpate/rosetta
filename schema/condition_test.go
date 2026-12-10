package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/exp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestCondition_UnparseableFailsToLoad proves that a typo or an unsupported operator in either
// condition fails when the schema loads
func TestCondition_UnparseableFailsToLoad(t *testing.T) {

	for _, key := range []string{"required-if", "valid-if"} {
		for _, condition := range []string{"endDate>=$startDate", "endDate", "endDate IN a,b", "endDate EXISTS true"} {
			for _, typeName := range []string{"any", "boolean", "integer", "number", "string", "object", "array"} {

				data := map[string]any{"type": typeName, key: condition}

				if typeName == "array" {
					data["items"] = map[string]any{"type": "string"}
				}

				_, err := UnmarshalMap(data)
				require.Error(t, err, key, condition, typeName)
				require.ErrorIs(t, err, errUnparseableCondition, key, condition, typeName)
			}
		}

		// A property, a nested property, and a wildcard all fail the whole document, rather than being skipped
		for _, document := range []string{
			`{"type":"object","properties":{"endDate":{"type":"string","` + key + `":"endDate"}}}`,
			`{"type":"object","properties":{"event":{"type":"object","properties":{"endDate":{"type":"string","` + key + `":"endDate"}}}}}`,
			`{"type":"object","wildcard":{"type":"string","` + key + `":"endDate"}}`,
		} {
			_, err := UnmarshalJSON([]byte(document))
			require.Error(t, err, document)
		}
	}

	// A property that is unsupported for any other reason is still skipped
	element, err := UnmarshalJSON([]byte(`{"type":"object","properties":{"ref":{"$ref":"#/other"},"name":{"type":"string"}}}`))
	require.NoError(t, err)
	require.NotContains(t, element.(Object).Properties, "ref")
	require.Contains(t, element.(Object).Properties, "name")
}

// TestMatch_FieldOperand proves that "$path" compares with another field, in required-if as well
func TestMatch_FieldOperand(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"start": String{},
		"end":   String{RequiredIf: "start > $end"},
	}})

	match, err := schema.Match(mapof.Any{"start": "b", "end": "a"}, exp.Parse("start > $end"))
	require.NoError(t, err)
	require.True(t, match)

	match, err = schema.Match(mapof.Any{"start": "a", "end": "b"}, exp.Parse("start > $end"))
	require.NoError(t, err)
	require.False(t, match)

	// A lone "$" is a literal
	match, err = schema.Match(mapof.Any{"start": "$"}, exp.Parse("start = $"))
	require.NoError(t, err)
	require.True(t, match)
}

// TestMatch_NumberLiteral proves that a number written in a condition is compared as a number
func TestMatch_NumberLiteral(t *testing.T) {

	schema := New(testStructB_Schema())

	match, err := schema.Match(testStructB{Age: 30}, exp.Parse("age > 5"))
	require.NoError(t, err)
	require.True(t, match)

	match, err = schema.Match(testStructB{Age: 3}, exp.Parse("age > 5"))
	require.NoError(t, err)
	require.False(t, match)

	// A literal that is not a number is left as text, which a number cannot be compared with
	match, err = schema.Match(testStructB{Age: 3}, exp.Parse("age = three"))
	require.Error(t, err)
	require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
	require.False(t, match)
}

// TestMatch_Operators proves that every supported operator is evaluated, and that IN is refused
func TestMatch_Operators(t *testing.T) {

	schema := New(Object{Properties: ElementMap{"label": String{}}})
	value := mapof.Any{"label": "abcdef"}

	for condition, expected := range map[string]bool{
		"label = abcdef":     true,
		"label != abcdef":    false,
		"label > abc":        true,
		"label >= abcdef":    true,
		"label < abc":        false,
		"label <= abc":       false,
		"label BEGINS abc":   true,
		"label ENDS def":     true,
		"label CONTAINS cde": true,
		"label CONTAINS xyz": false,
		"label BEGINS def":   false,
		"label IS abcdef":    true,
		"label NE abcdef":    false,
		"label GTE abcdef":   true,
	} {
		match, err := schema.Match(value, exp.Parse(condition))
		require.NoError(t, err, condition)
		require.Equal(t, expected, match, condition)
	}

	_, err := schema.Match(value, exp.Parse("label IN abc"))
	require.Error(t, err)
	require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
}

// TestMatch_AbsentField proves that a predicate about an absent field is FALSE, for every operator
func TestMatch_AbsentField(t *testing.T) {

	schema := New(Object{Properties: ElementMap{"label": String{}, "other": String{}, "nested": Object{Properties: ElementMap{"label": String{}}}}})

	for _, value := range []any{
		mapof.Any{},
		mapof.Any{"label": nil},
		mapof.Any{"other": "x"},
		mapof.Any{"nested": mapof.Any{}},
	} {
		for _, condition := range []string{"label = x", "label != x", "label < x", "label >= x", "other = $label", "nested.label != x"} {
			match, err := schema.Match(value, exp.Parse(condition))
			require.NoError(t, err, condition)
			require.False(t, match, condition)
		}
	}
}

// TestMatch_UndeclaredField proves that a condition naming a field the schema does not declare is an error
func TestMatch_UndeclaredField(t *testing.T) {

	schema := New(Object{Properties: ElementMap{"label": String{}}})

	for _, condition := range []string{"missing = x", "label = $missing", "label.inner = x"} {
		_, err := schema.Match(mapof.Any{"label": "x"}, exp.Parse(condition))
		require.Error(t, err, condition)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err), condition)
	}
}

// TestMatch_NilExpression proves that a nil expression is an error, not a panic
func TestMatch_NilExpression(t *testing.T) {

	schema := New(Object{Properties: ElementMap{"label": String{}}})

	match, err := schema.Match(mapof.Any{"label": "x"}, nil)
	require.Error(t, err)
	require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
	require.False(t, match)
}
