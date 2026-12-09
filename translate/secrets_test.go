package translate

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/derp/reporters"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// plantedSecret is a value that no error may carry, whatever rule fails
const plantedSecret = "hunter2-planted-secret"

// secretRecord is a source object that holds a secret beside the fields the rules read
type secretRecord struct {
	Label    string
	Password string
}

// Token fails with an error that quotes the secret, as a method on a real record can
func (record *secretRecord) Token() (string, error) {
	return "", errors.New("token rejected: " + record.Password)
}

// errorRecorder is a derp Reporter that keeps every error reported to it
type errorRecorder struct {
	errors []error
}

// Report implements the derp.Reporter interface
func (recorder *errorRecorder) Report(err error) {
	recorder.errors = append(recorder.errors, err)
}

// TestForEach_ErrorOmitsSource verifies that a forEach over a value that is not a list
// names the path, and never attaches the object it was reading
func TestForEach_ErrorOmitsSource(t *testing.T) {

	sourceSchema := schema.New(schema.Object{Properties: schema.ElementMap{
		"label":    schema.Any{},
		"password": schema.String{},
	}})
	source := mapof.Any{"label": "a single value", "password": plantedSecret}

	targetSchema := schema.New(schema.Object{Properties: schema.ElementMap{
		"items": schema.Array{Items: schema.Object{Properties: schema.ElementMap{"value": schema.String{}}}},
	}})
	target := mapof.NewAny()

	rules := New(ForEach("label", "items", "", []map[string]any{{"path": "value", "target": "value"}}))
	err := rules.Execute(sourceSchema, source, targetSchema, &target)

	require.Error(t, err)
	requireSecretAbsent(t, err)

	// The error still says which path failed, and what it held
	encoded, encodeErr := json.Marshal(err)
	require.NoError(t, encodeErr)
	require.Contains(t, string(encoded), `"details":["label","string"]`)
}

// TestPath_ErrorOmitsValue verifies that a path rule whose target rejects the value
// does not attach the value it read
func TestPath_ErrorOmitsValue(t *testing.T) {

	sourceSchema := schema.New(schema.Object{Properties: schema.ElementMap{
		"passwordReset": schema.Any{},
	}})
	source := mapof.Any{"passwordReset": mapof.Any{"authcode": plantedSecret}}

	targetSchema := schema.New(schema.Object{Properties: schema.ElementMap{
		"count": schema.Integer{},
	}})
	target := mapof.NewAny()

	err := New(Path("passwordReset", "count")).Execute(sourceSchema, source, targetSchema, &target)

	require.Error(t, err)
	requireSecretAbsent(t, err)
}

// TestExecuteTemplate_ReportOmitsData verifies that a template that fails to execute
// reports the error without attaching the object it was rendering
func TestExecuteTemplate_ReportOmitsData(t *testing.T) {

	recorder := &errorRecorder{}
	derp.SetReporters(recorder)
	defer derp.SetReporters(reporters.JSON{})

	sourceSchema := schema.New(schema.Object{Properties: schema.ElementMap{
		"Label":    schema.String{},
		"Password": schema.String{},
	}})
	source := &secretRecord{Label: "Profile", Password: plantedSecret}

	targetSchema := schema.New(schema.Object{Properties: schema.ElementMap{
		"name": schema.String{},
	}})
	target := mapof.NewAny()

	rules := New(
		Expression("{{.Missing}}", "name"),
		Condition("{{.Missing}}", nil, nil),
	)

	require.NoError(t, rules.Execute(sourceSchema, source, targetSchema, &target))
	require.Len(t, recorder.errors, 2)

	for _, err := range recorder.errors {
		requireSecretAbsent(t, err)
	}
}

// TestExecuteTemplate_ReportOmitsParserText verifies that the report describes what the template
// engine refused, and never repeats the engine's own message, which quotes the data
func TestExecuteTemplate_ReportOmitsParserText(t *testing.T) {

	targetSchema := schema.New(schema.Object{Properties: schema.ElementMap{
		"name": schema.String{},
	}})

	tests := []struct {
		name       string
		source     any
		expression string
		dataType   string
	}{
		{
			name:       "method returns an error that quotes the secret",
			source:     &secretRecord{Label: "Profile", Password: plantedSecret},
			expression: "{{.Token}}",
			dataType:   "*translate.secretRecord",
		},
		{
			name:       "range over a struct field that is not a list",
			source:     &secretRecord{Label: "Profile", Password: plantedSecret},
			expression: "{{range .Password}}{{end}}",
			dataType:   "*translate.secretRecord",
		},
		{
			name:       "range over a map value that is not a list",
			source:     mapof.Any{"label": "Profile", "password": plantedSecret},
			expression: "{{range .password}}{{end}}",
			dataType:   "mapof.Any",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			recorder := &errorRecorder{}
			derp.SetReporters(recorder)
			defer derp.SetReporters(reporters.JSON{})

			target := mapof.NewAny()
			rules := New(
				Expression(test.expression, "name"),
				Condition(test.expression, nil, nil),
			)

			require.NoError(t, rules.Execute(schema.New(schema.Any{}), test.source, targetSchema, &target))
			require.Len(t, recorder.errors, 2)

			for _, err := range recorder.errors {
				requireSecretAbsent(t, err)

				// The report still names the type of the record the template ran over
				encoded, encodeErr := json.Marshal(err)
				require.NoError(t, encodeErr)
				require.Contains(t, string(encoded), test.dataType)
			}
		})
	}
}

// requireSecretAbsent fails the test if the planted secret appears in any form a reporter
// stores: the encoding, each print verb, and the message of every wrapped layer
func requireSecretAbsent(t *testing.T, err error) {

	t.Helper()

	encoded, encodeErr := json.Marshal(err)
	require.NoError(t, encodeErr)
	require.NotContains(t, string(encoded), plantedSecret)

	for _, verb := range []string{"%v", "%+v", "%#v"} {
		require.NotContains(t, fmt.Sprintf(verb, err), plantedSecret)
	}

	for layer := err; layer != nil; layer = errors.Unwrap(layer) {
		require.NotContains(t, layer.Error(), plantedSecret)
	}
}
