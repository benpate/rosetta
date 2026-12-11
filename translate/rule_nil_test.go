package translate

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// TestRule_NilAndEmpty confirms that a zero Rule and a nil *Rule return errors or empty results,
// and never panic
func TestRule_NilAndEmpty(t *testing.T) {

	anySchema := schema.New(schema.Any{})

	t.Run("a zero Rule refuses to execute", func(t *testing.T) {
		err := Rule{}.Execute(anySchema, mapof.Any{}, anySchema, &mapof.Any{})
		require.Error(t, err)
	})

	t.Run("a nil Rule marshals as empty", func(t *testing.T) {
		var rule *Rule

		encoded, err := rule.MarshalJSON()
		require.NoError(t, err)
		require.Equal(t, "null", string(encoded))
		require.Empty(t, rule.MarshalMap())
	})

	t.Run("a nil Rule refuses to unmarshal", func(t *testing.T) {
		var rule *Rule

		require.Error(t, rule.UnmarshalJSON([]byte(`{"target":"a","value":"b"}`)))
		require.Error(t, rule.UnmarshalMap(mapof.Any{"target": "a", "value": "b"}))
	})
}
