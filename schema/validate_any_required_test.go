package schema

import (
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// testAnyField is a struct whose GetPointer hands back a pointer to an `any` field
type testAnyField struct{ Value any }

func (r *testAnyField) GetPointer(name string) (any, bool) {

	if name == "value" {
		return &r.Value, true
	}

	return nil, false
}

// TestValidateAny_Required checks that a required Any refuses a present but empty value, with the
// same test its required-if applies, and that an optional Any still accepts anything.
func TestValidateAny_Required(t *testing.T) {

	required := New(Object{Properties: ElementMap{"value": Any{Required: true}}})
	optional := New(Object{Properties: ElementMap{"value": Any{}}})
	conditional := New(Object{Properties: ElementMap{"on": String{}, "value": Any{RequiredIf: "on is yes"}}})

	refused := func(t *testing.T, err error) {
		require.Error(t, err)
		require.Equal(t, 422, derp.ErrorCode(err))
		require.Contains(t, derp.RootMessage(err), "Value is required")
	}

	t.Run("empty values are refused", func(t *testing.T) {
		for _, empty := range []any{nil, "", 0, false} {
			refused(t, required.Validate(mapof.Any{"value": empty}))
			refused(t, required.Set(&mapof.Any{}, "value", empty))
			require.NoError(t, optional.Validate(mapof.Any{"value": empty}))
		}
	})

	t.Run("present values are accepted", func(t *testing.T) {
		for _, present := range []any{"x", 1, true, mapof.Any{"k": 1}, sliceof.Any{"a"}} {
			require.NoError(t, required.Validate(mapof.Any{"value": present}))
			require.NoError(t, required.Set(&mapof.Any{}, "value", present))
		}
	})

	t.Run("struct field", func(t *testing.T) {
		refused(t, required.Validate(&testAnyField{}))
		require.NoError(t, required.Validate(&testAnyField{Value: "x"}))
		require.NoError(t, optional.Validate(&testAnyField{}))
	})

	t.Run("root", func(t *testing.T) {
		refused(t, New(Any{Required: true}).Validate(nil))
		require.NoError(t, New(Any{Required: true}).Validate("x"))
		require.NoError(t, New(Any{}).Validate(nil))
	})

	t.Run("required and required-if agree", func(t *testing.T) {
		for _, value := range []any{nil, "", 0, false, mapof.Any{}, sliceof.Any{}, "x", 1, true, mapof.Any{"k": 1}, sliceof.Any{"a"}} {
			byRequired := required.Validate(mapof.Any{"value": value}) != nil
			byCondition := conditional.Validate(mapof.Any{"on": "yes", "value": value}) != nil
			require.Equal(t, byCondition, byRequired, "%#v", value)
		}
	})
}
