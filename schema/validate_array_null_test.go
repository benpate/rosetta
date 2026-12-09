package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestValidateArray_Null confirms that a nil value (JSON `null`) under an Array is a list with no
// items: accepted when optional, and a validation error when required or below a minimum length
func TestValidateArray_Null(t *testing.T) {

	build := func(tags Array) Schema {
		return New(Object{Properties: ElementMap{"name": String{}, "tags": tags}})
	}

	// An optional Array accepts null from every entry point
	{
		optional := build(Array{Items: String{}})

		value := mapof.Any{"tags": nil}
		require.NoError(t, optional.Validate(&value))

		rewrites, err := optional.Normalize(&value)
		require.NoError(t, err)
		require.Empty(t, rewrites)

		require.NoError(t, optional.Set(&value, "tags", nil))
		require.NoError(t, optional.SetAll(&value, map[string]any{"tags": nil}))
		require.Nil(t, value["tags"])
	}

	// A required Array refuses null as the client's mistake, not the server's
	{
		required := build(Array{Items: String{}, Required: true})

		value := mapof.Any{"tags": nil}
		err := required.Validate(&value)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
		require.Equal(t, "Array value is required", derp.RootMessage(err))

		_, err = required.Normalize(&value)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))

		err = required.Set(&value, "tags", nil)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
	}

	// A minimum length counts null as no items
	{
		minimum := build(Array{Items: String{}, MinLength: 1})

		value := mapof.Any{"tags": nil}
		err := minimum.Validate(&value)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
		require.Equal(t, "Minimum array length is 1", derp.RootMessage(err))
	}

	// A required-if condition reads null as an empty list, where it used to be a 500 either way
	{
		conditional := build(Array{Items: String{}, RequiredIf: "name is x"})

		value := mapof.Any{"name": "x", "tags": nil}
		err := conditional.Validate(&value)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
		require.Equal(t, "Field: tags is required based on condition: name is x", derp.RootMessage(err))

		value = mapof.Any{"name": "y", "tags": nil}
		require.NoError(t, conditional.Validate(&value))
	}
}
