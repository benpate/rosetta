package tests

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/delta"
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

// secretHolder is a value of the wrong shape for every setter, carrying the secret.
type secretHolder struct {
	Password string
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
		"delta.Slice.SetValue": func() error {
			value := delta.NewSlice[string]()
			return value.SetValue(holder)
		},
		"delta.Slice.UnmarshalJSON": func() error {
			value := delta.NewSlice[int]()
			return value.UnmarshalJSON(secretJSON)
		},
		"loose.Int64.UnmarshalJSON": func() error {
			var value loose.Int64
			return value.UnmarshalJSON([]byte(`{"password":"` + plantedSecret + `"`))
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
		})
	}
}

// TestErrors_BorrowedParsersStillQuote records the errors that repeat their input through a
// wrapped parser error, which rosetta passes up unchanged by decision (BUG-275 section 4.4).
func TestErrors_BorrowedParsersStillQuote(t *testing.T) {

	cases := map[string]func() error{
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
	}

	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			err := run()
			require.Error(t, err)

			if strings.Contains(errorText(err), strings.ToLower(plantedSecret)) {
				t.Logf("KNOWN: %s repeats its input through a wrapped parser error", name)
			}
		})
	}
}
