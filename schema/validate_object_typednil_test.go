package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestValidateObject_TypedNil pins that a nil pointer to a map is treated as JSON null is:
// an optional Object accepts it, and a required Object refuses it, without a panic
func TestValidateObject_TypedNil(t *testing.T) {

	shapes := map[string]Object{
		"named":    {Properties: ElementMap{"name": String{MaxLength: 4}}},
		"wildcard": {Wildcard: String{MaxLength: 4}},
	}

	for name, shape := range shapes {
		t.Run(name+"/optional", func(t *testing.T) {
			s := New(shape)
			var value *mapof.Any

			require.NotPanics(t, func() {
				_, err := s.Validate(value)
				require.NoError(t, err)

				rewrites, err := s.Normalize(value)
				require.NoError(t, err)
				require.Empty(t, rewrites)
			})
		})

		t.Run(name+"/required", func(t *testing.T) {
			required := shape
			required.Required = true
			s := New(required)
			var value *mapof.Any

			require.NotPanics(t, func() {
				_, err := s.Validate(value)
				require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))

				_, err = s.Normalize(value)
				require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
			})
		})

		t.Run(name+"/nested", func(t *testing.T) {
			s := New(Object{Properties: ElementMap{"child": shape}})
			var child *mapof.Any
			value := mapof.Any{"child": child}

			require.NotPanics(t, func() {
				_, err := s.Validate(&value)
				require.NoError(t, err)
			})
		})

		t.Run(name+"/set", func(t *testing.T) {
			s := New(shape)
			var value *mapof.Any

			require.NotPanics(t, func() {
				err := s.Set(value, "name", "ok")
				require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err), "there is nowhere to store the value")
			})
		})
	}
}
