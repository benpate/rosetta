package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestValidateObject_DoublePointerRefused pins that a pointer to a pointer is refused by named
// and wildcard Objects alike, even when the map itself is valid
func TestValidateObject_DoublePointerRefused(t *testing.T) {

	schemas := map[string]Schema{
		"named":    New(Object{Properties: ElementMap{"name": String{MaxLength: 4}}}),
		"wildcard": New(Object{Wildcard: String{MaxLength: 4}}),
	}

	for name, s := range schemas {
		t.Run(name, func(t *testing.T) {

			// One pointer is the control
			_, err := s.Validate(&mapof.Any{"name": "ok"})
			require.NoError(t, err)

			pointer := &mapof.Any{"name": "ok"}

			_, err = s.Validate(&pointer)
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
			require.Equal(t, "Expected a map, found a single value", derp.RootMessage(err))

			_, err = s.Normalize(&pointer)
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))

			err = s.Set(&pointer, "name", "ok")
			require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))

			err = s.SetAll(&pointer, mapof.Any{"name": "ok"})
			require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))

			require.Equal(t, mapof.Any{"name": "ok"}, *pointer, "a refused value is left alone")
		})
	}
}
