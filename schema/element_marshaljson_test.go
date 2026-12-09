package schema

import (
	"encoding/json"
	"testing"

	"github.com/benpate/rosetta/null"
	"github.com/stretchr/testify/require"
)

// marshalJSONHolder stands in for a record that stores a schema element in a typed field
type marshalJSONHolder struct {
	Items Element `json:"items"`
	Name  String  `json:"name"`
}

func TestElement_MarshalJSON(t *testing.T) {

	elements := map[string]Element{
		"any":     Any{Required: true, RequiredIf: "x is y"},
		"array":   Array{Items: Integer{Minimum: null.NewInt64(1)}, MinLength: 1, MaxLength: 4, Required: true},
		"boolean": Boolean{Default: null.NewBool(true), Required: true},
		"integer": Integer{Default: null.NewInt64(2), Minimum: null.NewInt64(1), Maximum: null.NewInt64(9), BitSize: 32, Enum: []int{2, 4}},
		"number":  Number{Default: null.NewFloat(1.5), Maximum: null.NewFloat(9), BitSize: 64, Required: true},
		"object":  Object{Properties: ElementMap{"a": String{MaxLength: 3}, "b": Boolean{}}, Wildcard: Any{}, RequiredIf: "a is b"},
		"string":  String{Default: "d", MinLength: 1, MaxLength: 3, Enum: []string{"d", "e"}, Format: "lowercase", Pattern: "^[a-z]+$", Required: true},
	}

	for name, element := range elements {
		t.Run(name, func(t *testing.T) {

			// A direct marshal is the same JSON that MarshalMap gives, and names its type
			direct, err := json.Marshal(element)
			require.NoError(t, err)

			viaMap, err := json.Marshal(element.MarshalMap())
			require.NoError(t, err)
			require.JSONEq(t, string(viaMap), string(direct))
			require.Contains(t, string(direct), `"type":"`+name+`"`)

			// What was marshaled reads back as the element that was written
			parsed, err := UnmarshalJSON(direct)
			require.NoError(t, err)
			require.Equal(t, element, parsed)
		})
	}

	t.Run("record", func(t *testing.T) {
		holder := marshalJSONHolder{Items: Array{Items: String{}}, Name: String{MaxLength: 3}}
		data, err := json.Marshal(holder)
		require.NoError(t, err)
		require.JSONEq(t, `{"items":{"type":"array","items":{"type":"string","required":false},"minLength":0,"maxLength":0,"required":false,"required-if":""},"name":{"type":"string","maxLength":3,"required":false}}`, string(data))
	})
}
