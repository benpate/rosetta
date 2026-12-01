package schema

import (
	"math"
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/null"
	"github.com/stretchr/testify/require"
)

// TestClampThenCheck pins that MultipleOf and Enum are checked against the clamped value, so
// that Set never stores a value that Validate then refuses
func TestClampThenCheck(t *testing.T) {

	s := New(Object{Properties: ElementMap{
		"intMultiple":   Integer{Minimum: null.NewInt64(5), MultipleOf: null.NewInt64(2)},
		"intEnum":       Integer{Maximum: null.NewInt64(3), Enum: []int{2, 4}},
		"intFits":       Integer{Minimum: null.NewInt64(4), Maximum: null.NewInt64(8), MultipleOf: null.NewInt64(4)},
		"floatMultiple": Number{Minimum: null.NewFloat(5), MultipleOf: null.NewFloat(2)},
		"floatEnum":     Number{Maximum: null.NewFloat(3), Enum: []float64{2, 4}},
		"floatFits":     Number{Minimum: null.NewFloat(4), Maximum: null.NewFloat(8), MultipleOf: null.NewFloat(4)},
	}})

	refused := map[string]any{
		"intMultiple":   2,
		"intEnum":       4,
		"floatMultiple": 2.0,
		"floatEnum":     4.0,
	}

	for path, input := range refused {
		t.Run(path, func(t *testing.T) {
			value := mapof.NewAny()
			err := s.Set(&value, path, input)
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err), "the clamped value breaks a rule, so it is not stored")
			require.Empty(t, value)
		})
	}

	// A clamped value that satisfies every rule is stored, and passes Validate
	stored := map[string]any{
		"intFits":   100,
		"floatFits": math.Inf(1),
	}

	for path, input := range stored {
		t.Run(path, func(t *testing.T) {
			value := mapof.NewAny()
			require.NoError(t, s.Set(&value, path, input))
			require.EqualValues(t, 8, value[path])

			_, err := s.Validate(&value)
			require.NoError(t, err)
		})
	}

	// An infinity clamped to a limit is still checked
	value := mapof.NewAny()
	err := s.Set(&value, "floatMultiple", math.Inf(-1))
	require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
}
