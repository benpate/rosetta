package convert

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNilToFloat(t *testing.T) {

	result, lossless := FloatOk(nil, float64(-1))
	assert.Equal(t, result, float64(-1))
	assert.False(t, lossless)
}

func TestNaNToFloat(t *testing.T) {

	result, lossless := FloatOk(math.NaN(), float64(-1))
	assert.True(t, math.IsNaN(result))
	assert.True(t, lossless)
}

func TestFloat32ToFloat(t *testing.T) {

	result, lossless := FloatOk(float32(10), -1)

	assert.True(t, lossless)
	assert.Equal(t, result, float64(10))
}

func TestFloatToFloat(t *testing.T) {

	assert.Equal(t, float64(10), FloatDefault(float64(10), -1))
	assert.Equal(t, float64(-1), FloatDefault("hello", -1))
}

func TestIntToFloat(t *testing.T) {

	{
		result, lossless := FloatOk(int(10), -1)

		assert.True(t, lossless)
		assert.Equal(t, result, float64(10))
	}

	{
		result, lossless := FloatOk(int8(10), -1)

		assert.True(t, lossless)
		assert.Equal(t, result, float64(10))
	}

	{
		result, lossless := FloatOk(int16(10), -1)

		assert.True(t, lossless)
		assert.Equal(t, result, float64(10))
	}

	{
		result, lossless := FloatOk(int32(10), -1)

		assert.True(t, lossless)
		assert.Equal(t, result, float64(10))
	}

	{
		result, lossless := FloatOk(int64(10), -1)

		assert.True(t, lossless)
		assert.Equal(t, result, float64(10))
	}
}

func TestStringToFloat(t *testing.T) {

	{
		result, lossless := FloatOk("10", -1)

		assert.True(t, lossless)
		assert.Equal(t, result, float64(10))
	}

	{
		result, lossless := FloatOk("invalid", -1)

		assert.False(t, lossless)
		assert.Equal(t, result, float64(-1))
	}
}

func TestStringerToFloat(t *testing.T) {

	s := getTestStringer()

	{
		result, lossless := FloatOk(s, -1)

		assert.False(t, lossless)
		assert.Equal(t, result, float64(-1))
	}

	s[0] = "100"
	{
		result, lossless := FloatOk(s, -1)

		assert.True(t, lossless)
		assert.Equal(t, result, float64(100))
	}
}

func TestInvalidToFloat(t *testing.T) {
	result, lossless := FloatOk(map[string]any{}, -1)

	assert.False(t, lossless)
	assert.Equal(t, result, float64(-1))
}

// TestFloatOk_WholeNumberStrings proves that a whole number written as text is lossless only when
// the float64 holds it exactly, which is the answer the same number gives as an int64.
func TestFloatOk_WholeNumberStrings(t *testing.T) {

	test := func(value string, wantResult float64, wantLossless bool) {
		result, lossless := FloatOk(value, -1)
		require.Equal(t, wantResult, result, value)
		require.Equal(t, wantLossless, lossless, value)
	}

	// At and below 2^53, every whole number is exact
	test("9007199254740992", 9007199254740992, true)
	test("-9007199254740992", -9007199254740992, true)

	// Above 2^53, a float64 skips some whole numbers
	test("9007199254740993", 9007199254740992, false)
	test("-9007199254740993", -9007199254740992, false)
	test("+9007199254740993", 9007199254740992, false)
	test("0009007199254740993", 9007199254740992, false)
	test("9007199254740994", 9007199254740994, true)

	// Past the range of an int64, the same rule holds: 2^64 is exact and its neighbor is not
	test("18446744073709551616", 0x1p64, true)
	test("18446744073709551617", 0x1p64, false)

	// Text that is not written as a whole number keeps the "clean parse" rule
	test("0.1", 0.1, true)
	test("0.5", 0.5, true)
	test("123.456", 123.456, true)
	test("-0.000001", -0.000001, true)
	test("1e300", 1e300, true)
	test("9007199254740993.0", 9007199254740992, true)
}
