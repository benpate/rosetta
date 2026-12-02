package translate

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// TestPath_NilSource pins that a `path` rule treats a source that holds nil as it treats a
// missing one: it writes an empty value, and the rules after it still run
func TestPath_NilSource(t *testing.T) {

	anySchema := schema.New(schema.Object{Wildcard: schema.Any{}})
	pipeline := New(Path("a", "b"), Value("after", "c"))

	sources := map[string]mapof.Any{
		"missing": {},
		"nil":     {"a": nil},
	}

	for name, source := range sources {
		t.Run(name, func(t *testing.T) {
			target := mapof.NewAny()

			require.NoError(t, pipeline.Execute(anySchema, source, anySchema, &target))
			require.Equal(t, mapof.Any{"b": "", "c": "after"}, target)
		})
	}

	// A source that holds a value is still copied
	target := mapof.NewAny()
	require.NoError(t, pipeline.Execute(anySchema, mapof.Any{"a": "value"}, anySchema, &target))
	require.Equal(t, mapof.Any{"b": "value", "c": "after"}, target)
}
