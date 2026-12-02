package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// testKindStruct hands out pointers to its fields, as a model object does
type testKindStruct struct {
	Name string
	Data any
	Tags mapof.Any
}

func (t *testKindStruct) GetPointer(name string) (any, bool) {
	switch name {
	case "name":
		return &t.Name, true
	case "data":
		return &t.Data, true
	case "tags":
		return &t.Tags, true
	}
	return nil, false
}

// TestSet_WrongKindBeneathStruct pins that writing through a single value is a validation
// error beneath a struct, as it is beneath a map
func TestSet_WrongKindBeneathStruct(t *testing.T) {

	s := New(Object{Properties: ElementMap{
		"name": Object{Wildcard: String{}},
		"data": Any{},
		"tags": Object{Wildcard: String{}},
	}})

	t.Run("map parent is the control", func(t *testing.T) {
		value := mapof.Any{"name": "text"}
		err := s.Set(&value, "name.child", "x")
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
		require.Equal(t, "Expected a map or a list", derp.RootMessage(err))
	})

	t.Run("field is a single value", func(t *testing.T) {
		value := testKindStruct{Name: "text"}
		err := s.Set(&value, "name.child", "x")
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
		require.Equal(t, "Expected a map or a list", derp.RootMessage(err))
		require.Equal(t, "text", value.Name)
	})

	t.Run("field holds a single value", func(t *testing.T) {
		value := testKindStruct{Data: "text"}
		err := s.Set(&value, "data.child", "x")
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
		require.Equal(t, "text", value.Data)
	})

	t.Run("field is a map", func(t *testing.T) {
		value := testKindStruct{}
		require.NoError(t, s.Set(&value, "tags.child", "x"))
		require.Equal(t, mapof.Any{"child": "x"}, value.Tags)
	})

	t.Run("field holds a map", func(t *testing.T) {
		value := testKindStruct{Data: mapof.Any{"keep": "1"}}
		err := s.Set(&value, "data.child", "x")
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err), "an `any` field is not writable, which is not the data's fault")
	})

	t.Run("field holds nothing", func(t *testing.T) {
		value := testKindStruct{}
		err := s.Set(&value, "data.child", "x")
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err), "an `any` field is not writable, which is not the data's fault")
	})
}
