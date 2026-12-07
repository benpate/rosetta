package tests

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/loose"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/null"
	"github.com/benpate/rosetta/schema"
	"github.com/benpate/rosetta/sliceof"
	"github.com/benpate/rosetta/translate"
	"github.com/stretchr/testify/require"
)

// plantedSecret is a value that every case below refuses, so each error path sees it.
const plantedSecret = "PLANTED~SECRET~9f3a"

// plantedXMLName is planted where XML reads a name, which cannot hold the "~" in plantedSecret.
const plantedXMLName = "PlantedSecret9f3a"

// plantedNumber is a number too large for an int8, which encoding/json quotes in its own error.
const plantedNumber = "4111111111111111"

// secretHolder is a value of the wrong shape for every setter, carrying the secret.
type secretHolder struct {
	Password string
}

// Token always fails, with the secret in its error
func (secretHolder) Token() (string, error) {
	return "", errors.New("lookup failed for " + plantedSecret)
}

// errorText renders every layer of an error the way a reporter would store it, lowercased.
func errorText(err error) string {

	var result strings.Builder

	for layer := err; layer != nil; layer = errors.Unwrap(layer) {
		encoded, _ := json.Marshal(layer)
		fmt.Fprintf(&result, "%s %v %+v %#v\n", encoded, layer, layer, layer)
	}

	return strings.ToLower(result.String())
}

// TestErrors_NameNoValue hands each package's failing entry points a planted secret, and
// requires that no layer of the error repeats it.
func TestErrors_NameNoValue(t *testing.T) {

	holder := secretHolder{Password: plantedSecret}
	secretJSON := []byte(`{"password":"` + plantedSecret + `"}`)

	cases := map[string]func() error{

		"compare.WithOperator/types": func() error {
			_, err := compare.WithOperator(holder, "=", plantedSecret)
			return err
		},
		"compare.WithOperator/operator": func() error {
			_, err := compare.WithOperator(plantedSecret, "~~", plantedSecret)
			return err
		},
		"compare.Interface": func() error {
			_, err := compare.Interface(plantedSecret, 7)
			return err
		},
		"loose.Int64.UnmarshalJSON": func() error {
			var value loose.Int64
			return value.UnmarshalJSON([]byte(`{"password":"` + plantedSecret + `"`))
		},
		"loose.Int64.UnmarshalXML/entity": func() error {
			var value struct {
				N loose.Int64 `xml:"n"`
			}
			return xml.Unmarshal([]byte(`<v><n>&`+plantedXMLName+`;</n></v>`), &value)
		},
		"loose.Int64.UnmarshalXML/element": func() error {
			var value struct {
				N loose.Int64 `xml:"n"`
			}
			return xml.Unmarshal([]byte(`<v><n>1</`+plantedXMLName+`></v>`), &value)
		},
		"loose.String.UnmarshalJSON": func() error {
			var value loose.String
			return value.UnmarshalJSON(secretJSON)
		},
		"mapof.Any.SetValue": func() error {
			value := mapof.NewAny()
			return value.SetValue(holder)
		},
		"mapof.Template.SetValue": func() error {
			value := mapof.NewTemplate()
			return value.SetValue(holder)
		},
		"null.Bool.UnmarshalJSON": func() error {
			var value null.Bool
			return value.UnmarshalJSON([]byte(`"` + plantedSecret + `"`))
		},
		"null.Int.UnmarshalJSON": func() error {
			var value null.Int
			return value.UnmarshalJSON([]byte(`"` + plantedSecret + `"`))
		},
		"null.Int64.UnmarshalJSON": func() error {
			var value null.Int64
			return value.UnmarshalJSON([]byte(`"` + plantedSecret + `"`))
		},
		"null.Float.UnmarshalJSON": func() error {
			var value null.Float
			return value.UnmarshalJSON([]byte(`"` + plantedSecret + `"`))
		},
		"null.Object.UnmarshalJSON/number": func() error {
			var value null.Object[int8]
			return value.UnmarshalJSON([]byte(plantedNumber))
		},
		"loose.Template.Execute/method": func() error {
			_, err := loose.NewTemplate("{{.Token}}").Execute(holder)
			return err
		},
		"loose.Template.Execute/range": func() error {
			_, err := loose.NewTemplate("{{range .Password}}{{end}}").Execute(holder)
			return err
		},
		"null.String.UnmarshalJSON": func() error {
			var value null.String
			return value.UnmarshalJSON(secretJSON)
		},
		"sliceof.MapOfAny.SetValue": func() error {
			value := sliceof.NewMapOfAny()
			return value.SetValue(holder)
		},
		"sliceof.MapOfString.SetValue": func() error {
			value := sliceof.NewMapOfString()
			return value.SetValue(holder)
		},
		"sliceof.Object.SetValue": func() error {
			value := sliceof.NewObject[int]()
			return value.SetValue(holder)
		},
		"translate.NewFromMap": func() error {
			_, err := translate.NewFromMap(map[string]any{"password": plantedSecret})
			return err
		},
		"translate.NewFromJSON": func() error {
			_, err := translate.NewFromJSON(`[{"password":"` + plantedSecret + `"}`)
			return err
		},
		"schema.UnmarshalJSON": func() error {
			var value schema.Schema
			return value.UnmarshalJSON([]byte(`{"type":"` + plantedSecret + `"}`))
		},
	}

	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			err := run()
			require.Error(t, err)
			require.NotContains(t, errorText(err), strings.ToLower(plantedSecret))
			require.NotContains(t, errorText(err), plantedNumber)
			require.NotContains(t, errorText(err), strings.ToLower(plantedXMLName))
		})
	}
}
