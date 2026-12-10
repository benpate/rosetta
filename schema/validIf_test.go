package schema

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// dateRangeSchema is a start date and an optional end date that cannot come before it
func dateRangeSchema() Schema {
	return New(Object{Properties: ElementMap{
		"startDate": String{Required: true, ValidIf: "startDate >= 0002-01-01", ValidIfMessage: "Date must be in the year 0002 or later."},
		"endDate":   String{ValidIf: "endDate >= $startDate", ValidIfMessage: "End Date cannot be before the Date."},
	}})
}

// TestValidIf_DateRange proves that a field is compared with another field, and that an empty field is not checked
func TestValidIf_DateRange(t *testing.T) {

	schema := dateRangeSchema()

	cases := []struct {
		name    string
		start   string
		end     string
		message string
	}{
		{name: "no end date", start: "2018-10-17T00:00:00Z", end: ""},
		{name: "same day", start: "2018-10-17T00:00:00Z", end: "2018-10-17T00:00:00Z"},
		{name: "later end", start: "2018-10-17T00:00:00Z", end: "2084-03-02T00:00:00Z"},
		{name: "earlier end", start: "2084-03-02T00:00:00Z", end: "2018-10-17T00:00:00Z", message: "End Date cannot be before the Date."},
		{name: "earlier time, same day", start: "2018-10-17T11:00:00Z", end: "2018-10-17T10:00:00Z", message: "End Date cannot be before the Date."},
		{name: "year 0001", start: "0001-06-01T00:00:00Z", end: "", message: "Date must be in the year 0002 or later."},
		{name: "year 0002", start: "0002-01-01T00:00:00Z", end: ""},
	}

	for _, c := range cases {
		value := mapof.Any{"startDate": c.start, "endDate": c.end}
		err := schema.ValidateValidIf(value)

		if c.message == "" {
			require.NoError(t, err, c.name)
			continue
		}

		require.Error(t, err, c.name)
		require.True(t, derp.IsValidation(err), c.name)
		require.Equal(t, c.message, derp.RootMessage(err), c.name)
	}
}

// TestValidIf_EveryEntryPoint proves that every path that checks required-if also checks valid-if
func TestValidIf_EveryEntryPoint(t *testing.T) {

	schema := dateRangeSchema()
	reversed := func() mapof.Any {
		return mapof.Any{"startDate": "2084-03-02", "endDate": "2018-10-17"}
	}

	t.Run("Validate", func(t *testing.T) {
		value := reversed()
		require.True(t, derp.IsValidation(schema.Validate(&value)))
	})

	t.Run("Normalize", func(t *testing.T) {
		value := reversed()
		_, err := schema.Normalize(&value)
		require.True(t, derp.IsValidation(err))
		require.Equal(t, "End Date cannot be before the Date.", derp.RootMessage(err))
	})

	t.Run("SetAll", func(t *testing.T) {
		value := mapof.NewAny()
		err := schema.SetAll(&value, map[string]any{"startDate": "2084-03-02", "endDate": "2018-10-17"})
		require.True(t, derp.IsValidation(err))
	})

	t.Run("SetURLValues", func(t *testing.T) {
		value := mapof.NewAny()
		err := schema.SetURLValues(&value, url.Values{"startDate": {"2084-03-02"}, "endDate": {"2018-10-17"}})
		require.True(t, derp.IsValidation(err))
	})

	t.Run("SetAll, both dates moved forward", func(t *testing.T) {
		// Judged once every value is set, so the order of the writes never matters
		value := mapof.Any{"startDate": "2018-10-17", "endDate": "2018-10-20"}
		require.NoError(t, schema.SetAll(&value, map[string]any{"startDate": "2084-03-02", "endDate": "2084-03-05"}))
	})
}

// TestValidIf_DefaultMessage proves that a condition with no message names its field
func TestValidIf_DefaultMessage(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"low":  Integer{},
		"high": Integer{ValidIf: "high > $low"},
	}})

	err := schema.ValidateValidIf(mapof.Any{"low": 5, "high": 3})
	require.True(t, derp.IsValidation(err))
	require.Equal(t, "Field: high is not valid", derp.RootMessage(err))
}

