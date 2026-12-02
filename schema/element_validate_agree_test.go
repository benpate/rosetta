package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/null"
	"github.com/stretchr/testify/require"
)

// TestElementValidate_AgreesWithLiveValidators pins the four places where the per-element
// Validate methods gave a different answer from the validators that Schema uses
func TestElementValidate_AgreesWithLiveValidators(t *testing.T) {

	requireAgree := func(t *testing.T, elementErr error, liveErr error) {
		t.Helper()
		require.Equal(t, liveErr == nil, elementErr == nil, "element: %v, live: %v", elementErr, liveErr)

		if elementErr != nil {
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(elementErr))
		}
	}

	t.Run("integer MultipleOf zero", func(t *testing.T) {
		element := Integer{MultipleOf: null.NewInt64(0)}
		_, _, liveErr := validate_Integer(element, 7)

		require.NotPanics(t, func() {
			requireAgree(t, element.Validate(7), liveErr)
		})
	})

	t.Run("number MultipleOf decimal", func(t *testing.T) {
		element := Number{MultipleOf: null.NewFloat(0.1)}

		for _, value := range []float64{0.3, 0.7, 0.35} {
			_, _, liveErr := validate_Number(element, value)
			requireAgree(t, element.Validate(value), liveErr)
		}
	})

	t.Run("string Pattern", func(t *testing.T) {
		element := String{Pattern: "^[0-9]+$"}

		for _, value := range []string{"abc", "123"} {
			_, _, liveErr := validate_String(element, value)
			requireAgree(t, element.Validate(value), liveErr)
		}
	})

	t.Run("string Required after format", func(t *testing.T) {
		element := String{Format: "html", Required: true}

		// The html format removes a script element whole, which leaves nothing
		_, _, liveErr := validate_String(element, "<script>alert(1)</script>")
		require.Error(t, liveErr)
		requireAgree(t, element.Validate("<script>alert(1)</script>"), liveErr)

		_, _, liveErr = validate_String(element, "text")
		requireAgree(t, element.Validate("text"), liveErr)
	})
}
