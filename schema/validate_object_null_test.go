package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestValidateObject_Null confirms that a nil value (JSON `null`) under an Object with named
// properties is an absent object: accepted when optional, and a validation error when required.
func TestValidateObject_Null(t *testing.T) {

	build := func(required bool) Schema {
		return New(Object{Properties: ElementMap{
			"content": Object{Required: required, Properties: ElementMap{"x": String{Required: true}}},
		}})
	}

	// An optional Object accepts null from every entry point
	{
		optional := build(false)

		value := mapof.Any{"content": nil}
		_, err := optional.Validate(&value)
		require.NoError(t, err)

		rewrites, err := optional.Normalize(&value)
		require.NoError(t, err)
		require.Empty(t, rewrites)

		require.NoError(t, optional.Set(&value, "content", nil))
		require.NoError(t, optional.SetAll(&value, map[string]any{"content": nil}))
		require.Nil(t, value["content"])
	}

	// A required Object refuses null as the client's mistake, not the server's
	{
		required := build(true)

		value := mapof.Any{"content": nil}
		_, err := required.Validate(&value)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))

		_, err = required.Normalize(&value)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))

		err = required.Set(&value, "content", nil)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
	}
}
