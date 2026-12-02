package translate

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// TestCondition_FromMapUsesFuncmap pins that an `if` rule read from a map parses its condition
// with the funcmap, as Condition() does, so both forms of one rule behave alike
func TestCondition_FromMapUsesFuncmap(t *testing.T) {

	condition := `{{hasPrefix .url "https"}}`

	fromMap, err := NewFromMap(map[string]any{
		"if":   condition,
		"then": []map[string]any{{"value": "secure", "target": "result"}},
		"else": []map[string]any{{"value": "plain", "target": "result"}},
	})

	require.NoError(t, err, "a funcmap helper is defined when the rule is loaded")

	fromCode := New(Condition(
		condition,
		[]Rule{Value("secure", "result")},
		[]Rule{Value("plain", "result")},
	))

	anySchema := schema.New(schema.Object{Wildcard: schema.Any{}})

	for url, expected := range map[string]string{"https://example.com": "secure", "http://example.com": "plain"} {
		for name, pipeline := range map[string]Pipeline{"map": fromMap, "code": fromCode} {
			source := mapof.Any{"url": url}
			target := mapof.NewAny()

			require.NoError(t, pipeline.Execute(anySchema, source, anySchema, &target), name)
			require.Equal(t, expected, target["result"], "%s: %s", name, url)
		}
	}
}
