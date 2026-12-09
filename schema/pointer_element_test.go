package schema

import (
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// pointerSchema is an Object whose every child, and whose Array's Items, is built as a pointer
func pointerSchema() Schema {
	return New(&Object{Properties: ElementMap{
		"name":  &String{MaxLength: 3},
		"count": &Integer{},
		"ratio": &Number{},
		"flag":  &Boolean{},
		"any":   &Any{},
		"tags":  &Array{Items: &Object{Properties: ElementMap{"label": &String{MaxLength: 2}}}},
		"sub":   &Object{Properties: ElementMap{"inner": &String{Enum: []string{"a", "b"}}}},
	}})
}

// TestPointerElement_Validate checks that an element built as a pointer is read as the value it
// points to, so that Validate and Normalize apply its rules instead of refusing it as unknown.
func TestPointerElement_Validate(t *testing.T) {

	s := pointerSchema()

	// A root pointer element validates, clamps, and refuses as the value does
	root := New(&String{MaxLength: 3})
	require.NoError(t, root.Validate("ab"))

	err := root.Validate("abcdef")
	require.Error(t, err)
	require.Equal(t, 422, derp.ErrorCode(err))

	// Every pointer child applies its own rules
	ok := mapof.Any{"name": "ab", "count": 1, "ratio": 1.5, "flag": true, "any": "x", "tags": sliceof.Any{mapof.Any{"label": "ok"}}, "sub": mapof.Any{"inner": "a"}}
	require.NoError(t, s.Validate(ok))

	tooLong := mapof.Any{"name": "abcdef"}
	err = s.Validate(tooLong)
	require.Error(t, err)
	require.Equal(t, 422, derp.ErrorCode(err))

	clamped := mapof.Any{"name": "abcdef"}
	rewrites, err := s.Normalize(&clamped)
	require.NoError(t, err)
	require.Equal(t, []string{"name"}, rewrites)
	require.Equal(t, "abc", clamped["name"])

	// A pointer Items element, and a pointer child beneath it, are applied to each item
	badItem := mapof.Any{"tags": sliceof.Any{mapof.Any{"label": "long"}}}
	err = s.Validate(badItem)
	require.Error(t, err)
	require.Equal(t, 422, derp.ErrorCode(err))

	// A pointer Object's own pointer child is applied
	badEnum := mapof.Any{"sub": mapof.Any{"inner": "zzz"}}
	err = s.Validate(badEnum)
	require.Error(t, err)
	require.Equal(t, 422, derp.ErrorCode(err))

	// A pointer Wildcard describes the keys no property names
	wild := New(Object{Wildcard: &String{MaxLength: 1}})
	err = wild.Validate(mapof.Any{"k": "long"})
	require.Error(t, err)
	require.Equal(t, 422, derp.ErrorCode(err))
}

// TestPointerElement_Accessors checks that Get, Set, Remove, and the element lookups treat a pointer
// element as the value it points to.
func TestPointerElement_Accessors(t *testing.T) {

	s := pointerSchema()
	value := mapof.Any{}

	require.NoError(t, s.Set(&value, "name", "abcdef"))
	require.Equal(t, "abc", value["name"])

	require.NoError(t, s.Set(&value, "sub.inner", "b"))
	require.NoError(t, s.Set(&value, "tags.0.label", "ok"))
	require.NoError(t, s.Set(&value, "count", 7))

	got, err := s.Get(value, "tags.0.label")
	require.NoError(t, err)
	require.Equal(t, "ok", got)

	got, err = s.Get(value, "count")
	require.NoError(t, err)
	require.Equal(t, 7, got)

	require.True(t, s.Remove(&value, "name"))
	require.NotContains(t, value, "name")

	// Element lookups return values
	_, isString := s.GetStringElement("name")
	require.True(t, isString)

	_, isArray := s.GetArrayElement("tags")
	require.True(t, isArray)

	for name, property := range s.Element.AllProperties() {
		switch property.(type) {
		case String, Integer, Number, Boolean, Any, Array, Object:
		default:
			t.Fatalf("AllProperties returned %T for %s", property, name)
		}
	}

	// A root pointer Any bounds a write into a list, as the value does
	list := sliceof.Any{}
	err = New(&Any{}).Set(&list, "5", "x")
	require.Error(t, err)
	require.Equal(t, 422, derp.ErrorCode(err))
	require.Equal(t, 0, list.Length())

	// A root pointer element is a single value, which Normalize cannot rewrite in place
	_, err = New(&String{MaxLength: 3}).Normalize("abcdef")
	require.Error(t, err)
	require.Equal(t, 422, derp.ErrorCode(err))
}

// TestPointerElement_Inherit checks that inheritance reads a pointer parent and a pointer child
// as the Objects they point to.
func TestPointerElement_Inherit(t *testing.T) {

	parent := &Object{Properties: ElementMap{"a": String{Default: "from-parent"}}}

	// A pointer parent passes its properties down
	merged := inheritElement(Object{Properties: ElementMap{"b": String{}}}, parent)
	require.Equal(t, String{Default: "from-parent"}, merged.(Object).Properties["a"])

	// A pointer child with no Properties map still receives them
	merged = inheritElement(&Object{}, parent)
	require.Equal(t, String{Default: "from-parent"}, merged.(Object).Properties["a"])

	// A Schema built on a pointer Object inherits too
	child := New(&Object{})
	child.Inherit(New(parent))
	_, found := child.GetElement("a")
	require.True(t, found)

	// Inherit itself reads a pointer parent
	direct := Object{Properties: ElementMap{}}
	direct.Inherit(parent)
	require.Equal(t, String{Default: "from-parent"}, direct.Properties["a"])

	// A pointer Object taken from the parent is copied as a value with its own Properties map
	nestedParent := Object{Properties: ElementMap{"nested": &Object{Properties: ElementMap{"x": String{}}}}}
	copied := inheritElement(Object{Properties: ElementMap{}}, nestedParent)
	nested, isObject := copied.(Object).Properties["nested"].(Object)
	require.True(t, isObject)

	nested.Properties["added"] = String{}
	require.NotContains(t, nestedParent.Properties["nested"].(*Object).Properties, "added")
}

// TestPointerElement_Nil checks that a nil pointer element is an undeclared one.
func TestPointerElement_Nil(t *testing.T) {

	var missing *String
	s := New(Object{Properties: ElementMap{"hole": missing, "name": String{}}})

	require.NotPanics(t, func() {
		require.NoError(t, s.Validate(mapof.Any{"hole": "anything", "name": "x"}))
		require.NotContains(t, s.MarshalMap()["properties"], "hole")
	})

	require.True(t, isNil(unwrapElement(missing)))
	require.True(t, isNil(unwrapElement(nil)))
	require.Equal(t, String{MaxLength: 3}, unwrapElement(&String{MaxLength: 3}))
	require.Equal(t, String{MaxLength: 3}, unwrapElement(String{MaxLength: 3}))
}
