package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/null"
	"github.com/stretchr/testify/require"
)

// TestNormalize_SingleValue pins that Normalize never reports a rewrite of a single value, which
// it has nowhere to store
func TestNormalize_SingleValue(t *testing.T) {

	rewritten := map[string]struct {
		element Element
		value   any
	}{
		"string":  {String{MaxLength: 3}, "abcdef"},
		"integer": {Integer{Maximum: null.NewInt64(10)}, 100},
		"number":  {Number{Maximum: null.NewFloat(10)}, 100.5},
	}

	for name, test := range rewritten {
		t.Run(name, func(t *testing.T) {
			rewrites, err := New(test.element).Normalize(test.value)
			require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
			require.Empty(t, rewrites)
		})
	}

	// A single value that already conforms is accepted
	rewrites, err := New(String{MaxLength: 3}).Normalize("abc")
	require.NoError(t, err)
	require.Empty(t, rewrites)

	// A value inside a map is still rewritten in place and reported, even under an empty key
	value := mapof.Any{"": "abcdef"}
	rewrites, err = New(Object{Wildcard: String{MaxLength: 3}}).Normalize(&value)
	require.NoError(t, err)
	require.Equal(t, []string{""}, rewrites)
	require.Equal(t, "abc", value[""])
}
