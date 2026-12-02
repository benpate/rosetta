package convert

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTimeInt(t *testing.T) {

	zeroTime := time.Time{}
	oneTime := zeroTime.Add(time.Second)
	baseTime := time.Date(2023, 1, 2, 3, 4, 5, 0, time.UTC)

	// Test time (echo)
	{
		result, ok := TimeOk(baseTime, oneTime)
		require.True(t, ok)
		require.Equal(t, baseTime, result)
	}

	// Test seconds
	{
		result, ok := TimeOk(baseTime.Unix(), oneTime)
		require.True(t, ok)
		require.Equal(t, baseTime, result)
	}

	// Test seconds (int)
	{
		result, ok := TimeOk(int(baseTime.Unix()), oneTime)
		require.True(t, ok)
		require.Equal(t, baseTime, result)
	}

	// Test Milliseconds
	{
		result, ok := TimeOk(baseTime.UnixMilli(), oneTime)
		require.True(t, ok)
		require.Equal(t, baseTime, result)
	}

	// Test String
	{
		result, ok := TimeOk(baseTime.Format(time.RFC3339), oneTime)
		require.True(t, ok)
		require.Equal(t, baseTime, result)
	}

	// Test String (bad)
	{
		result, ok := TimeOk("bad", oneTime)
		require.False(t, ok)
		require.Equal(t, oneTime, result)
	}
}

func TestTimeString(t *testing.T) {
	result := Time("2022-09-25T14:50:32.000Z")
	require.Equal(t, time.Date(2022, 9, 25, 14, 50, 32, 0, time.UTC), result)
}

func TestTimeString2(t *testing.T) {
	result := Time("2022-09-25")
	require.Equal(t, time.Date(2022, 9, 25, 0, 0, 0, 0, time.UTC), result)
}

func TestTimeString3(t *testing.T) {
	result := Time("2023-06-20T00:00:00")
	require.Equal(t, time.Date(2023, 6, 20, 0, 0, 0, 0, time.UTC), result)
}

func TestTimeString4(t *testing.T) {
	result := Time("2024-01-10T05:18:54Z")
	require.Equal(t, time.Date(2024, 1, 10, 5, 18, 54, 0, time.UTC), result)
}

func TestTimeWithLocale(t *testing.T) {
	result, ok := TimeWithLocale("2022-09-25T14:50:32.000Z")
	require.True(t, ok)
	require.Equal(t, time.Date(2022, 9, 25, 14, 50, 32, 0, time.UTC), result)
}

// TestTimeOk_Float64 proves that a whole float64, which is how JSON decodes a Unix timestamp,
// is read as one, and that a float with no integer value is refused.
func TestTimeOk_Float64(t *testing.T) {

	expected := time.Date(2023, 11, 14, 22, 13, 20, 0, time.UTC)

	result, ok := TimeOk(float64(1700000000), time.Time{})
	require.True(t, ok)
	require.Equal(t, expected, result)

	// Milliseconds are recognized just as they are for an int64
	result, ok = TimeOk(float64(1700000000000), time.Time{})
	require.True(t, ok)
	require.Equal(t, expected, result)

	fallback := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	for _, input := range []float64{1700000000.5, math.NaN(), math.Inf(1), 1e300} {
		result, ok := TimeOk(input, fallback)
		require.False(t, ok, "%v", input)
		require.Equal(t, fallback, result)
	}
}
