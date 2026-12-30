package schema

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// testNilPointers returns a nil pointer of the right type for every scalar property
type testNilPointers struct{}

// GetPointer returns a typed nil pointer, as a struct with an unset pointer field would
func (testNilPointers) GetPointer(name string) (any, bool) {

	switch name {
	case "bool":
		return (*bool)(nil), true
	case "float":
		return (*float64)(nil), true
	case "int":
		return (*int)(nil), true
	case "int64":
		return (*int64)(nil), true
	case "string":
		return (*string)(nil), true
	}

	return nil, false
}

// TestNilPointer_Scalar confirms that a nil pointer to a scalar is refused with an error, and does not panic
func TestNilPointer_Scalar(t *testing.T) {

	s := New(Object{Properties: ElementMap{
		"bool":   Boolean{},
		"float":  Number{},
		"int":    Integer{},
		"int64":  Integer{BitSize: 64},
		"string": String{},
	}})

	for _, name := range []string{"bool", "float", "int", "int64", "string"} {

		// A nil pointer from a struct
		_, err := s.Get(&testNilPointers{}, name)
		require.Error(t, err, name)
		require.Error(t, s.Set(&testNilPointers{}, name, "1"), name)

		// A nil pointer held in a map
		pointer, _ := testNilPointers{}.GetPointer(name)
		_, err = s.Get(mapof.Any{name: pointer}, name)
		require.Error(t, err, name)
		require.NoError(t, s.Validate(&mapof.Any{name: pointer}), name)
	}
}
