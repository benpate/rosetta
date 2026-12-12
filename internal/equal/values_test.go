package equal

import (
	"hash/maphash"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

// pointerPair holds an uncomparable field beside a pointer, as a caller's struct might
type pointerPair struct {
	A any
	P *int
}

// blankFields has a blank field, which == ignores
type blankFields struct {
	A int
	_ int
}

// TestEqualValues confirms that equalValues agrees with == wherever == can compare
func TestEqualValues(t *testing.T) {

	x, y := 1, 1
	negativeZero := math.Copysign(0, -1)

	selfSlice := []any{nil}
	selfSlice[0] = selfSlice

	otherSelfSlice := []any{nil}
	otherSelfSlice[0] = otherSelfSlice

	selfMap := map[string]any{}
	selfMap["self"] = selfMap

	equal := map[string][2]any{
		"slices with equal items":            {[]int{1, 2}, []int{1, 2}},
		"maps with equal entries":            {map[string]any{"a": []int{1}}, map[string]any{"a": []int{1}}},
		"one pointer beside a slice":         {pointerPair{[]int{1}, &x}, pointerPair{[]int{1}, &x}},
		"negative zero in a slice":           {[]any{0.0}, []any{negativeZero}},
		"structs differing in a blank field": {[]any{blankFields{A: 1}}, []any{blankFields{A: 1}}},
		"nil slices":                         {[]int(nil), []int(nil)},
		"slices that contain themselves":     {selfSlice, otherSelfSlice},
		"a map that contains itself":         {selfMap, selfMap},
		"nil functions":                      {[]func(){nil}, []func(){nil}},
	}

	different := map[string][2]any{
		"different pointers beside a slice": {pointerPair{[]int{1}, &x}, pointerPair{[]int{1}, &y}},
		"different pointers in a slice":     {[]any{&x}, []any{&y}},
		"NaN in a slice":                    {[]float64{math.NaN()}, []float64{math.NaN()}},
		"a nil slice and an empty one":      {[]int(nil), []int{}},
		"different lengths":                 {[]int{1}, []int{1, 2}},
		"different types":                   {[]int{1}, []int64{1}},
		"a missing key":                     {map[string]int{"a": 0}, map[string]int{"b": 0}},
		"non-nil functions":                 {[]func(){func() {}}, []func(){func() {}}},
	}

	seed := maphash.MakeSeed()

	for name, pair := range equal {
		t.Run(name, func(t *testing.T) {
			require.True(t, equalValues(pair[0], pair[1]))
			require.Equal(t, hashValue(seed, pair[0]), hashValue(seed, pair[1]))
		})
	}

	for name, pair := range different {
		t.Run(name, func(t *testing.T) {
			require.False(t, equalValues(pair[0], pair[1]))
		})
	}
}

// TestComparer_PointerBesideSlice proves that a pointer compares by address whatever is beside it
func TestComparer_PointerBesideSlice(t *testing.T) {

	x, y := 1, 1
	comparer := For[pointerPair]()

	require.False(t, comparer.Equal(pointerPair{"s", &x}, pointerPair{"s", &y}))
	require.False(t, comparer.Equal(pointerPair{[]int{1}, &x}, pointerPair{[]int{1}, &y}))
	require.True(t, comparer.Equal(pointerPair{[]int{1}, &x}, pointerPair{[]int{1}, &x}))
}

// TestSet_ManyUncomparableValues confirms that a Set keeps each distinct slice once
func TestSet_ManyUncomparableValues(t *testing.T) {

	set := NewSet[any]()

	for index := range 1000 {
		require.True(t, set.Add([]int{index}))
	}

	for index := range 1000 {
		require.False(t, set.Add([]int{index}))
	}

	require.True(t, set.Add([]int{-1}))
}

// BenchmarkSet_UncomparableValues measures adding distinct slices to a Set, which once took
// time proportional to the square of their number
func BenchmarkSet_UncomparableValues(b *testing.B) {

	values := make([]any, 8000)
	for index := range values {
		values[index] = []int{index}
	}

	for b.Loop() {
		set := NewSet[any]()
		for _, value := range values {
			set.Add(value)
		}
	}
}
