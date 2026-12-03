package mapof

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestEqual_EmptyAndNil proves that every mapof type treats a map with no entries and a nil map
// as equal, in both directions.
func TestEqual_EmptyAndNil(t *testing.T) {

	tests := map[string]struct {
		emptyEqualsNil bool
		nilEqualsEmpty bool
		notEqual       bool
	}{
		"Any":       {Any{}.Equal(nil), Any(nil).Equal(Any{}), Any{}.NotEqual(nil)},
		"Template":  {Template{}.Equal(nil), Template(nil).Equal(map[string]any{}), Template{}.NotEqual(nil)},
		"Matchable": {Matchable[testMatcher]{}.Equal(nil), Matchable[testMatcher](nil).Equal(map[string]any{}), Matchable[testMatcher]{}.NotEqual(nil)},
		"Bool":      {Bool{}.Equal(nil), Bool(nil).Equal(Bool{}), Bool{}.NotEqual(nil)},
		"Float":     {Float{}.Equal(nil), Float(nil).Equal(Float{}), Float{}.NotEqual(nil)},
		"Int":       {Int{}.Equal(nil), Int(nil).Equal(Int{}), Int{}.NotEqual(nil)},
		"Int64":     {Int64{}.Equal(nil), Int64(nil).Equal(Int64{}), Int64{}.NotEqual(nil)},
		"String":    {String{}.Equal(nil), String(nil).Equal(String{}), String{}.NotEqual(nil)},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.True(t, test.emptyEqualsNil)
			require.True(t, test.nilEqualsEmpty)
			require.False(t, test.notEqual)
		})
	}

	// A map that holds an entry still differs from nil, and from an empty map
	require.False(t, Any{"a": 1}.Equal(nil))
	require.False(t, Any{}.Equal(Any{"a": 1}))
	require.True(t, Any{"a": 1}.Equal(Any{"a": 1}))
	require.False(t, Template{"a": "1"}.Equal(nil))
}
