package translate

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// TestForEach_DottedKey pins that forEach reads the value of a map key that contains a dot,
// and never the value at the path that the key spells
func TestForEach_DottedKey(t *testing.T) {

	rules, err := NewFromJSON(`[
		{"target": "links", "forEach": "links", "rules": [
			{"target": "label", "path": "key"},
			{"target": "href", "path": "value"}
		]}
	]`)
	require.NoError(t, err)

	sourceSchemas := map[string]schema.Schema{
		"wildcard": schema.New(schema.Object{Properties: schema.ElementMap{
			"links": schema.Object{Wildcard: schema.String{}},
		}}),
		"any": schema.New(schema.Object{Wildcard: schema.Any{}}),
	}

	sources := map[string]any{
		"mapof.Any":    mapof.Any{"example.com": "https://example.com/a", "plain": "https://plain.example/b"},
		"mapof.String": mapof.String{"example.com": "https://example.com/a", "plain": "https://plain.example/b"},
	}

	for schemaName, sourceSchema := range sourceSchemas {
		for sourceName, links := range sources {
			t.Run(schemaName+"/"+sourceName, func(t *testing.T) {
				target := mapof.Any{}
				source := mapof.Any{"links": links}

				require.NoError(t, rules.Execute(sourceSchema, source, activityStreamSchema(), &target))
				require.ElementsMatch(t, sliceof.Object[mapof.Any]{
					{"label": "example.com", "href": "https://example.com/a"},
					{"label": "plain", "href": "https://plain.example/b"},
				}, *target["links"].(*sliceof.Object[mapof.Any]))
			})
		}
	}

	// A dotted key is never read as a path into a neighbouring key
	t.Run("not a path", func(t *testing.T) {
		target := mapof.Any{}
		source := mapof.Any{"links": mapof.Any{
			"a":   mapof.Any{"b": "WRONG"},
			"a.b": "https://right.example",
		}}

		require.NoError(t, rules.Execute(sourceSchemas["any"], source, activityStreamSchema(), &target))
		require.Contains(t, *target["links"].(*sliceof.Object[mapof.Any]), mapof.Any{"label": "a.b", "href": "https://right.example"})
	})
}
