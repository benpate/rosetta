package schema

import (
	"testing"

	"github.com/davecgh/go-spew/spew"
	"github.com/stretchr/testify/require"
)

func TestArray_GetSet(t *testing.T) {
	value := make(testArrayA, 0)
	schema := New(testArrayA_Schema())

	{
		// Reading past the end of a list returns the element's zero value (BUG-234 follow-up 4)
		result, err := schema.Get(value, "0")
		require.NoError(t, err)
		require.Equal(t, "", result)
	}

	{
		require.NoError(t, schema.Set(&value, "0", "one"))
		result, err := schema.Get(value, "0")
		require.NoError(t, err)
		require.Equal(t, "one", result)
	}

	{
		require.NoError(t, schema.Set(&value, "1", "two"))
		result, err := schema.Get(value, "1")
		require.NoError(t, err)
		require.Equal(t, "two", result)
	}

	{
		require.Error(t, schema.Set(&value, "10", "out of bounds"))
	}
}

func TestArray_Validation(t *testing.T) {

	spew.Config.DisableMethods = true

	schema := New(Array{
		Items: String{MaxLength: 10},
	})

	{
		v := testArrayA{"one", "two", "three", "valid"}
		err := Validate(schema, &v)
		require.NoError(t, err)
		require.Equal(t, testArrayA{"one", "two", "three", "valid"}, v)
	}

	{
		// An item that exceeds MaxLength would require rewriting, so Validate rejects
		// it, even though it also truncates the item in place through the pointer.
		v := testArrayA{"one", "two", "three", "invalid because its way too long"}
		err := Validate(schema, &v)
		require.Error(t, err)
	}
}

func TestArray_Validation_Success(t *testing.T) {

	schema := New(Array{
		Items: String{MaxLength: 10},
	})

	v := testArrayA{"one", "two", "three", "valid"}
	err := Validate(schema, &v)
	require.NoError(t, err)
	require.Equal(t, testArrayA{"one", "two", "three", "valid"}, v)
}

func TestArray_Validation_ByValue(t *testing.T) {

	schema := New(Array{
		Items: String{MaxLength: 10},
	})

	// A testArrayA held by value is not an ArrayGetterSetter (SetIndex has a pointer receiver),
	// so it is validated through a pointer to a copy
	require.NoError(t, Validate(schema, testArrayA{"one", "two", "three", "valid"}))
	require.Error(t, Validate(schema, testArrayA{"this value is too long"}))
}