// TestValidIf_Numbers proves that a number is compared with a number written in the condition, and with another field
func TestValidIf_Numbers(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"minimum": Integer{},
		"count":   Integer{ValidIf: "count >= 5"},
		"price":   Number{ValidIf: "price <= $minimum"},
	}})

	require.NoError(t, schema.ValidateValidIf(mapof.Any{"count": 5}))
	require.NoError(t, schema.ValidateValidIf(mapof.Any{"count": 7, "minimum": 10, "price": 9.5}))
	require.True(t, derp.IsValidation(schema.ValidateValidIf(mapof.Any{"count": 4})))
	require.True(t, derp.IsValidation(schema.ValidateValidIf(mapof.Any{"count": 5, "minimum": 10, "price": 10.5})))
}

// TestValidIf_Struct proves that a condition reads a struct's fields
func TestValidIf_Struct(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"name": String{ValidIf: "name != Bob"},
		"age":  Integer{BitSize: 32, ValidIf: "age >= 18"},
	}})

	require.NoError(t, schema.ValidateValidIf(testStructB{Name: "Alice", Age: 30}))
	require.True(t, derp.IsValidation(schema.ValidateValidIf(testStructB{Name: "Bob", Age: 30})))
	require.True(t, derp.IsValidation(schema.ValidateValidIf(testStructB{Name: "Alice", Age: 12})))
}

// TestValidIf_Strict proves that a condition that cannot be evaluated is an error, never a pass
func TestValidIf_Strict(t *testing.T) {

	t.Run("values that cannot be compared", func(t *testing.T) {
		schema := New(Object{Properties: ElementMap{
			"count": Integer{},
			"label": String{ValidIf: "label >= $count"},
		}})

		err := schema.ValidateValidIf(mapof.Any{"label": "abc", "count": 5})
		require.Error(t, err)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
	})

	t.Run("a field that does not exist", func(t *testing.T) {
		schema := New(Object{Properties: ElementMap{
			"label": String{ValidIf: "label >= $missing"},
		}})

		err := schema.ValidateValidIf(mapof.Any{"label": "abc"})
		require.Error(t, err)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
	})

	t.Run("an operator that does not compare", func(t *testing.T) {
		schema := New(Object{Properties: ElementMap{
			"label": String{ValidIf: "label IN abc"},
		}})

		err := schema.ValidateValidIf(mapof.Any{"label": "abc"})
		require.Error(t, err)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
	})

	t.Run("a condition that does not parse", func(t *testing.T) {
		schema := New(Object{Properties: ElementMap{
			"label": String{ValidIf: "label"},
		}})

		err := schema.ValidateValidIf(mapof.Any{"label": "abc"})
		require.Error(t, err)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
	})
}

// TestValidIf_Containers proves that an Object's and an Array's own conditions are checked only when they hold a value,
// and that properties are checked at every depth
func TestValidIf_Containers(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"limit": Integer{},
		"tags":  Array{Items: String{}, ValidIf: "limit >= 1"},
		"event": Object{ValidIf: "limit >= 1", Properties: ElementMap{
			"start": String{},
			"end":   String{ValidIf: "event.end >= $event.start"},
		}},
	}})

	// Empty containers are not checked, so a zero limit passes
	require.NoError(t, schema.ValidateValidIf(mapof.Any{"limit": 0, "tags": sliceof.NewAny()}))

	// A list with items is checked
	err := schema.ValidateValidIf(mapof.Any{"limit": 0, "tags": sliceof.Any{"a"}})
	require.True(t, derp.IsValidation(err))

	// An Object that is present is checked
	err = schema.ValidateValidIf(mapof.Any{"limit": 0, "event": mapof.Any{}})
	require.True(t, derp.IsValidation(err))

	// A nested property is checked against a path from the root
	err = schema.ValidateValidIf(mapof.Any{"limit": 1, "event": mapof.Any{"start": "b", "end": "a"}})
	require.True(t, derp.IsValidation(err))
	require.NoError(t, schema.ValidateValidIf(mapof.Any{"limit": 1, "event": mapof.Any{"start": "a", "end": "b"}}))
}

