package sliceof

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestLast_EmptyList proves that every sliceof type reports the key "last" as absent on an
// empty list, and as present on a list that holds an item.
func TestLast_EmptyList(t *testing.T) {

	text, ok := String{}.GetStringOK("last")
	require.False(t, ok)
	require.Equal(t, "", text)

	integer, ok := Int{}.GetIntOK("last")
	require.False(t, ok)
	require.Equal(t, 0, integer)

	float, ok := Float{}.GetFloatOK("last")
	require.False(t, ok)
	require.Equal(t, 0.0, float)

	// The types that already agreed
	_, ok = Any{}.GetAnyOK("last")
	require.False(t, ok)

	_, ok = MapOfAny{}.GetAnyOK("last")
	require.False(t, ok)

	_, ok = MapOfString{}.GetAnyOK("last")
	require.False(t, ok)

	_, ok = Object[string]{}.GetAnyOK("last")
	require.False(t, ok)

	// A list that holds an item still has a last one, even when it is a zero value
	text, ok = String{"a", ""}.GetStringOK("last")
	require.True(t, ok)
	require.Equal(t, "", text)

	integer, ok = Int{1, 2}.GetIntOK("last")
	require.True(t, ok)
	require.Equal(t, 2, integer)

	float, ok = Float{1, 2.5}.GetFloatOK("last")
	require.True(t, ok)
	require.Equal(t, 2.5, float)
}
