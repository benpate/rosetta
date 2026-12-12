package sliceof

import (
	"testing"

	"github.com/benpate/derp"
	"github.com/stretchr/testify/require"
)

// TestSetValue_WrongTypeIsBadRequest proves that every list of maps or objects refuses a value of
// the wrong type with the same code
func TestSetValue_WrongTypeIsBadRequest(t *testing.T) {

	mapOfAny := MapOfAny{}
	mapOfString := MapOfString{}
	object := Object[string]{}

	require.True(t, derp.IsBadRequest(mapOfAny.SetValue("nope")))
	require.True(t, derp.IsBadRequest(mapOfString.SetValue("nope")))
	require.True(t, derp.IsBadRequest(object.SetValue("nope")))
}
