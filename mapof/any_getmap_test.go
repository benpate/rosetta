package mapof

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAny_MapGetters_ReadEveryMapType confirms that the five map getters each read one
// stored map, whatever map type it was stored as.
func TestAny_MapGetters_ReadEveryMapType(t *testing.T) {

	inner := Any{"k": "v"}
	typed := map[string]int{"k": 1}

	inputs := map[string]any{
		"mapof.Any":         inner,
		"map[string]any":    map[string]any{"k": "v"},
		"*mapof.Any":        &inner,
		"mapof.String":      String{"k": "v"},
		"map[string]string": map[string]string{"k": "v"},
		"mapof.Int":         Int{"k": 1},
		"map[string]int":    typed,
		"*map[string]int":   &typed,
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			m := Any{"x": input}

			require.Len(t, m.GetMap("x"), 1)
			require.Len(t, m.GetMapOfAny("x"), 1)
			require.Len(t, m.GetMapOfString("x"), 1)
			require.Len(t, m.GetSliceOfMap("x"), 1)
			require.Len(t, m.GetSliceOfPlainMap("x"), 1)

			require.Len(t, m.GetSliceOfMap("x")[0], 1)
			require.Len(t, m.GetSliceOfPlainMap("x")[0], 1)
		})
	}
}

// TestAny_GetMapOfString_DecodedJSON confirms that a map decoded from JSON reads as a map
// of strings, and that a value that is not a string is converted to one.
func TestAny_GetMapOfString_DecodedJSON(t *testing.T) {

	decoded := NewAny()
	require.NoError(t, json.Unmarshal([]byte(`{"Plaintext":{"k":"v","n":1,"b":true}}`), &decoded))

	require.Equal(t, String{"k": "v", "n": "1", "b": "true"}, decoded.GetMapOfString("Plaintext"))
	require.Equal(t, Any{"k": "v", "n": float64(1), "b": true}, decoded.GetMapOfAny("Plaintext"))
}

// TestAny_MapGetters_NotAMap confirms that a value that is not a map reads as an empty,
// non-nil result from every map getter.
func TestAny_MapGetters_NotAMap(t *testing.T) {

	inputs := map[string]any{
		"nil":           nil,
		"string":        "text",
		"int":           42,
		"list":          []string{"a", "b"},
		"nil *Any":      (*Any)(nil),
		"nil plain map": map[string]any(nil),
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			m := Any{"x": input}

			require.NotNil(t, m.GetMapOfAny("x"))
			require.Empty(t, m.GetMapOfAny("x"))
			require.NotNil(t, m.GetMapOfString("x"))
			require.Empty(t, m.GetMapOfString("x"))
		})
	}

	// A missing key reads the same way
	require.NotNil(t, Any{}.GetMapOfAny("missing"))
	require.NotNil(t, Any{}.GetMapOfString("missing"))
	require.Empty(t, Any{}.GetSliceOfMap("missing"))
	require.Empty(t, Any{}.GetSliceOfPlainMap("missing"))
}

// TestAny_GetMapOfAny_SharesTheStoredMap confirms that a stored mapof.Any or map[string]any
// is returned as it is, so a write into the result reaches the parent.
func TestAny_GetMapOfAny_SharesTheStoredMap(t *testing.T) {

	m := Any{"a": Any{}, "b": map[string]any{}}

	m.GetMapOfAny("a")["k"] = "v"
	m.GetMap("b")["k"] = "v"

	require.Equal(t, Any{"k": "v"}, m["a"])
	require.Equal(t, map[string]any{"k": "v"}, m["b"])
}
