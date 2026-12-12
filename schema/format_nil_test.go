package schema

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema/format"
	"github.com/stretchr/testify/require"
)

// TestBuildFormat_NilGenerator proves that a format whose Generator returns nil refuses every value
func TestBuildFormat_NilGenerator(t *testing.T) {

	// Register a Generator that returns nil, and remove it when the test ends
	formatsFrozen.Store(false)
	UseFormat("test-nil-format", func(string) format.StringFormat { return nil })

	t.Cleanup(func() {
		delete(formats, "test-nil-format")
	})

	schema := New(Object{
		Properties: ElementMap{
			"value": String{Format: "test-nil-format"},
		},
	})

	value := mapof.Any{}

	require.NotPanics(t, func() {
		err := schema.Set(&value, "value", "hello")
		require.Error(t, err)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
	})

	require.NotPanics(t, func() {
		err := schema.Validate(mapof.Any{"value": "hello"})
		require.Error(t, err)
	})
}

// TestSchema_NilReceiver proves that every pointer method on Schema and its elements is safe on nil
func TestSchema_NilReceiver(t *testing.T) {

	data := map[string]any{"type": "string"}

	require.NotPanics(t, func() {
		(*Schema)(nil).Inherit(New(String{}))
		require.Empty(t, (*Schema)(nil).AllProperties())
		require.Error(t, (*Schema)(nil).UnmarshalJSON([]byte(`{"type":"string"}`)))
		require.Error(t, (*Schema)(nil).UnmarshalMap(data))
		require.Error(t, (*Any)(nil).UnmarshalMap(data))
		require.Error(t, (*Array)(nil).UnmarshalMap(data))
		require.Error(t, (*Boolean)(nil).UnmarshalMap(data))
		require.Error(t, (*Integer)(nil).UnmarshalMap(data))
		require.Error(t, (*Number)(nil).UnmarshalMap(data))
		require.Error(t, (*Object)(nil).UnmarshalMap(data))
		require.Error(t, (*String)(nil).UnmarshalMap(data))
	})
}
