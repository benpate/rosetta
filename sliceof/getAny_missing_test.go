package sliceof

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestGetAny_MissingIsNil proves that a key naming no item returns an untyped nil, where "last"
// and "next" used to return a typed zero value that compares unequal to nil.
func TestGetAny_MissingIsNil(t *testing.T) {

	type anyGetter interface {
		GetAny(string) any
		GetAnyOK(string) (any, bool)
	}

	empty := map[string]anyGetter{
		"MapOfAny":    MapOfAny{},
		"MapOfString": MapOfString{},
		"Object":      Object[string]{},
		"Any":         Any{},
	}

	for name, list := range empty {
		for _, key := range []string{"last", "next", "0", "bogus"} {
			t.Run(name+" "+key, func(t *testing.T) {
				require.True(t, list.GetAny(key) == nil)

				value, ok := list.GetAnyOK(key)
				require.False(t, ok)
				require.True(t, value == nil)
			})
		}
	}

	// "next" names no item on a list that holds some, and "last" still finds one
	filled := map[string]struct {
		list anyGetter
		last any
	}{
		"MapOfAny":    {MapOfAny{{"a": 1}, {"b": 2}}, mapof.Any{"b": 2}},
		"MapOfString": {MapOfString{{"a": "1"}, {"b": "2"}}, mapof.String{"b": "2"}},
		"Object":      {Object[string]{"a", "b"}, "b"},
	}

	for name, test := range filled {
		t.Run(name+" filled", func(t *testing.T) {
			require.True(t, test.list.GetAny("next") == nil)

			value, ok := test.list.GetAnyOK("last")
			require.True(t, ok)
			require.Equal(t, test.last, value)
		})
	}
}
