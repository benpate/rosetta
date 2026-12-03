package sliceof

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestSetIndex_NegativeIndex proves that every sliceof type refuses a negative index without a
// panic, and is left unchanged.
func TestSetIndex_NegativeIndex(t *testing.T) {

	type indexSetter interface {
		SetIndex(int, any) bool
		Length() int
	}

	tests := map[string]struct {
		target indexSetter
		value  any
	}{
		"Any":         {&Any{"a"}, "b"},
		"Int":         {&Int{1}, 2},
		"Float":       {&Float{1}, 2.0},
		"String":      {&String{"a"}, "b"},
		"MapOfAny":    {&MapOfAny{{"a": 1}}, mapof.Any{"b": 2}},
		"MapOfString": {&MapOfString{{"a": "1"}}, mapof.String{"b": "2"}},
		"Object":      {&Object[string]{"a"}, "b"},
		"empty Any":   {&Any{}, "b"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {

			length := test.target.Length()

			for _, index := range []int{-1, -100} {
				require.NotPanics(t, func() {
					require.False(t, test.target.SetIndex(index, test.value))
				})
			}

			require.Equal(t, length, test.target.Length())

			// An index at or past the end still grows the list
			require.True(t, test.target.SetIndex(length, test.value))
			require.Equal(t, length+1, test.target.Length())
		})
	}
}
