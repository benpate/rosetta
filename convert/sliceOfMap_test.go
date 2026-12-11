package convert

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSliceOfMap_Nil(t *testing.T) {
	expected := []map[string]any{}

	actual, ok := SliceOfMapOk(nil)
	require.False(t, ok)
	require.Equal(t, expected, actual)
}

func TestSliceOfMap_SliceOfAny(t *testing.T) {

	input := []any{
		map[string]any{"a": 1},
		map[string]any{"b": 2},
	}

	expected := []map[string]any{
		{"a": 1},
		{"b": 2},
	}

	result, ok := SliceOfMapOk(input)
	require.True(t, ok)
	require.Equal(t, expected, result)
}

func TestSliceOfMap_SliceOfMap(t *testing.T) {

	input := []map[string]any{
		{"a": 1},
		{"b": 2},
	}

	expected := []map[string]any{
		{"a": 1},
		{"b": 2},
	}

	result, ok := SliceOfMapOk(input)
	require.True(t, ok)
	require.Equal(t, expected, result)
}

func TestSliceOfMap_SliceOfMapOfString(t *testing.T) {

	input := []map[string]string{
		{"a": "1"},
		{"b": "2"},
	}

	expected := []map[string]any{
		{"a": "1"},
		{"b": "2"},
	}

	result, ok := SliceOfMapOk(input)
	require.True(t, ok)
	require.Equal(t, expected, result)
}

func TestSliceOfMap_Other(t *testing.T) {
	input := 7

	expected := []map[string]any{}

	result, ok := SliceOfMapOk(input)
	require.False(t, ok)
	require.Equal(t, expected, result)
}

// TestSliceOfMapOk_ReflectedItems proves that a slice read by reflection is a
// match only when every one of its items is a map.
func TestSliceOfMapOk_ReflectedItems(t *testing.T) {

	type namedMap map[string]any

	t.Run("items that are not maps", func(t *testing.T) {
		for _, input := range []any{[]string{"a", "b"}, []int{1, 2}, [2]bool{true, false}} {
			result, ok := SliceOfMapOk(input)
			require.False(t, ok, "%T", input)
			require.Len(t, result, 2, "%T", input)
		}
	})

	t.Run("items that are maps", func(t *testing.T) {
		expected := []map[string]any{{"a": 1}}

		for _, input := range []any{[]namedMap{{"a": 1}}, []map[string]int{{"a": 1}}, [1]map[string]any{{"a": 1}}} {
			result, ok := SliceOfMapOk(input)
			require.True(t, ok, "%T", input)
			require.Equal(t, expected, result, "%T", input)
		}
	})
}

// TestSliceOfMapOk_NilGetterItem confirms that a nil item in a []MapOfAnyGetter converts to an empty map
func TestSliceOfMapOk_NilGetterItem(t *testing.T) {

	input := []MapOfAnyGetter{nil, (*nilMapOfAnyGetter)(nil), nilMapOfAnyGetter{}}

	result, ok := SliceOfMapOk(input)
	require.Equal(t, []map[string]any{{}, {}, {"a": 7}}, result)
	require.False(t, ok)
}
