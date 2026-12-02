package mapof

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAny_SingleObjectIsAListOfOne proves that one object, in the form JSON decoding produces,
// reads as a list holding that object.
func TestAny_SingleObjectIsAListOfOne(t *testing.T) {

	decoded := NewAny()
	require.NoError(t, json.Unmarshal([]byte(`{"items":{"k":"v"}}`), &decoded))
	require.IsType(t, map[string]any{}, decoded["items"])

	inputs := map[string]Any{
		"decoded":   decoded,
		"plain map": {"items": map[string]any{"k": "v"}},
		"Any":       {"items": Any{"k": "v"}},
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, []Any{{"k": "v"}}, input.GetSliceOfMap("items"))
			require.Equal(t, []map[string]any{{"k": "v"}}, input.GetSliceOfPlainMap("items"))
		})
	}

	// A missing property is still an empty list
	require.Empty(t, decoded.GetSliceOfMap("missing"))
	require.Empty(t, decoded.GetSliceOfPlainMap("missing"))
}