// TestValidIf_EmptyIsNotChecked proves that every element type skips its condition while it is empty
func TestValidIf_EmptyIsNotChecked(t *testing.T) {

	// Each condition would fail if it were evaluated
	schema := New(Object{Properties: ElementMap{
		"never":   Integer{},
		"any":     Any{ValidIf: "never > 1"},
		"boolean": Boolean{ValidIf: "never > 1"},
		"integer": Integer{ValidIf: "never > 1"},
		"number":  Number{ValidIf: "never > 1"},
		"string":  String{ValidIf: "never > 1"},
	}})

	require.NoError(t, schema.ValidateValidIf(mapof.Any{"never": 0}))
	require.True(t, derp.IsValidation(schema.ValidateValidIf(mapof.Any{"never": 0, "boolean": true})))
	require.True(t, derp.IsValidation(schema.ValidateValidIf(mapof.Any{"never": 0, "any": "x"})))
}

// TestValidIf_PointerElement proves that an element built as a pointer is checked
func TestValidIf_PointerElement(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"low":  Integer{},
		"high": &Integer{ValidIf: "high > $low"},
	}})

	require.True(t, derp.IsValidation(schema.ValidateValidIf(mapof.Any{"low": 5, "high": 3})))
}

// TestValidIf_ErrorsNameNoValue proves that a failed condition names its path, and never the values it compared
func TestValidIf_ErrorsNameNoValue(t *testing.T) {

	schema := New(Object{Properties: ElementMap{
		"start": String{},
		"end":   String{ValidIf: "end >= $start"},
	}})

	value := mapof.Any{"start": "zzz " + plantedSecret, "end": "aaa " + plantedSecret}

	err := schema.ValidateValidIf(value)
	requireNoSecret(t, err)
	require.Contains(t, errorText(err), "end")

	_, err = schema.Normalize(&value)
	requireNoSecret(t, err)
}

// TestValidIf_RoundTrip proves that every element type reads and writes its condition and message
func TestValidIf_RoundTrip(t *testing.T) {

	for _, typeName := range []string{"any", "boolean", "integer", "number", "string", "object", "array"} {

		data := map[string]any{
			"type":             typeName,
			"valid-if":         "value >= $other",
			"valid-if-message": "Value cannot be less than Other.",
		}

		if typeName == "array" {
			data["items"] = map[string]any{"type": "string"}
		}

		element, err := UnmarshalMap(data)
		require.NoError(t, err, typeName)

		condition, message := validIfOf(element)
		require.Equal(t, "value >= $other", condition, typeName)
		require.Equal(t, "Value cannot be less than Other.", message, typeName)

		marshalled := element.MarshalMap()
		require.Equal(t, "value >= $other", marshalled["valid-if"], typeName)
		require.Equal(t, "Value cannot be less than Other.", marshalled["valid-if-message"], typeName)
	}
}

// TestValidIf_NotWrittenWhenEmpty proves that an element with no condition writes neither key
func TestValidIf_NotWrittenWhenEmpty(t *testing.T) {

	for _, element := range []Element{Any{}, Array{Items: String{}}, Boolean{}, Integer{}, Number{}, Object{}, String{}} {
		marshalled := element.MarshalMap()
		require.NotContains(t, marshalled, "valid-if")
		require.NotContains(t, marshalled, "valid-if-message")
	}
}

// TestValidIf_AbsentOperand proves that a condition comparing with an absent field does not hold
func TestValidIf_AbsentOperand(t *testing.T) {

	schema := dateRangeSchema()

	for _, value := range []mapof.Any{
		{"endDate": "2018-10-17T00:00:00Z"},
		{"endDate": "2018-10-17T00:00:00Z", "startDate": nil},
	} {
		err := schema.ValidateValidIf(value)
		require.True(t, derp.IsValidation(err))
		require.Equal(t, "End Date cannot be before the Date.", derp.RootMessage(err))
	}
}
