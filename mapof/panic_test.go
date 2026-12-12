package mapof

import (
	"testing"

	"github.com/benpate/exp"
	"github.com/stretchr/testify/require"
)

// TestNoPanic_NilReceiver proves that every pointer method on every mapof type returns its
// natural failure for a nil receiver.
func TestNoPanic_NilReceiver(t *testing.T) {

	var anyNil *Any
	var boolNil *Bool
	var floatNil *Float
	var intNil *Int
	var int64Nil *Int64
	var stringNil *String
	var objectNil *Object[string]
	var matchableNil *Matchable[testMatcher]
	var templateNil *Template
	var slicesNil *Slices[string, string]

	// Each case returns TRUE if the method reported success
	tests := map[string]func() bool{
		"Any.SetAny":    func() bool { return anyNil.SetAny("a", 1) },
		"Any.SetBool":   func() bool { return anyNil.SetBool("a", true) },
		"Any.SetFloat":  func() bool { return anyNil.SetFloat("a", 1) },
		"Any.SetInt":    func() bool { return anyNil.SetInt("a", 1) },
		"Any.SetInt64":  func() bool { return anyNil.SetInt64("a", 1) },
		"Any.SetString": func() bool { return anyNil.SetString("a", "b") },
		"Any.SetValue":  func() bool { return anyNil.SetValue(map[string]any{}) == nil },
		"Any.SetKey":    func() bool { return anyNil.SetKey("a", 1) == nil },
		"Any.Remove":    func() bool { return anyNil.Remove("a") },

		"Bool.SetBool":     func() bool { return boolNil.SetBool("a", true) },
		"Bool.Remove":      func() bool { return boolNil.Remove("a") },
		"Float.SetFloat":   func() bool { return floatNil.SetFloat("a", 1) },
		"Float.Remove":     func() bool { return floatNil.Remove("a") },
		"Int.SetInt":       func() bool { return intNil.SetInt("a", 1) },
		"Int.Remove":       func() bool { return intNil.Remove("a") },
		"Int64.SetInt64":   func() bool { return int64Nil.SetInt64("a", 1) },
		"Int64.Remove":     func() bool { return int64Nil.Remove("a") },
		"String.SetString": func() bool { return stringNil.SetString("a", "b") },
		"String.Remove":    func() bool { return stringNil.Remove("a") },
		"Object.SetKey":    func() bool { return objectNil.SetKey("a", "b") == nil },
		"Object.Remove":    func() bool { return objectNil.Remove("a") },
		"Matchable.Remove": func() bool { return matchableNil.Remove("a") },

		"Template.UnmarshalJSON": func() bool { return templateNil.UnmarshalJSON([]byte(`{}`)) == nil },
		"Template.SetAny":        func() bool { return templateNil.SetAny("a", 1) },
		"Template.SetBool":       func() bool { return templateNil.SetBool("a", true) },
		"Template.SetFloat":      func() bool { return templateNil.SetFloat("a", 1) },
		"Template.SetInt":        func() bool { return templateNil.SetInt("a", 1) },
		"Template.SetInt64":      func() bool { return templateNil.SetInt64("a", 1) },
		"Template.SetString":     func() bool { return templateNil.SetString("a", "b") },
		"Template.SetValue":      func() bool { return templateNil.SetValue(map[string]any{}) == nil },
		"Template.SetKey":        func() bool { return templateNil.SetKey("a", 1) == nil },
		"Template.Remove":        func() bool { return templateNil.Remove("a") },

		"Slices.Add": func() bool { slicesNil.Add("a", "b"); return false },
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				require.False(t, test())
			})
		})
	}
}

// TestNoPanic_Values proves that a nil expression or item matches nothing, and that a key no map
// can hold is not added.
func TestNoPanic_Values(t *testing.T) {

	tests := map[string]func(t *testing.T){

		"Match with a nil expression matches nothing": func(t *testing.T) {
			result := newTestMatchable().Match(nil)
			require.NotNil(t, result)
			require.Empty(t, result)
		},

		"MatchOne with a nil expression matches nothing": func(t *testing.T) {
			value, ok := newTestMatchable().MatchOne(nil)
			require.Zero(t, value)
			require.False(t, ok)
		},

		"Match and MatchOne with a typed-nil expression match nothing": func(t *testing.T) {
			var predicate *exp.Predicate

			result := newTestMatchable().Match(predicate)
			require.NotNil(t, result)
			require.Empty(t, result)

			value, ok := newTestMatchable().MatchOne(predicate)
			require.Zero(t, value)
			require.False(t, ok)
		},

		"Match skips a nil item": func(t *testing.T) {
			matchable := Matchable[*testMatcher]{"a": {Name: "apple"}, "b": nil}
			require.Equal(t, Matchable[*testMatcher]{"a": matchable["a"]}, matchable.Match(exp.All()))

			value, ok := Matchable[*testMatcher]{"b": nil}.MatchOne(exp.All())
			require.Nil(t, value)
			require.False(t, ok)
		},

		"Match skips a nil interface": func(t *testing.T) {
			matchable := Matchable[Matcher]{"a": testMatcher{Name: "apple"}, "b": nil}
			require.Equal(t, Matchable[Matcher]{"a": testMatcher{Name: "apple"}}, matchable.Match(exp.All()))
		},

		"Slices.Add skips a key that no map can hold": func(t *testing.T) {
			slices := Slices[any, string]{}
			slices.Add([]int{1}, "a")
			slices.Add("b", "c")
			require.Equal(t, Slices[any, string]{"b": {"c"}}, slices)
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() { test(t) })
		})
	}
}
