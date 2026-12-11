package sliceof

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// groupItem reads its field through a VALUE receiver, so a nil *groupItem panics when called.
type groupItem struct {
	Name string
}

// GetStringOK returns the name for the "name" field.
func (item groupItem) GetStringOK(name string) (string, bool) {
	if name == "name" {
		return item.Name, true
	}
	return "", false
}

// TestNoPanic_NilReceiver proves that every pointer method on every sliceof type returns its
// natural failure for a nil receiver.
func TestNoPanic_NilReceiver(t *testing.T) {

	var anyNil *Any
	var floatNil *Float
	var intNil *Int
	var stringNil *String
	var mapOfAnyNil *MapOfAny
	var mapOfStringNil *MapOfString
	var objectNil *Object[string]

	// Each case returns TRUE if the method reported success
	tests := map[string]func() bool{
		"Any.Append":          func() bool { anyNil.Append(1); return false },
		"Any.GetPointer":      func() bool { _, ok := anyNil.GetPointer("0"); return ok },
		"Any.GetPointer/last": func() bool { _, ok := anyNil.GetPointer("last"); return ok },
		"Any.SetIndex":        func() bool { return anyNil.SetIndex(0, 1) },
		"Any.SetAny":          func() bool { return anyNil.SetAny("0", 1) },
		"Any.SetBool":         func() bool { return anyNil.SetBool("0", true) },
		"Any.SetInt":          func() bool { return anyNil.SetInt("0", 1) },
		"Any.SetInt64":        func() bool { return anyNil.SetInt64("0", 1) },
		"Any.SetFloat":        func() bool { return anyNil.SetFloat("0", 1) },
		"Any.SetString":       func() bool { return anyNil.SetString("0", "a") },
		"Any.SetValue":        func() bool { return anyNil.SetValue([]any{1}) == nil },
		"Any.Remove":          func() bool { return anyNil.Remove("0") },
		"Any.RemoveAt":        func() bool { return anyNil.RemoveAt(0) },

		"Float.Append":   func() bool { floatNil.Append(1); return false },
		"Float.SetIndex": func() bool { return floatNil.SetIndex(0, 1) },
		"Float.SetFloat": func() bool { return floatNil.SetFloat("last", 1) },
		"Float.SetValue": func() bool { return floatNil.SetValue([]float64{1}) == nil },
		"Float.Remove":   func() bool { return floatNil.Remove("0") },
		"Float.RemoveAt": func() bool { return floatNil.RemoveAt(0) },

		"Int.Append":   func() bool { intNil.Append(1); return false },
		"Int.SetIndex": func() bool { return intNil.SetIndex(0, 1) },
		"Int.SetInt":   func() bool { return intNil.SetInt("next", 1) },
		"Int.SetValue": func() bool { return intNil.SetValue([]int{1}) == nil },
		"Int.Remove":   func() bool { return intNil.Remove("0") },
		"Int.RemoveAt": func() bool { return intNil.RemoveAt(0) },

		"String.Append":    func() bool { stringNil.Append("a"); return false },
		"String.SetIndex":  func() bool { return stringNil.SetIndex(0, "a") },
		"String.SetString": func() bool { return stringNil.SetString("last", "a") },
		"String.SetValue":  func() bool { return stringNil.SetValue([]string{"a"}) == nil },
		"String.Remove":    func() bool { return stringNil.Remove("0") },
		"String.RemoveAt":  func() bool { return stringNil.RemoveAt(0) },

		"MapOfAny.Append":     func() bool { mapOfAnyNil.Append(mapof.Any{}); return false },
		"MapOfAny.GetPointer": func() bool { _, ok := mapOfAnyNil.GetPointer("next"); return ok },
		"MapOfAny.SetIndex":   func() bool { return mapOfAnyNil.SetIndex(0, mapof.Any{}) },
		"MapOfAny.SetValue":   func() bool { return mapOfAnyNil.SetValue(MapOfAny{}) == nil },
		"MapOfAny.Remove":     func() bool { return mapOfAnyNil.Remove("0") },
		"MapOfAny.RemoveAt":   func() bool { return mapOfAnyNil.RemoveAt(0) },

		"MapOfString.Append":     func() bool { mapOfStringNil.Append(mapof.String{}); return false },
		"MapOfString.GetPointer": func() bool { _, ok := mapOfStringNil.GetPointer("next"); return ok },
		"MapOfString.SetIndex":   func() bool { return mapOfStringNil.SetIndex(0, mapof.String{}) },
		"MapOfString.SetValue":   func() bool { return mapOfStringNil.SetValue(MapOfString{}) == nil },
		"MapOfString.Remove":     func() bool { return mapOfStringNil.Remove("0") },
		"MapOfString.RemoveAt":   func() bool { return mapOfStringNil.RemoveAt(0) },

		"Object.Append":     func() bool { objectNil.Append("a"); return false },
		"Object.GetPointer": func() bool { _, ok := objectNil.GetPointer("next"); return ok },
		"Object.SetIndex":   func() bool { return objectNil.SetIndex(0, "a") },
		"Object.SetValue":   func() bool { return objectNil.SetValue(Object[string]{}) == nil },
		"Object.Remove":     func() bool { return objectNil.Remove("0") },
		"Object.RemoveAt":   func() bool { return objectNil.RemoveAt(0) },
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				require.False(t, test())
			})
		})
	}
}

