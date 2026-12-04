package schema

import (
	"testing"

	"github.com/benpate/exp"
	"github.com/stretchr/testify/require"
)

func TestSchema_Wildcard(t *testing.T) {
	schema := Wildcard()
	require.Equal(t, Any{}, schema.Element)
}

func TestSchema_GetElement_NilElement(t *testing.T) {
	schema := Schema{}
	_, ok := schema.GetElement("anything")
	require.False(t, ok)
}

func TestSchema_GetArrayElement(t *testing.T) {
	schema := New(Object{Properties: ElementMap{"list": Array{Items: String{}}}})

	element, ok := schema.GetArrayElement("list")
	require.True(t, ok)
	require.Equal(t, String{}, element.Items)
}

func TestSchema_GetArrayElement_FromAny(t *testing.T) {
	// An "Any" element resolves to an array of Any
	schema := New(Any{})

	element, ok := schema.GetArrayElement("anything")
	require.True(t, ok)
	require.Equal(t, Any{}, element.Items)
}

func TestSchema_GetArrayElement_WrongType(t *testing.T) {
	schema := New(Object{Properties: ElementMap{"name": String{}}})

	_, ok := schema.GetArrayElement("name")
	require.False(t, ok)
}

func TestSchema_GetBooleanElement(t *testing.T) {
	schema := New(Object{Properties: ElementMap{"active": Boolean{}}})

	_, ok := schema.GetBooleanElement("active")
	require.True(t, ok)

	_, ok = schema.GetBooleanElement("missing")
	require.False(t, ok)
}

func TestSchema_GetIntegerElement(t *testing.T) {
	schema := New(Object{Properties: ElementMap{"age": Integer{}}})

	_, ok := schema.GetIntegerElement("age")
	require.True(t, ok)

	_, ok = schema.GetIntegerElement("missing")
	require.False(t, ok)
}

func TestSchema_GetNumberElement(t *testing.T) {
	schema := New(Object{Properties: ElementMap{"lat": Number{}}})

	_, ok := schema.GetNumberElement("lat")
	require.True(t, ok)

	_, ok = schema.GetNumberElement("missing")
	require.False(t, ok)
}

func TestSchema_GetObjectElement(t *testing.T) {
	schema := New(Object{Properties: ElementMap{"child": Object{}}})

	_, ok := schema.GetObjectElement("child")
	require.True(t, ok)

	_, ok = schema.GetObjectElement("missing")
	require.False(t, ok)
}

func TestSchema_GetStringElement(t *testing.T) {
	schema := New(Object{Properties: ElementMap{"name": String{}}})

	_, ok := schema.GetStringElement("name")
	require.True(t, ok)

	_, ok = schema.GetStringElement("missing")
	require.False(t, ok)
}

func TestSchema_Inherit_NilElement(t *testing.T) {
	// Inheriting into an empty schema adopts the parent's element
	child := Schema{}
	parent := New(String{})

	child.Inherit(parent)
	require.Equal(t, String{}, child.Element)
}

func TestSchema_Inherit_ExistingElement(t *testing.T) {
	child := New(Object{Properties: ElementMap{"a": String{}}})
	parent := New(Object{Properties: ElementMap{"b": Integer{}}})

	child.Inherit(parent)

	object := child.Element.(Object)
	require.Contains(t, object.Properties, "b")
}

// REGRESSION: Object.Inherit has a value receiver, so it cannot allocate a Properties
// map for its caller.  Inheriting into an Object that declares no properties of its own
// used to allocate that map on the local copy and discard every inherited property.
func TestSchema_Inherit_NilProperties(t *testing.T) {

	child := New(Object{})
	parent := New(Object{Properties: ElementMap{"name": String{MaxLength: 10}}})

	child.Inherit(parent)

	element, ok := child.GetElement("name")
	require.True(t, ok)
	require.Equal(t, String{MaxLength: 10}, element)
}

// REGRESSION: the same silent drop, one level down -- a nested Object that declares no
// properties of its own.
func TestSchema_Inherit_NestedNilProperties(t *testing.T) {

	child := New(Object{Properties: ElementMap{"person": Object{}}})
	parent := New(Object{Properties: ElementMap{
		"person": Object{Properties: ElementMap{"name": String{MaxLength: 10}}},
	}})

	child.Inherit(parent)

	element, ok := child.GetElement("person.name")
	require.True(t, ok)
	require.Equal(t, String{MaxLength: 10}, element)
}

