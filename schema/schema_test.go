package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/exp"
	"github.com/davecgh/go-spew/spew"
	"github.com/stretchr/testify/require"
)

func TestSchemaMatch(t *testing.T) {

	value := newTestStructA()
	schema := New(testStructA_Schema())

	match, err := schema.Match(value, exp.Predicate{
		Field:    "active",
		Operator: exp.OperatorEqual,
		Value:    true,
	})

	require.NoError(t, err)
	require.True(t, match)

	match, err = schema.Match(value, exp.Predicate{
		Field:    "name",
		Operator: exp.OperatorEqual,
		Value:    "John Connor",
	})
	require.NoError(t, err)
	require.True(t, match)

	match, err = schema.Match(value, exp.Predicate{
		Field:    "name",
		Operator: exp.OperatorNotEqual,
		Value:    "Sarah Connor",
	})
	require.True(t, match)
	require.NoError(t, err)
}

func TestSchemaMatchError(t *testing.T) {

	value := newTestStructA()
	schema := New(testStructA_Schema())

	match, err := schema.Match(value, exp.Predicate{
		Field:    "missing_property",
		Operator: exp.OperatorEqual,
		Value:    "Sarah Connor",
	})
	require.Error(t, err)
	require.False(t, match)
}

// TestSchemaValidateRequiredIf proves that a required-if field is refused only while its condition
// holds, and that the error names the condition
func TestSchemaValidateRequiredIf(t *testing.T) {

	spew.Config.DisableMethods = true

	value := newTestStructA()
	schema := New(testStructA_Schema())

	// The condition "name is Aethelflad" is false, so the empty optional field passes
	require.NoError(t, Validate(schema, &value))

	// The condition is true and the field is empty
	value.Name = "Aethelflad"
	err := Validate(schema, &value)
	require.Error(t, err)
	require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
	require.Equal(t, "Field: optional is required based on condition: name is Aethelflad", derp.RootMessage(err))

	// The condition is true and the field is present
	value.Optional = "present"
	require.NoError(t, Validate(schema, &value))
}
