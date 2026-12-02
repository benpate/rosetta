package convert

import (
	"testing"

	"github.com/benpate/rosetta/null"
	"github.com/stretchr/testify/require"
)

// testInt64er implements Int64er and nothing else
type testInt64er int64

func (value testInt64er) Int64() int64 {
	return int64(value)
}

// TestInt64er_ScalarConverters pins that every scalar converter reads an Int64er, as the slice
// converters already did
func TestInt64er_ScalarConverters(t *testing.T) {

	value := testInt64er(5)

	int64Result, ok := Int64Ok(value, -1)
	require.True(t, ok)
	require.Equal(t, int64(5), int64Result)

	intResult, ok := IntOk(value, -1)
	require.True(t, ok)
	require.Equal(t, 5, intResult)

	int32Result, ok := Int32Ok(value, -1)
	require.True(t, ok)
	require.Equal(t, int32(5), int32Result)

	floatResult, ok := FloatOk(value, -1)
	require.True(t, ok)
	require.Equal(t, float64(5), floatResult)

	stringResult, ok := StringOk(value, "D")
	require.True(t, ok)
	require.Equal(t, "5", stringResult)

	// A slice of them converts each item, which went through the scalar converter
	sliceResult, ok := SliceOfInt64Ok([]Int64er{value})
	require.True(t, ok)
	require.Equal(t, []int64{5}, sliceResult)

	// A value too large for the target is clamped and reported as lossy
	int32Result, ok = Int32Ok(testInt64er(1<<40), -1)
	require.False(t, ok)
	require.Equal(t, int32(2147483647), int32Result)

	// Full precision survives, which a detour through Int() on a 32-bit build would lose
	int64Result, ok = Int64Ok(testInt64er(1<<62), -1)
	require.True(t, ok)
	require.Equal(t, int64(1<<62), int64Result)
}

// TestNuller_UnsetIsNotConverted pins that an unset null.* value is never converted, by any
// scalar converter, and that a set one still is
func TestNuller_UnsetIsNotConverted(t *testing.T) {

	unset := map[string]any{
		"null.Bool":   null.Bool{},
		"null.Int":    null.Int{},
		"null.Int64":  null.Int64{},
		"null.Float":  null.Float{},
		"null.String": null.String{},
	}

	for name, value := range unset {
		t.Run(name, func(t *testing.T) {

			boolResult, ok := BoolOk(value, true)
			require.False(t, ok)
			require.True(t, boolResult, "the default is returned")

			intResult, ok := IntOk(value, 7)
			require.False(t, ok)
			require.Equal(t, 7, intResult)

			int32Result, ok := Int32Ok(value, 7)
			require.False(t, ok)
			require.Equal(t, int32(7), int32Result)

			int64Result, ok := Int64Ok(value, 7)
			require.False(t, ok)
			require.Equal(t, int64(7), int64Result)

			floatResult, ok := FloatOk(value, 7)
			require.False(t, ok)
			require.Equal(t, float64(7), floatResult)

			stringResult, ok := StringOk(value, "D")
			require.False(t, ok)
			require.Equal(t, "D", stringResult)

			require.False(t, NullBool(value).IsPresent())
			require.False(t, NullInt(value).IsPresent())
			require.False(t, NullInt64(value).IsPresent())
			require.False(t, NullFloat(value).IsPresent())
		})
	}

	// A value that is set converts as before
	require.True(t, NullInt(null.NewInt(0)).IsPresent(), "a zero that was set is present")
	require.Equal(t, 5, Int(null.NewInt(5)))
	require.Equal(t, int64(5), Int64(null.NewInt64(5)))
	require.Equal(t, 5.5, Float(null.NewFloat(5.5)))
	require.True(t, Bool(null.NewBool(true)))
	require.Equal(t, "5", String(null.NewInt64(5)))
}