// Inheriting into a nested Object that already declares properties keeps both its own
// properties and the parent's.
func TestSchema_Inherit_NestedMerge(t *testing.T) {

	child := New(Object{Properties: ElementMap{
		"person": Object{Properties: ElementMap{"nickname": String{}}},
	}})

	parent := New(Object{Properties: ElementMap{
		"person": Object{Properties: ElementMap{"name": String{MaxLength: 10}}},
	}})

	child.Inherit(parent)

	_, hasNickname := child.GetElement("person.nickname")
	_, hasName := child.GetElement("person.name")
	require.True(t, hasNickname)
	require.True(t, hasName)
}

// A child property definition wins over the parent's definition of the same name.
func TestSchema_Inherit_ChildWins(t *testing.T) {

	child := New(Object{Properties: ElementMap{"name": String{MaxLength: 5}}})
	parent := New(Object{Properties: ElementMap{"name": String{MaxLength: 99}}})

	child.Inherit(parent)

	element, ok := child.GetElement("name")
	require.True(t, ok)
	require.Equal(t, String{MaxLength: 5}, element)
}

func TestSchema_AllProperties(t *testing.T) {
	schema := New(Object{Properties: ElementMap{"name": String{}}})
	require.Equal(t, String{}, schema.AllProperties()["name"])
}

func TestSchema_Match_Operators(t *testing.T) {
	schema := New(testStructB_Schema())
	value := newTestStructB()

	cases := []struct {
		operator string
		field    string
		value    any
		expected bool
	}{
		{exp.OperatorEqual, "name", value.Name, true},
		{exp.OperatorNotEqual, "name", "different", true},
		{exp.OperatorGreaterThan, "age", value.Age - 1, true},
		{exp.OperatorLessThan, "age", value.Age + 1, true},
		{exp.OperatorGreaterOrEqual, "age", value.Age, true},
		{exp.OperatorLessOrEqual, "age", value.Age, true},
	}

	for _, c := range cases {
		predicate := exp.Predicate{Field: c.field, Operator: c.operator, Value: c.value}
		match, err := schema.Match(value, predicate)
		require.NoError(t, err)
		require.Equal(t, c.expected, match, "operator %s", c.operator)
	}
}

func TestSchema_Match_UnknownField(t *testing.T) {
	schema := New(testStructB_Schema())

	predicate := exp.Predicate{Field: "does-not-exist", Operator: exp.OperatorEqual, Value: "x"}
	match, err := schema.Match(newTestStructB(), predicate)

	require.Error(t, err)
	require.False(t, match)
}

// TestSchema_Inherit_LeavesParentsUnchanged proves that inheriting from two parents changes
// neither one. A nested Object taken from the first parent used to share its Properties map,
// so the second parent's fields were written into the first.
func TestSchema_Inherit_LeavesParentsUnchanged(t *testing.T) {

	newParentA := func() Schema {
		return New(Object{Properties: ElementMap{
			"data": Object{Properties: ElementMap{
				"a":    String{},
				"deep": Object{Properties: ElementMap{"x": String{}}},
			}},
		}})
	}

	newParentB := func() Schema {
		return New(Object{Properties: ElementMap{
			"data": Object{Properties: ElementMap{
				"b":    Integer{},
				"deep": Object{Properties: ElementMap{"y": Boolean{}}},
			}},
		}})
	}

	parentA := newParentA()
	parentB := newParentB()

	// A child that declares no "data" of its own takes it from the first parent
	child := New(Object{Properties: ElementMap{"title": String{}}})
	child.Inherit(parentA)
	child.Inherit(parentB)

	// The child holds the merged result, at both depths
	for _, path := range []string{"title", "data.a", "data.b", "data.deep.x", "data.deep.y"} {
		_, ok := child.GetElement(path)
		require.True(t, ok, "child is missing %s", path)
	}

	// Neither parent has changed
	require.Equal(t, newParentA(), parentA)
	require.Equal(t, newParentB(), parentB)
}

// TestSchema_Inherit_EmptyChildLeavesParentsUnchanged covers a child with no element at all,
// which takes the first parent's whole element and then merges the second into it.
func TestSchema_Inherit_EmptyChildLeavesParentsUnchanged(t *testing.T) {

	parentA := New(Object{Properties: ElementMap{"a": String{}}})
	parentB := New(Object{Properties: ElementMap{"b": Integer{}}})

	child := Schema{}
	child.Inherit(parentA)
	child.Inherit(parentB)

	_, ok := child.GetElement("a")
	require.True(t, ok)

	_, ok = child.GetElement("b")
	require.True(t, ok)

	// The second parent's field must not appear in the first parent
	require.Equal(t, New(Object{Properties: ElementMap{"a": String{}}}), parentA)
	require.Equal(t, New(Object{Properties: ElementMap{"b": Integer{}}}), parentB)
}
