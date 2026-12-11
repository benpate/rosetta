package convert

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

// secretHolder keeps every value in an unexported field, which reflection can see but not read out
type secretHolder struct {
	number int
	text   string
	flag   bool
	list   []any
	names  map[string]any
}

// unexportedFields returns a reflect.Value for each field of a secretHolder.
// reflect.Value.Interface() panics on every one of them.
func unexportedFields() map[string]reflect.Value {

	holder := reflect.ValueOf(secretHolder{
		number: 1,
		text:   "planted-secret",
		flag:   true,
		list:   []any{"planted-secret"},
		names:  map[string]any{"key": "planted-secret"},
	})

	return map[string]reflect.Value{
		"int":    holder.Field(0),
		"string": holder.Field(1),
		"bool":   holder.Field(2),
		"slice":  holder.Field(3),
		"map":    holder.Field(4),
	}
}

// TestUnexportedField_Interface confirms that Interface returns nil for a value it cannot read out
func TestUnexportedField_Interface(t *testing.T) {

	for name, field := range unexportedFields() {
		require.False(t, field.CanInterface(), name)
		require.Nil(t, Interface(field), name)
	}
}

// TestUnexportedField_Scalars confirms that every scalar converter returns its default for an unexported field
func TestUnexportedField_Scalars(t *testing.T) {

	for name, field := range unexportedFields() {

		stringResult, stringOk := StringOk(field, "default")
		require.Equal(t, "default", stringResult, name)
		require.False(t, stringOk, name)

		intResult, intOk := IntOk(field, 7)
		require.Equal(t, 7, intResult, name)
		require.False(t, intOk, name)

		int32Result, int32Ok := Int32Ok(field, 7)
		require.Equal(t, int32(7), int32Result, name)
		require.False(t, int32Ok, name)

		int64Result, int64Ok := Int64Ok(field, 7)
		require.Equal(t, int64(7), int64Result, name)
		require.False(t, int64Ok, name)

		floatResult, floatOk := FloatOk(field, 7)
		require.Equal(t, float64(7), floatResult, name)
		require.False(t, floatOk, name)

		boolResult, boolOk := BoolOk(field, false)
		require.False(t, boolResult, name)
		require.False(t, boolOk, name)

		require.Empty(t, JoinString(field, ","), name)
		require.Equal(t, NullInt(nil), NullInt(field), name)
	}
}

// TestUnexportedField_Containers confirms that every slice and map converter returns an empty result for an
// unexported field
func TestUnexportedField_Containers(t *testing.T) {

	for name, field := range unexportedFields() {

		sliceOfAny, ok := SliceOfAnyOk(field)
		require.Empty(t, sliceOfAny, name)
		require.False(t, ok, name)

		sliceOfString, ok := SliceOfStringOk(field)
		require.Empty(t, sliceOfString, name)
		require.False(t, ok, name)

		require.Empty(t, SliceOfInt(field), name)
		require.Empty(t, SliceOfInt64(field), name)
		require.Empty(t, SliceOfFloat(field), name)
		require.Empty(t, SliceOf[string](field), name)

		mapOfAny, ok := MapOfAnyOk(field)
		require.Empty(t, mapOfAny, name)
		require.False(t, ok, name)

		require.Empty(t, MapOfInt(field), name)
		require.Empty(t, MapOfInt32(field), name)
		require.Empty(t, MapOfString(field), name)
		require.Empty(t, MapOfSliceOfString(field), name)
	}
}

// TestUnexportedField_InsideSlice confirms that an unexported field held in a []any converts to the default
func TestUnexportedField_InsideSlice(t *testing.T) {

	field := unexportedFields()["string"]

	result, ok := StringOk([]any{field}, "default")
	require.Equal(t, "default", result)
	require.False(t, ok)

	require.Equal(t, []string{""}, SliceOfString([]any{field}))
}

// TestUnexportedField_BaseTypeOK confirms that BaseTypeOK names the keys of an unexported map without a panic
func TestUnexportedField_BaseTypeOK(t *testing.T) {

	holder := reflect.ValueOf(struct{ counts map[string]int }{counts: map[string]int{"one": 1}})

	require.NotPanics(t, func() {
		BaseTypeOK(holder.Field(0))
	})
}
