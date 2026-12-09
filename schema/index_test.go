package schema

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

func TestIndex(t *testing.T) {

	{
		result, ok := Index("0", 10)
		require.Equal(t, 0, result)
		require.True(t, ok)
	}

	{
		result, ok := Index("1", 10)
		require.Equal(t, 1, result)
		require.True(t, ok)
	}

	{
		result, ok := Index("9", 10)
		require.Equal(t, 9, result)
		require.True(t, ok)
	}

	{
		result, ok := Index("10", 10)
		require.Equal(t, 9, result)
		require.False(t, ok)
	}

	{
		result, ok := Index("11", 10)
		require.Equal(t, 9, result)
		require.False(t, ok)
	}

	{
		result, ok := Index("-1", 10)
		require.Equal(t, 0, result)
		require.False(t, ok)
	}

	{
		result, ok := Index("NOT AN INTEGER", 10)
		require.Equal(t, 0, result)
		require.False(t, ok)
	}

	// A plain run of digits is the only spelling of an index
	for _, token := range []string{"+1", "01", "00", "-0", " 1", "1 ", "", "0x1", "1.0", "1e0"} {
		result, ok := Index(token, 10)
		require.Equal(t, 0, result, token)
		require.False(t, ok, token)
	}

	{
		result, ok := Index("0")
		require.Equal(t, 0, result)
		require.True(t, ok)
	}

	{
		result, ok := Index("99999999999999999999", 10)
		require.Equal(t, 0, result)
		require.False(t, ok)
	}
}

// TestIndex_OneName checks that a list item has one name under an Array, as it does beneath Any,
// so that "+1" and "01" cannot reach the item that "1" names.
func TestIndex_OneName(t *testing.T) {

	s := New(Object{Properties: ElementMap{"tags": Array{Items: String{}, MaxLength: 5}}})

	for _, key := range []string{"+1", "01", "00", "-0"} {

		value := mapof.Any{"tags": sliceof.Any{"a", "b", "c"}}
		path := "tags." + key

		_, found := s.GetElement(path)
		require.False(t, found, path)

		_, err := s.Get(value, path)
		require.Error(t, err, path)

		require.Error(t, s.Set(&value, path, "Z"), path)
		require.False(t, s.Remove(&value, path), path)
		require.Equal(t, sliceof.Any{"a", "b", "c"}, value["tags"], path)
	}

	// The plain spelling still reaches the item
	value := mapof.Any{"tags": sliceof.Any{"a", "b", "c"}}
	require.NoError(t, s.Set(&value, "tags.1", "Z"))
	require.Equal(t, sliceof.Any{"a", "Z", "c"}, value["tags"])
}
