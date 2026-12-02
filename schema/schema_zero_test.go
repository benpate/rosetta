package schema

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/exp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestSchema_ZeroValue pins that no method of a Schema with no Element panics
func TestSchema_ZeroValue(t *testing.T) {

	var s Schema
	value := mapof.Any{"name": "value"}

	require.NotPanics(t, func() {

		_, err := s.Get(&value, "name")
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
		require.Equal(t, "Schema must not be nil", derp.RootMessage(err))

		matched, err := s.Match(&value, exp.Equal("name", "value"))
		require.False(t, matched)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))

		require.Empty(t, s.AllProperties())

		err = s.ValidateRequiredIf(&value)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))

		// The methods that were already guarded, and the ones built on them
		_, err = s.Validate(&value)
		require.Error(t, err)

		_, err = s.Normalize(&value)
		require.Error(t, err)

		require.Error(t, s.Set(&value, "name", "other"))
		require.Error(t, s.SetAll(&value, mapof.Any{"name": "other"}))
		require.Error(t, s.SetURLValues(&value, url.Values{"name": []string{"other"}}))
		require.Error(t, s.Append(&value, "name", "other"))
		require.False(t, s.Remove(&value, "missing.name"))
		require.NoError(t, s.ValidateFormats())

		_, ok := s.GetElement("name")
		require.False(t, ok)
	})

	require.Equal(t, mapof.Any{"name": "value"}, value, "nothing is written")
}
