package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/null"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// testTag is a named string type, which convert.String does not read
type testTag string

// TestValidateArray_NamedString pins that a list of a named string type is validated by its
// text, and that each rewrite is stored as the list's own type
func TestValidateArray_NamedString(t *testing.T) {

	t.Run("format", func(t *testing.T) {
		s := New(Array{Items: String{Format: "html"}})
		value := sliceof.Object[testTag]{"<script>alert(1)</script>ok", "plain"}

		rewrites, err := s.Normalize(&value)
		require.NoError(t, err)
		require.Equal(t, []string{"0"}, rewrites)
		require.Equal(t, sliceof.Object[testTag]{"ok", "plain"}, value)
	})

	t.Run("max length", func(t *testing.T) {
		s := New(Array{Items: String{MaxLength: 2}})
		value := sliceof.Object[testTag]{"toolong"}

		rewrites, err := s.Normalize(&value)
		require.NoError(t, err)
		require.Equal(t, []string{"0"}, rewrites)
		require.Equal(t, sliceof.Object[testTag]{"to"}, value)
	})

	t.Run("required", func(t *testing.T) {
		s := New(Array{Items: String{Required: true}})

		present := sliceof.Object[testTag]{"present"}
		_, err := s.Validate(&present)
		require.NoError(t, err, "a value that is present is not missing")

		empty := sliceof.Object[testTag]{""}
		_, err = s.Validate(&empty)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
	})
}

// TestValidateArray_RewriteIsStored pins that Normalize never reports a rewrite it did not store
func TestValidateArray_RewriteIsStored(t *testing.T) {

	t.Run("narrower integer", func(t *testing.T) {
		s := New(Array{Items: Integer{Maximum: null.NewInt64(10)}})
		value := sliceof.Object[int8]{100, 5}

		rewrites, err := s.Normalize(&value)
		require.NoError(t, err)
		require.Equal(t, []string{"0"}, rewrites)
		require.Equal(t, sliceof.Object[int8]{10, 5}, value)
	})

	t.Run("overflow is refused", func(t *testing.T) {
		s := New(Array{Items: Integer{Maximum: null.NewInt64(1000)}})
		value := sliceof.Object[int8]{100}

		rewrites, err := s.Normalize(&value)
		require.NoError(t, err, "a value within its limits is not rewritten")
		require.Empty(t, rewrites)
		require.Equal(t, sliceof.Object[int8]{100}, value)
	})

	t.Run("wrong family is an error", func(t *testing.T) {
		s := New(Array{Items: String{MaxLength: 2}})
		value := sliceof.Object[int]{100}

		rewrites, err := s.Normalize(&value)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
		require.Equal(t, "Rewritten value cannot be stored in this list", derp.RootMessage(err))
		require.Empty(t, rewrites)
		require.Equal(t, sliceof.Object[int]{100}, value, "the list is left alone")
	})
}

// TestConvertLossless pins the conversions a rewritten item may take to fit its list
func TestConvertLossless(t *testing.T) {

	converted, ok := convertLossless("text", testTag(""))
	require.True(t, ok)
	require.Equal(t, testTag("text"), converted)

	converted, ok = convertLossless(int64(10), int8(0))
	require.True(t, ok)
	require.Equal(t, int8(10), converted)

	_, ok = convertLossless(int64(300), int8(0))
	require.False(t, ok, "an overflow is refused")

	_, ok = convertLossless(int64(65), "")
	require.False(t, ok, "a number never becomes its character")

	_, ok = convertLossless("65", int(0))
	require.False(t, ok)

	_, ok = convertLossless(nil, "")
	require.False(t, ok)

	_, ok = convertLossless("text", nil)
	require.False(t, ok)
}
