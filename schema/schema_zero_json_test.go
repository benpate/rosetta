package schema

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// zeroSchemaHolder stands in for a record that embeds a Schema it may leave unset
type zeroSchemaHolder struct {
	Name   string `json:"name"`
	Schema Schema `json:"schema"`
}

func TestSchema_ZeroJSON(t *testing.T) {

	t.Run("null unmarshals to a zero Schema", func(t *testing.T) {
		var schema Schema
		require.NoError(t, schema.UnmarshalJSON([]byte("null")))
		require.True(t, isNil(schema.Element))
		require.Empty(t, schema.ID)
	})

	t.Run("MarshalJSON round-trips", func(t *testing.T) {
		data, err := Schema{}.MarshalJSON()
		require.NoError(t, err)

		var schema Schema
		require.NoError(t, schema.UnmarshalJSON(data))
		require.Equal(t, Schema{}, schema)
	})

	t.Run("MarshalMap round-trips", func(t *testing.T) {
		var schema Schema
		require.NoError(t, schema.UnmarshalMap(Schema{}.MarshalMap()))
		require.Equal(t, Schema{}, schema)
	})

	t.Run("a record with an unset Schema round-trips", func(t *testing.T) {
		data, err := json.Marshal(zeroSchemaHolder{Name: "x"})
		require.NoError(t, err)
		require.JSONEq(t, `{"name":"x","schema":null}`, string(data))

		var holder zeroSchemaHolder
		require.NoError(t, json.Unmarshal(data, &holder))
		require.Equal(t, "x", holder.Name)
		require.True(t, isNil(holder.Schema.Element))
	})

	t.Run("null resets a populated Schema", func(t *testing.T) {
		schema := Schema{ID: "abc", Comment: "note", Element: String{}}
		require.NoError(t, schema.UnmarshalJSON([]byte("null")))
		require.Equal(t, Schema{}, schema)
	})

	t.Run("a populated Schema still round-trips", func(t *testing.T) {
		original := Schema{ID: "abc", Comment: "note", Element: String{MaxLength: 3}}
		data, err := original.MarshalJSON()
		require.NoError(t, err)

		var schema Schema
		require.NoError(t, schema.UnmarshalJSON(data))
		require.Equal(t, "abc", schema.ID)
		require.Equal(t, "note", schema.Comment)
		require.IsType(t, String{}, schema.Element)
	})

	t.Run("a map with no type is still refused", func(t *testing.T) {
		var schema Schema
		require.Error(t, schema.UnmarshalJSON([]byte(`{"$id":"abc"}`)))
		require.Error(t, schema.UnmarshalJSON([]byte(`{"type":"not-a-real-type"}`)))
	})
}
