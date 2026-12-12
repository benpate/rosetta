package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

func TestIsRegisteredFormat(t *testing.T) {

	for _, registered := range []string{"url", "uri", "no-html", "token", "in", "webfinger"} {
		require.True(t, IsRegisteredFormat(registered), registered)
	}

	for _, unregistered := range []string{"", "bogus", "URL", "no html"} {
		require.False(t, IsRegisteredFormat(unregistered), unregistered)
	}
}

func TestValidateFormats(t *testing.T) {

	// requireValid asserts that every format name in the schema resolves.
	requireValid := func(t *testing.T, element Element) {
		t.Helper()
		require.Nil(t, New(element).ValidateFormats())
	}

	// requireInvalid asserts that at least one format name fails to resolve.
	requireInvalid := func(t *testing.T, element Element) {
		t.Helper()
		require.NotNil(t, New(element).ValidateFormats())
	}

	t.Run("EmptySchema", func(t *testing.T) {
		require.Nil(t, Schema{}.ValidateFormats())
	})

	t.Run("StringFormats", func(t *testing.T) {
		requireValid(t, String{})                             // empty format selects the no-html default
		requireValid(t, String{Format: " "})                  // whitespace-only behaves like empty
		requireValid(t, String{Format: "url"})                // single format
		requireValid(t, String{Format: "token in=red,green"}) // multiple formats with a parameter
		requireValid(t, String{Format: "url "})               // trailing space is skipped by the runtime
		requireInvalid(t, String{Format: "bogus"})            // unknown name
		requireInvalid(t, String{Format: "url bogus"})        // unknown name after a valid one
		requireInvalid(t, String{Format: "URL"})              // format names are case-sensitive
		requireInvalid(t, String{Format: "bogus=with-value"}) // unknown name with a parameter
	})

	t.Run("NestedElements", func(t *testing.T) {

		valid := Object{
			Properties: ElementMap{
				"link":  String{Format: "url"},
				"count": Integer{},
				"tags":  Array{Items: String{Format: "token"}},
				"child": Object{
					Properties: ElementMap{
						"email": String{Format: "email"},
					},
				},
			},
		}

		requireValid(t, valid)

		requireInvalid(t, Object{Properties: ElementMap{"link": String{Format: "bogus"}}})
		requireInvalid(t, Array{Items: String{Format: "bogus"}})
		requireInvalid(t, Array{Items: Object{Properties: ElementMap{"deep": String{Format: "bogus"}}}})
		requireInvalid(t, Object{Wildcard: String{Format: "bogus"}})
	})

	t.Run("LeafElementsWithoutFormats", func(t *testing.T) {
		requireValid(t, Any{})
		requireValid(t, Boolean{})
		requireValid(t, Integer{})
		requireValid(t, Number{})
		requireValid(t, Array{}) // nil Items is tolerated
	})

	t.Run("PointerElements", func(t *testing.T) {

		requireValid(t, &String{Format: "url"})
		requireInvalid(t, &String{Format: "bogus"})
		requireInvalid(t, &Array{Items: String{Format: "bogus"}})
		requireInvalid(t, &Object{Properties: ElementMap{"link": String{Format: "bogus"}}})

		var nilString *String
		var nilArray *Array
		var nilObject *Object
		requireValid(t, nilString)
		requireValid(t, nilArray)
		requireValid(t, nilObject)
	})
}

func TestFormatNames(t *testing.T) {

	require.Empty(t, formatNames(""))
	require.Empty(t, formatNames("   "))
	require.Equal(t, []string{"url"}, formatNames("url"))
	require.Equal(t, []string{"url", "token"}, formatNames("url token"))
	require.Equal(t, []string{"in", "token"}, formatNames("in=red,green token"))
	require.Equal(t, []string{"url"}, formatNames(" url "))
}

// TestSet_RefusedByArgumentFormats confirms that a value refused by the regex, in, or notin
// format is a validation error (422) that names no pattern and no option.
func TestSet_RefusedByArgumentFormats(t *testing.T) {

	s := New(Object{Properties: ElementMap{
		"regex": String{Format: "regex=^[a-z]+$"},
		"in":    String{Format: "in=red,green"},
		"notin": String{Format: "notin=red,green"},
	}})

	refused := map[string]string{"regex": "Hello123", "in": "purple", "notin": "red"}

	for path, input := range refused {
		value := mapof.NewAny()
		err := s.Set(&value, path, input)

		require.Error(t, err, path)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err), path)
		require.NotContains(t, err.Error(), "a-z", path)
		require.NotContains(t, err.Error(), "green", path)
	}

	// The same formats accept a value that fits
	value := mapof.NewAny()
	require.NoError(t, s.Set(&value, "regex", "hello"))
	require.NoError(t, s.Set(&value, "in", "red"))
	require.NoError(t, s.Set(&value, "notin", "purple"))
}
