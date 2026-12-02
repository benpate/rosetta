package convert

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"
)

// TestStringOk_ReaderThatFails proves that a reader that cannot be read yields the default value.
func TestStringOk_ReaderThatFails(t *testing.T) {

	failing := func() any {
		return iotest.ErrReader(errors.New("read failed"))
	}

	result, ok := StringOk(failing(), "DEFAULT")
	require.False(t, ok)
	require.Equal(t, "DEFAULT", result)

	require.Equal(t, "DEFAULT", StringDefault(failing(), "DEFAULT"))
	require.Equal(t, "", String(failing()))

	// A reader that fails part way through yields the default, not the part that was read
	partial := iotest.TimeoutReader(iotest.OneByteReader(strings.NewReader("hello")))
	result, ok = StringOk(partial, "DEFAULT")
	require.False(t, ok)
	require.Equal(t, "DEFAULT", result)
}

// TestStringOk_ReaderThatSucceeds proves that a healthy reader is still read in full.
func TestStringOk_ReaderThatSucceeds(t *testing.T) {
	result, ok := StringOk(strings.NewReader("hello"), "DEFAULT")
	require.True(t, ok)
	require.Equal(t, "hello", result)
}
