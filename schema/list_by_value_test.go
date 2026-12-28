package schema

import (
	"net/url"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// listByValueModel is a struct whose list is reached through PointerGetter
type listByValueModel struct {
	Tags sliceof.String
	Name string
}

// GetPointer returns a pointer to the named field
func (model *listByValueModel) GetPointer(name string) (any, bool) {

	switch name {

	case "tags":
		return &model.Tags, true

	case "name":
		return &model.Name, true
	}

	return nil, false
}

// listByValueSchema describes a list of short strings, a list of numbers, and a name
func listByValueSchema() Schema {

	return New(Object{Properties: ElementMap{
		"tags":   Array{MaxLength: 3, Items: String{MaxLength: 5}},
		"counts": Array{Items: Integer{}},
		"ratios": Array{Items: Number{}},
		"name":   String{},
	}})
}

// TestSet_ListByValue confirms that Set accepts a list held by value, and that a map stores it as
// the type the caller gave.
func TestSet_ListByValue(t *testing.T) {

	rosettaStrings := sliceof.String{"x", "y"}
	rosettaAny := sliceof.Any{"x", "y"}

	tests := []struct {
		name   string
		value  any
		stored any
	}{
		{"plain strings", []string{"x", "y"}, []string{"x", "y"}},
		{"plain any", []any{"x", "y"}, []any{"x", "y"}},
		{"rosetta strings", sliceof.String{"x", "y"}, sliceof.String{"x", "y"}},
		{"rosetta any", sliceof.Any{"x", "y"}, sliceof.Any{"x", "y"}},
		{"pointer to rosetta strings", &rosettaStrings, &rosettaStrings},
		{"pointer to rosetta any", &rosettaAny, &rosettaAny},
		{"clamped item", []string{"toolong", "y"}, []string{"toolo", "y"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			document := mapof.NewAny()
			require.NoError(t, listByValueSchema().Set(&document, "tags", test.value))
			require.Equal(t, test.stored, document["tags"])

			model := listByValueModel{}
			require.NoError(t, listByValueSchema().Set(&model, "tags", test.value))
			require.Len(t, model.Tags, 2)
			require.Equal(t, "y", model.Tags[1])
		})
	}
}

// TestSet_ListByValue_Numbers confirms that a plain list of ints or floats is read as a list
func TestSet_ListByValue_Numbers(t *testing.T) {

	document := mapof.NewAny()
	require.NoError(t, listByValueSchema().Set(&document, "counts", []int{1, 2}))
	require.NoError(t, listByValueSchema().Set(&document, "ratios", []float64{1.5}))
	require.Equal(t, mapof.Any{"counts": []int{1, 2}, "ratios": []float64{1.5}}, document)

	// A typed list is read and written through, and keeps its type
	require.NoError(t, listByValueSchema().Set(&document, "counts.1", 7))
	require.Equal(t, []int{1, 7}, document["counts"])

	count, err := listByValueSchema().Get(&document, "counts.1")
	require.NoError(t, err)
	require.Equal(t, 7, count)

	require.NoError(t, listByValueSchema().Validate(document))
}

// TestSet_ListByValue_Refusals confirms that a value that is not a list, or a list that breaks
// a rule, is the sender's mistake, and that a list no rosetta type can read is the programmer's.
func TestSet_ListByValue_Refusals(t *testing.T) {

	tests := []struct {
		name    string
		value   any
		code    int
		message string
	}{
		{"string", "x", 422, "tags: Expected a list, found a single value"},
		{"number", 7, 422, "tags: Expected a list, found a single value"},
		{"map", map[string]any{"a": 1}, 422, "tags: Expected a list, found a map"},
		{"too many items", []string{"a", "b", "c", "d"}, 422, "tags: Maximum array length is 3"},
		{"unreadable list", []bool{true}, 500, "Value must implement ArrayGetterSetter interface"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			document := mapof.NewAny()
			err := listByValueSchema().Set(&document, "tags", test.value)

			require.Error(t, err)
			require.Equal(t, test.code, derp.ErrorCode(err))
			require.Equal(t, test.message, derp.RootMessage(err))
			require.Empty(t, document, "a refused value is not stored")

			model := listByValueModel{}
			err = listByValueSchema().Set(&model, "tags", test.value)

			require.Equal(t, test.code, derp.ErrorCode(err))
			require.Empty(t, model.Tags)
		})
	}
}

// TestSetURLValues_FillsList confirms that a form field posted more than once fills an Array
func TestSetURLValues_FillsList(t *testing.T) {

	values := url.Values{"tags": {"x", "y"}, "name": {"n"}}

	document := mapof.NewAny()
	require.NoError(t, listByValueSchema().SetURLValues(&document, values))
	require.Equal(t, mapof.Any{"tags": []string{"x", "y"}, "name": "n"}, document)

	model := listByValueModel{}
	require.NoError(t, listByValueSchema().SetURLValues(&model, values))
	require.Equal(t, listByValueModel{Tags: sliceof.String{"x", "y"}, Name: "n"}, model)
}

// TestSetAll_ListByValue confirms that SetAll accepts a list held by value
func TestSetAll_ListByValue(t *testing.T) {

	values := map[string]any{"tags": []string{"x", "y"}, "name": "n"}

	document := mapof.NewAny()
	require.NoError(t, listByValueSchema().SetAll(&document, values))
	require.Equal(t, mapof.Any{"tags": []string{"x", "y"}, "name": "n"}, document)

	model := listByValueModel{}
	require.NoError(t, listByValueSchema().SetAll(&model, values))
	require.Equal(t, listByValueModel{Tags: sliceof.String{"x", "y"}, Name: "n"}, model)
}

// TestValidate_ListByValue confirms that Validate and Normalize read a plain list of strings,
// nested or at the top, and that Validate refuses a single value with a validation error.
func TestValidate_ListByValue(t *testing.T) {

	require.NoError(t, listByValueSchema().Validate(mapof.Any{"tags": []string{"x"}}))
	require.NoError(t, listByValueSchema().Validate(mapof.Any{"tags": []any{"x"}}))

	err := listByValueSchema().Validate(mapof.Any{"tags": "x"})
	require.Equal(t, 422, derp.ErrorCode(err))

	// A list at the top is validated through a pointer to a copy
	list := New(Array{Items: String{MaxLength: 5}})
	require.NoError(t, list.Validate([]string{"x"}))
	require.NoError(t, list.Validate(sliceof.String{"x"}))
	require.Equal(t, 422, derp.ErrorCode(list.Validate([]string{"toolong"})))
	require.Equal(t, 422, derp.ErrorCode(list.Validate("x")))

	// Normalize rewrites a nested plain list, which keeps its type
	document := mapof.Any{"tags": []string{"toolong"}}
	rewrites, err := listByValueSchema().Normalize(&document)
	require.NoError(t, err)
	require.Equal(t, []string{"tags.0"}, rewrites)
	require.Equal(t, mapof.Any{"tags": []string{"toolo"}}, document)
}
