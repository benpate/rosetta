package schema

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// TestNilElement_Array checks that an Array built in Go with no Items element is walked, marshaled,
// and validated without a panic.  Nothing below the Array can be found, so a path into it is refused.
func TestNilElement_Array(t *testing.T) {

	element := Array{MaxLength: 3}
	s := New(Object{Properties: ElementMap{"tags": element}})
	value := mapof.Any{"tags": sliceof.Any{"a"}}

	require.NotPanics(t, func() {

		// The Array itself is found, and nothing below it
		self, ok := element.GetElement("")
		require.True(t, ok)
		require.Equal(t, element, self)

		_, ok = element.GetElement("0")
		require.False(t, ok)

		_, ok = element.GetElement("0.name")
		require.False(t, ok)

		// Items is left out of the marshaled map, and the other fields are kept
		marshaled := element.MarshalMap()
		require.NotContains(t, marshaled, "items")
		require.Equal(t, 3, marshaled["maxLength"])

		_, err := s.MarshalJSON()
		require.NoError(t, err)

		// A path into the Array is an error, and never a panic
		_, err = s.Get(value, "tags.0")
		require.Error(t, err)

		require.Error(t, s.Set(&value, "tags.0", "b"))
		require.False(t, s.Remove(&value, "tags.0"))
		require.Equal(t, "a", value["tags"].(sliceof.Any)[0])
	})
}

// TestNilElement_Object checks that an Object built in Go with a nil child element treats that
// child as an undeclared property at every site that walks its Properties.
func TestNilElement_Object(t *testing.T) {

	element := Object{Properties: ElementMap{"hole": nil, "name": String{Default: "anon"}}}
	s := New(element)

	require.NotPanics(t, func() {

		// The nil child, and anything below it, is not found
		_, ok := element.GetElement("hole")
		require.False(t, ok)

		_, ok = element.GetElement("hole.deeper")
		require.False(t, ok)

		// The nil child is left out of the marshaled map, the defaults, and the flattened properties
		properties := element.MarshalMap()["properties"].(map[string]any)
		require.NotContains(t, properties, "hole")
		require.Contains(t, properties, "name")

		defaults := element.DefaultValue().(map[string]any)
		require.NotContains(t, defaults, "hole")
		require.Equal(t, "anon", defaults["name"])

		require.NotContains(t, element.AllProperties(), "hole")
		require.Contains(t, element.AllProperties(), "name")

		// A value at the nil child's key is neither validated nor refused, with the key present or absent
		require.NoError(t, s.Validate(mapof.Any{"hole": "anything", "name": "x"}))
		require.NoError(t, s.Validate(mapof.Any{"name": "x"}))

		// A required-if condition elsewhere in the Object is still evaluated
		conditional := New(Object{Properties: ElementMap{"hole": nil, "name": String{RequiredIf: "name is x"}}})
		require.NoError(t, conditional.Validate(mapof.Any{"name": "y"}))

		// A path to the nil child is an error, and never a panic
		value := mapof.Any{"hole": "anything"}
		_, err := s.Get(value, "hole")
		require.Error(t, err)

		require.Error(t, s.Set(&value, "hole", "b"))
		require.False(t, s.Remove(&value, "hole"))
		require.Equal(t, "anything", value["hole"])
	})
}

// TestNilElement_Inherit checks that a nil child takes the parent's definition, as an undeclared
// property does.
func TestNilElement_Inherit(t *testing.T) {

	parent := Object{Properties: ElementMap{"hole": String{Default: "from-parent"}}}

	require.NotPanics(t, func() {

		child := inheritElement(Object{Properties: ElementMap{"hole": nil}}, parent)
		require.Equal(t, String{Default: "from-parent"}, child.(Object).Properties["hole"])

		// The copy is the parent's own definition, and the parent is unchanged
		require.Equal(t, String{Default: "from-parent"}, parent.Properties["hole"])
	})
}
