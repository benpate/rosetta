package schema

import (
	"encoding/json"
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// plainListSchema describes a list of objects, a single object, and a list of lists
func plainListSchema() Schema {

	item := Object{Properties: ElementMap{"x": String{}}}

	return New(Object{Properties: ElementMap{
		"rows": Array{Items: item},
		"one":  item,
		"grid": Array{Items: Array{Items: String{}}},
	}})
}

// plainListDocuments returns the same document as JSON decodes it, and as built from rosetta types
func plainListDocuments(t *testing.T) map[string]mapof.Any {

	decoded := mapof.NewAny()
	require.NoError(t, json.Unmarshal([]byte(`{"rows":[{"x":"a"}],"one":{"x":"a"},"grid":[["a"]]}`), &decoded))

	return map[string]mapof.Any{
		"decoded": decoded,
		"rosetta": {
			"rows": []any{mapof.Any{"x": "a"}},
			"one":  mapof.Any{"x": "a"},
			"grid": []any{[]any{"a"}},
		},
	}
}

// TestGet_ThroughPlainListItem confirms that Get reads a value inside a list item that is a
// plain map or a plain list, as JSON decoding produces.
func TestGet_ThroughPlainListItem(t *testing.T) {

	s := plainListSchema()

	for name, document := range plainListDocuments(t) {
		t.Run(name, func(t *testing.T) {

			for _, path := range []string{"one.x", "rows.0.x", "grid.0.0"} {
				value, err := s.Get(&document, path)
				require.NoError(t, err, path)
				require.Equal(t, "a", value, path)
			}

			// A read past the end of either list is still the zero value
			value, err := s.Get(&document, "rows.1.x")
			require.NoError(t, err)
			require.Equal(t, "", value)

			value, err = s.Get(&document, "grid.0.1")
			require.NoError(t, err)
			require.Equal(t, "", value)

			require.NoError(t, s.Validate(&document))
		})
	}
}

// TestSet_ThroughPlainListItem confirms that Set writes a value inside a list item that is a
// plain map or a plain list, and that the item keeps the type it was stored as.
func TestSet_ThroughPlainListItem(t *testing.T) {

	s := plainListSchema()

	for name, document := range plainListDocuments(t) {
		t.Run(name, func(t *testing.T) {

			rowType := document["rows"].([]any)[0]
			gridType := document["grid"].([]any)[0]

			for _, path := range []string{"one.x", "rows.0.x", "grid.0.0"} {
				require.NoError(t, s.Set(&document, path, "z"), path)

				value, err := s.Get(&document, path)
				require.NoError(t, err, path)
				require.Equal(t, "z", value, path)
			}

			require.IsType(t, rowType, document["rows"].([]any)[0])
			require.IsType(t, gridType, document["grid"].([]any)[0])

			// An inner list that grows is stored back in its parent
			require.NoError(t, s.Set(&document, "grid.0.1", "y"))
			require.Len(t, document["grid"].([]any)[0], 2)

			value, err := s.Get(&document, "grid.0.1")
			require.NoError(t, err)
			require.Equal(t, "y", value)

			// A new item past the end of the list is created
			require.NoError(t, s.Set(&document, "rows.1.x", "new"))
			require.Len(t, document["rows"], 2)

			require.NoError(t, s.Validate(&document))
		})
	}
}

// TestSet_ThroughPlainListItem_Refusals confirms that a write the schema does not allow is
// still refused beneath a plain item, and changes nothing.
func TestSet_ThroughPlainListItem_Refusals(t *testing.T) {

	s := plainListSchema()
	document := plainListDocuments(t)["decoded"]
	require.NotNil(t, document)

	require.Error(t, s.Set(&document, "rows.0.missing", "z"))
	require.Error(t, s.Set(&document, "rows.0.x.deeper", "z"))
	require.Equal(t, map[string]any{"x": "a"}, document["rows"].([]any)[0])

	// A nil map as a list item is created, as a missing item is
	document["rows"] = []any{map[string]any(nil)}
	require.NoError(t, s.Set(&document, "rows.0.x", "z"))

	value, err := s.Get(&document, "rows.0.x")
	require.NoError(t, err)
	require.Equal(t, "z", value)
}
