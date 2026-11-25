package compare

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nilStringer implements Stringer with a value receiver, so calling it through a nil pointer panics.
type nilStringer struct{}

// String implements the Stringer interface.
func (nilStringer) String() string { return "7" }

// nilContainer implements ContainsInterfacer with a value receiver.
type nilContainer struct{}

// ContainsInterface implements the ContainsInterfacer interface.
func (nilContainer) ContainsInterface(any) bool { return true }

// nilEverything implements every other interface that IsZero dispatches on, with value receivers.
type nilEverything struct{}

// Length implements the LengthGetter interface.
func (nilEverything) Length() int { return 1 }

// IsNull implements the Nuller interface.
func (nilEverything) IsNull() bool { return false }

// Int implements the Inter interface.
func (nilEverything) Int() int { return 7 }

// Float implements the Floater interface.
func (nilEverything) Float() float64 { return 7 }

// Hex implements the Hexer interface.
func (nilEverything) Hex() string { return "07" }

// Bool implements the Booler interface.
func (nilEverything) Bool() bool { return true }

// TestNilReceiver_NoPanics runs every comparison against nil pointers to interface implementers.
func TestNilReceiver_NoPanics(t *testing.T) {

	nils := map[string]any{
		"nil *Stringer":   (*nilStringer)(nil),
		"nil *Container":  (*nilContainer)(nil),
		"nil *Everything": (*nilEverything)(nil),
	}

	others := map[string]any{
		"nil":      nil,
		"string":   "7",
		"int":      7,
		"float":    7.5,
		"bool":     true,
		"stringer": nilStringer{},
		"strings":  []string{"7"},
	}

	operators := []string{
		OperatorEqual, OperatorNotEqual,
		OperatorLessThan, OperatorLessOrEqual,
		OperatorGreaterThan, OperatorGreaterOrEqual,
		OperatorContains, OperatorContainedBy,
		OperatorBeginsWith, OperatorEndsWith,
	}

	for nilName, nilValue := range nils {

		assert.NotPanics(t, func() { IsZero(nilValue) }, "IsZero(%s)", nilName)
		assert.NotPanics(t, func() { IsNil(nilValue) }, "IsNil(%s)", nilName)

		for otherName, other := range others {

			for _, operator := range operators {
				assert.NotPanics(t, func() { _, _ = WithOperator(nilValue, operator, other) }, "%s %s %s", nilName, operator, otherName)
				assert.NotPanics(t, func() { _, _ = WithOperator(other, operator, nilValue) }, "%s %s %s", otherName, operator, nilName)
			}

			assert.NotPanics(t, func() { _, _ = Interface(nilValue, other) }, "Interface(%s, %s)", nilName, otherName)
			assert.NotPanics(t, func() { _, _ = Interface(other, nilValue) }, "Interface(%s, %s)", otherName, nilName)
			assert.NotPanics(t, func() { Contains(nilValue, other) }, "Contains(%s, %s)", nilName, otherName)
			assert.NotPanics(t, func() { Contains(other, nilValue) }, "Contains(%s, %s)", otherName, nilName)
			assert.NotPanics(t, func() { BeginsWith(nilValue, other) }, "BeginsWith(%s, %s)", nilName, otherName)
			assert.NotPanics(t, func() { EndsWith(other, nilValue) }, "EndsWith(%s, %s)", otherName, nilName)
			assert.NotPanics(t, func() { NotContains(nilValue, other) }, "NotContains(%s, %s)", nilName, otherName)
			assert.NotPanics(t, func() { Equal(nilValue, other) }, "Equal(%s, %s)", nilName, otherName)
			assert.NotPanics(t, func() { LessThan(other, nilValue) }, "LessThan(%s, %s)", otherName, nilName)
			assert.NotPanics(t, func() { GreaterThan(nilValue, other) }, "GreaterThan(%s, %s)", nilName, otherName)
		}
	}
}

// TestNilReceiver_Results pins what a nil pointer compares as.
func TestNilReceiver_Results(t *testing.T) {

	nilPointer := (*nilStringer)(nil)

	{ // A nil pointer is incompatible with everything, on either side
		result, err := Interface(nilPointer, "7")
		require.Error(t, err)
		require.Zero(t, result)

		result, err = Interface("7", nilPointer)
		require.Error(t, err)
		require.Zero(t, result)

		result, err = Interface(nilStringer{}, nilPointer)
		require.Error(t, err)
		require.Zero(t, result)
	}

	{ // A non-nil pointer still compares through its String() method
		result, err := Interface(&nilStringer{}, nilStringer{})
		require.NoError(t, err)
		require.Zero(t, result)
	}

	{ // A nil container contains nothing; a non-nil one answers for itself
		require.False(t, Contains((*nilContainer)(nil), "7"))
		require.True(t, NotContains((*nilContainer)(nil), "7"))
		require.True(t, Contains(&nilContainer{}, "7"))
	}

	{ // A nil pointer is both nil and zero
		require.True(t, IsNil(nilPointer))
		require.True(t, IsZero(nilPointer))
	}
}

// TestIsNilPointer covers the helper directly.
func TestIsNilPointer(t *testing.T) {

	var nilPointer *int
	number := 7

	require.True(t, isNilPointer(nilPointer))
	require.True(t, isNilPointer((*nilStringer)(nil)))

	require.False(t, isNilPointer(nil))
	require.False(t, isNilPointer(&number))
	require.False(t, isNilPointer(7))

	// A nil slice or map is an empty collection, and its methods are safe to call
	require.False(t, isNilPointer([]string(nil)))
	require.False(t, isNilPointer(map[string]any(nil)))
}
