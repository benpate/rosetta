package compare

import (
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"
)

func TestIsZero_Numerics(t *testing.T) {
	require.True(t, IsZero(int8(0)))
	require.True(t, IsZero(int16(0)))
	require.True(t, IsZero(int32(0)))
	require.True(t, IsZero(int64(0)))
	require.True(t, IsZero(uint8(0)))
	require.True(t, IsZero(uint16(0)))
	require.True(t, IsZero(uint32(0)))
	require.True(t, IsZero(uint64(0)))
	require.True(t, IsZero(float32(0)))
	require.True(t, IsZero(float64(0)))
	require.True(t, IsZero(false))

	require.False(t, IsZero(int64(1)))
	require.False(t, IsZero(float64(0.1)))
	require.False(t, IsZero(true))
}

func TestIsZero_Slices(t *testing.T) {
	require.True(t, IsZero([]string{}))
	require.True(t, IsZero([]int{}))
	require.True(t, IsZero([]float64{}))
	require.True(t, IsZero([]any{}))

	require.False(t, IsZero([]string{"a"}))
	require.False(t, IsZero([]int{1}))
	require.False(t, IsZero([]float64{1}))
	require.False(t, IsZero([]any{1}))
}

// --- Custom types implementing the comparison interfaces ---

type zeroStringer string

func (z zeroStringer) String() string { return string(z) }

type zeroInter int

func (z zeroInter) Int() int { return int(z) }

type zeroFloater float64

func (z zeroFloater) Float() float64 { return float64(z) }

type zeroNuller bool

func (z zeroNuller) IsNull() bool { return bool(z) }

type zeroLength int

func (z zeroLength) Length() int { return int(z) }

func TestIsZero_Interfaces(t *testing.T) {

	require.True(t, IsZero(zeroStringer("")))
	require.False(t, IsZero(zeroStringer("hello")))

	require.True(t, IsZero(zeroInter(0)))
	require.False(t, IsZero(zeroInter(5)))

	require.True(t, IsZero(zeroFloater(0)))
	require.False(t, IsZero(zeroFloater(1.5)))

	require.True(t, IsZero(zeroNuller(true)))
	require.False(t, IsZero(zeroNuller(false)))

	require.True(t, IsZero(zeroLength(0)))
	require.False(t, IsZero(zeroLength(3)))
}

type zeroHexer string

func (z zeroHexer) Hex() string { return string(z) }

func TestIsZero_Hexer(t *testing.T) {
	// "0" has only zero digits, so it is zero
	require.True(t, IsZero(zeroHexer("0")))
	// "ff" has a nonzero digit, so it is not zero
	require.False(t, IsZero(zeroHexer("ff")))
}

// objectID has the shape of a MongoDB ObjectID: a byte array that prints itself as hex
type objectID [12]byte

func (id objectID) Hex() string { return hex.EncodeToString(id[:]) }

// TestIsZero_Array confirms that an array is zero only when every element is
func TestIsZero_Array(t *testing.T) {
	require.True(t, IsZero([12]byte{}))
	require.False(t, IsZero([12]byte{1}))
	require.True(t, IsZero(objectID{}))
	require.False(t, IsZero(objectID{0x65, 0x1a, 0xff}))
}

// TestIsZero_LongHex confirms that a hex value too long for an int64 is still judged by its digits
func TestIsZero_LongHex(t *testing.T) {
	require.False(t, IsZero(&objectID{0x65, 0x1a, 0xff}))
	require.True(t, IsZero(&objectID{}))
	require.False(t, IsZero(zeroHexer("ffffffffffffffffffffffff")))
	require.True(t, IsZero(zeroHexer("000000000000000000000000")))
	require.True(t, IsZero(zeroHexer("")))
}

// TestIsZero_LeavesAReaderAlone proves that IsZero never reads from a reader, where it used to
// drain the whole stream into memory and leave the caller nothing to read.
func TestIsZero_LeavesAReaderAlone(t *testing.T) {

	reader := strings.NewReader("content")
	require.False(t, IsZero(reader))

	remaining, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, "content", string(remaining))

	// A reader that exists is not zero, even when it holds nothing. A nil one is.
	require.False(t, IsZero(strings.NewReader("")))
	require.True(t, IsZero((*strings.Reader)(nil)))

	// A reader that fails is never touched
	require.False(t, IsZero(iotest.ErrReader(errors.New("read failed"))))
}

func TestNotZero(t *testing.T) {
	require.True(t, NotZero(1))
	require.False(t, NotZero(0))
}