// TestNoPanic_Callbacks proves that a nil predicate matches nothing, that uncomparable values are
// compared by contents, and that a nil item in a grouped slice reads as an empty field.
func TestNoPanic_Callbacks(t *testing.T) {

	tests := map[string]func(t *testing.T){

		"Filter with a nil predicate keeps nothing": func(t *testing.T) {
			require.Empty(t, Any{1}.Filter(nil))
			require.Empty(t, Float{1}.Filter(nil))
			require.Empty(t, Int{1}.Filter(nil))
			require.Empty(t, MapOfAny{{}}.Filter(nil))
			require.Empty(t, MapOfString{{}}.Filter(nil))
			require.Empty(t, Object[string]{"a"}.Filter(nil))
		},

		"Find with a nil predicate finds nothing": func(t *testing.T) {
			_, ok := Any{1}.Find(nil)
			require.False(t, ok)
			_, ok = Float{1}.Find(nil)
			require.False(t, ok)
			_, ok = Int{1}.Find(nil)
			require.False(t, ok)
			_, ok = String{"a"}.Find(nil)
			require.False(t, ok)
			_, ok = MapOfAny{{}}.Find(nil)
			require.False(t, ok)
			_, ok = MapOfString{{}}.Find(nil)
			require.False(t, ok)
			_, ok = Object[string]{"a"}.Find(nil)
			require.False(t, ok)
		},

		"Contains with a nil predicate finds nothing": func(t *testing.T) {
			require.False(t, MapOfAny{{}}.Contains(nil))
			require.False(t, MapOfString{{}}.Contains(nil))
			require.False(t, Object[string]{"a"}.Contains(nil))
		},

		"Any compares uncomparable values by contents": func(t *testing.T) {
			values := Any{"a", []int{1}, map[string]any{"b": 2}}
			require.True(t, values.Contains([]int{1}))
			require.False(t, values.Contains([]int{2}))
			require.True(t, values.ContainsInterface(map[string]any{"b": 2}))
			require.True(t, values.ContainsAny([]int{9}, []int{1}))
			require.True(t, values.ContainsAll([]int{1}, "a"))
			require.False(t, values.ContainsAll([]int{1}, "z"))
			require.True(t, values.Equal([]any{"a", []int{1}, map[string]any{"b": 2}}))
			require.False(t, values.Equal([]any{"a", []int{2}, map[string]any{"b": 2}}))
		},

		"Object.SetValue refuses a nil pointer": func(t *testing.T) {
			target := Object[string]{"a"}
			require.Error(t, target.SetValue((*Object[string])(nil)))
			require.Equal(t, Object[string]{"a"}, target)
		},

		"AnyGrouper reads a nil item as an empty field": func(t *testing.T) {
			grouper := Any{&groupItem{"a"}, (*groupItem)(nil), (*groupItem)(nil), &groupItem{"b"}}.GroupBy("name")
			require.True(t, grouper.IsHeader(1))
			require.False(t, grouper.IsHeader(2))
			require.True(t, grouper.IsHeader(3))
			require.True(t, grouper.IsFooter(0))
			require.False(t, grouper.IsFooter(1))
			require.True(t, grouper.IsFooter(2))
		},

		"ObjectGrouper reads a nil item as an empty field": func(t *testing.T) {
			grouper := Object[*groupItem]{{"a"}, nil, nil, {"b"}}.GroupBy("name")
			require.True(t, grouper.IsHeader(1))
			require.False(t, grouper.IsHeader(2))
			require.True(t, grouper.IsHeader(3))
			require.True(t, grouper.IsFooter(0))
			require.False(t, grouper.IsFooter(1))
			require.True(t, grouper.IsFooter(2))
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() { test(t) })
		})
	}
}
