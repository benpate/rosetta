package mapof

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestIsZeroValue_AbsentStruct proves that an absent property is a zero value, whatever type
// the map holds.
func TestIsZeroValue_AbsentStruct(t *testing.T) {

	type item struct {
		Name string
	}

	object := Object[item]{"present": {Name: "a"}}
	require.True(t, object.IsZeroValue("absent"))
	require.False(t, object.IsZeroValue("present"))

	matchable := Matchable[testMatcher]{"present": {Name: "a"}}
	require.True(t, matchable.IsZeroValue("absent"))
	require.False(t, matchable.IsZeroValue("present"))

	// A scalar type behaves as it did before
	text := Object[string]{"empty": "", "full": "a"}
	require.True(t, text.IsZeroValue("absent"))
	require.True(t, text.IsZeroValue("empty"))
	require.False(t, text.IsZeroValue("full"))
}
