package convert

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

// selfSlice returns a one-item slice that holds itself
func selfSlice() []any {
	result := []any{nil}
	result[0] = result
	return result
}

// selfSliceOfTwo returns a two-item slice whose first item is itself
func selfSliceOfTwo() []any {
	result := []any{nil, 1}
	result[0] = result
	return result
}

// selfMap returns a map that holds itself
func selfMap() map[string]any {
	result := map[string]any{}
	result["self"] = result
	return result
}

// selfPointer returns a pointer to an interface that holds the same pointer
func selfPointer() any {
	var result any
	result = &result
	return result
}

// selfReflectValue returns a reflect.Value that refers to itself
func selfReflectValue() reflect.Value {
	var result reflect.Value
	result = reflect.ValueOf(&result).Elem()
	return result
}

// nestedSlice wraps a value in the given number of one-item slices
func nestedSlice(value any, levels int) any {
	for range levels {
		value = []any{value}
	}
	return value
}

// nestedPointer wraps a value in the given number of pointers to an interface
func nestedPointer(value any, levels int) any {
	for range levels {
		wrapper := value
		value = &wrapper
	}
	return value
}

// TestCycle_Scalars confirms that every scalar converter returns its default for a slice that holds itself
func TestCycle_Scalars(t *testing.T) {

	inputs := map[string]any{
		"one item":       selfSlice(),
		"two items":      selfSliceOfTwo(),
		"reflect.Value":  selfReflectValue(),
		"slice in value": reflect.ValueOf(selfSlice()),
	}

	for name, input := range inputs {

		stringResult, stringOk := StringOk(input, "default")
		require.Equal(t, "default", stringResult, name)
		require.False(t, stringOk, name)

		intResult, intOk := IntOk(input, 7)
		require.Equal(t, 7, intResult, name)
		require.False(t, intOk, name)

		int32Result, int32Ok := Int32Ok(input, 7)
		require.Equal(t, int32(7), int32Result, name)
		require.False(t, int32Ok, name)

		int64Result, int64Ok := Int64Ok(input, 7)
		require.Equal(t, int64(7), int64Result, name)
		require.False(t, int64Ok, name)

		floatResult, floatOk := FloatOk(input, 7)
		require.Equal(t, float64(7), floatResult, name)
		require.False(t, floatOk, name)

		boolResult, boolOk := BoolOk(input, true)
		require.True(t, boolResult, name)
		require.False(t, boolOk, name)

		require.Equal(t, NullFloat(nil), NullFloat(input), name)
	}
}

// TestCycle_Containers confirms that the slice and map converters stop on a value that holds itself
func TestCycle_Containers(t *testing.T) {

	require.Empty(t, Bytes(selfSlice()))
	require.Equal(t, []string{""}, SliceOfString(selfSlice()))
	require.Equal(t, []int{0}, SliceOfInt(selfSlice()))
	require.Equal(t, []int64{0}, SliceOfInt64(selfSlice()))
	require.Equal(t, []float64{0}, SliceOfFloat(selfSlice()))
	require.Equal(t, map[string]string{"self": ""}, MapOfString(selfMap()))
	require.Equal(t, map[string]int{"self": 0}, MapOfInt(selfMap()))
	require.Equal(t, map[string]int32{"self": 0}, MapOfInt32(selfMap()))
	require.Empty(t, JoinString(selfReflectValue(), ","))
	require.Empty(t, MapOfAny(selfReflectValue()))
	require.Empty(t, MapOfSliceOfString(selfReflectValue()))
	require.Empty(t, SliceOfAny(selfReflectValue()))
}

// TestCycle_Pointer confirms that the converters that follow pointers stop on a pointer that leads to itself
func TestCycle_Pointer(t *testing.T) {

	input := selfPointer()

	require.False(t, IsSlice(input))
	require.False(t, IsMap(input))
	require.Zero(t, SliceLength(input))

	sliceOfAny, ok := SliceOfAnyOk(input)
	require.Empty(t, sliceOfAny)
	require.False(t, ok)

	sliceOfString, ok := SliceOfStringOk(input)
	require.Empty(t, sliceOfString)
	require.False(t, ok)

	sliceOfMap, ok := SliceOfMapOk(input)
	require.Empty(t, sliceOfMap)
	require.False(t, ok)

	require.Empty(t, SliceOfInt(input))
	require.Empty(t, SliceOfInt64(input))
	require.Empty(t, SliceOfFloat(input))
	require.Empty(t, SliceOf[string](input))
	require.Empty(t, SliceOf[bool](input))
}

// TestCycle_BaseTypeOK confirms that BaseTypeOK refuses a slice, map, or pointer that holds itself
func TestCycle_BaseTypeOK(t *testing.T) {

	inputs := map[string]any{
		"slice":   selfSlice(),
		"map":     selfMap(),
		"pointer": selfPointer(),
	}

	for name, input := range inputs {
		result, ok := BaseTypeOK(input)
		require.Nil(t, result, name)
		require.False(t, ok, name)
	}
}

// TestDepth_SliceLimit confirms that a value nested maxDepth levels deep converts, and one level more does not
func TestDepth_SliceLimit(t *testing.T) {

	atLimit := nestedSlice("deep", maxDepth)
	pastLimit := nestedSlice("deep", maxDepth+1)

	result, ok := StringOk(atLimit, "default")
	require.Equal(t, "deep", result)
	require.True(t, ok)

	result, ok = StringOk(pastLimit, "default")
	require.Equal(t, "default", result)
	require.False(t, ok)

	_, ok = BaseTypeOK(nestedSlice(1, maxDepth))
	require.True(t, ok)

	_, ok = BaseTypeOK(nestedSlice(1, maxDepth+1))
	require.False(t, ok)
}

// TestDepth_PointerLimit confirms that a value behind maxDepth pointers converts, and one more does not
func TestDepth_PointerLimit(t *testing.T) {

	require.Equal(t, []any{"deep"}, SliceOfAny(nestedPointer("deep", maxDepth/2)))
	require.True(t, IsSlice(nestedPointer([]any{}, maxDepth/2)))
	require.Empty(t, SliceOfAny(nestedPointer("deep", maxDepth+1)))
	require.False(t, IsSlice(nestedPointer([]any{}, maxDepth+1)))
}
