package compare

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type testZeroKind string

type testZeroCount uint16

type testZeroStruct struct {
	Name  string
	Count int
}

// testZeroSelf reports its own zero value, which its fields would not show
type testZeroSelf struct {
	ignored string
	empty   bool
}

func (value testZeroSelf) IsZero() bool {
	return value.empty
}

// TestIsZero_EveryType proves that the zero value is recognized for types with no case of
// their own: uint, named types, structs, times, maps, and slices.
func TestIsZero_EveryType(t *testing.T) {

	zero := map[string]any{
		"uint":             uint(0),
		"uintptr":          uintptr(0),
		"named string":     testZeroKind(""),
		"named uint16":     testZeroCount(0),
		"struct":           testZeroStruct{},
		"anonymous struct": struct{ Name string }{},
		"time":             time.Time{},
		"duration":         time.Duration(0),
		"empty map":        map[string]string{},
		"nil map":          map[string]int(nil),
		"empty []int64":    []int64{},
		"empty []bool":     []bool{},
		"complex":          complex(0, 0),
		"reports itself":   testZeroSelf{ignored: "x", empty: true},
	}

	for name, value := range zero {
		t.Run("zero "+name, func(t *testing.T) {
			require.True(t, IsZero(value))
			require.False(t, NotZero(value))
		})
	}

	notZero := map[string]any{
		"uint":           uint(1),
		"named string":   testZeroKind("a"),
		"named uint16":   testZeroCount(1),
		"struct":         testZeroStruct{Count: 1},
		"time":           time.Unix(0, 0),
		"duration":       time.Second,
		"map":            map[string]string{"a": ""},
		"[]int64":        []int64{0},
		"[]bool":         []bool{false},
		"pointer":        &testZeroStruct{},
		"reports itself": testZeroSelf{},
		"func":           func() {},
	}

	for name, value := range notZero {
		t.Run("not zero "+name, func(t *testing.T) {
			require.False(t, IsZero(value))
			require.True(t, NotZero(value))
		})
	}
}
