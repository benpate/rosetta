package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// plantedSecret is a value that no test schema accepts, so every error path sees it.
const plantedSecret = "PLANTED~SECRET~9f3a"

// errorText renders every layer of an error the way a reporter would store it, lowercased.
func errorText(err error) string {

	var result strings.Builder

	for layer := err; layer != nil; layer = errors.Unwrap(layer) {
		encoded, _ := json.Marshal(layer)
		fmt.Fprintf(&result, "%s %v %+v %#v\n", encoded, layer, layer, layer)
	}

	return strings.ToLower(result.String())
}

// requireNoSecret fails when any layer of the error repeats the planted secret.
func requireNoSecret(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	require.NotContains(t, errorText(err), strings.ToLower(plantedSecret))
}

// TestErrors_RewriteNamesThePathOnly confirms that a rewritten value never reaches the error.
func TestErrors_RewriteNamesThePathOnly(t *testing.T) {

	s := New(Object{Properties: ElementMap{
		"field": String{Format: "text", MaxLength: 8},
	}})

	value := mapof.Any{"field": plantedSecret + " with <b>markup</b>"}

	_, err := s.Validate(&value)
	requireNoSecret(t, err)
	require.Contains(t, errorText(err), "field")
}

// TestErrors_EnumNamesNoValue covers both enum checks: the live one and String.Validate.
func TestErrors_EnumNamesNoValue(t *testing.T) {

	element := String{Enum: []string{"a", "b"}}
	s := New(Object{Properties: ElementMap{"field": element}})

	value := mapof.NewAny()
	requireNoSecret(t, s.Set(&value, "field", plantedSecret))
	requireNoSecret(t, element.Validate(plantedSecret))
}

// TestErrors_PatternNamesNoValue confirms that a pattern failure repeats neither side.
func TestErrors_PatternNamesNoValue(t *testing.T) {

	s := New(Object{Properties: ElementMap{"field": String{Pattern: "^[a-z]+$"}}})

	value := mapof.NewAny()
	requireNoSecret(t, s.Set(&value, "field", plantedSecret))
}

// TestErrors_FormatsNameNoValue runs every registered format, so a new one is covered.
func TestErrors_FormatsNameNoValue(t *testing.T) {

	// Arguments for the formats that need one to reject the secret
	arguments := map[string]string{
		"regex": "^[a-z]+$",
		"in":    "a,b",
		"notin": plantedSecret,
	}

	inputs := []string{
		plantedSecret,
		"a@example.com " + plantedSecret,
		"@a@example.com " + plantedSecret,
	}

	names := make([]string, 0, len(formats))

	for name := range formats {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {

			formatFunc := formats[name](arguments[name])

			for _, input := range inputs {

				_, err := formatFunc(input)

				if err == nil {
					continue
				}

				requireNoSecret(t, err)
			}
		})
	}
}

// TestErrors_SetWrapsNoValue confirms that the layers Set adds around a format error are clean.
func TestErrors_SetWrapsNoValue(t *testing.T) {

	for _, name := range []string{"uuid", "url", "token", "objectId", "color", "date"} {
		t.Run(name, func(t *testing.T) {

			s := New(Object{Properties: ElementMap{"field": String{Format: name}}})

			value := mapof.NewAny()
			requireNoSecret(t, s.Set(&value, "field", plantedSecret))
		})
	}
}

// TestErrors_BadPatternIsNotQuoted confirms that a pattern that fails to compile is described
// and never repeated, in the pattern check and in the regex format.
func TestErrors_BadPatternIsNotQuoted(t *testing.T) {

	badPattern := "^(" + plantedSecret + "[a-z"

	s := New(Object{Properties: ElementMap{"field": String{Pattern: badPattern}}})

	value := mapof.NewAny()
	requireNoSecret(t, s.Set(&value, "field", "anything"))

	_, err := formats["regex"](badPattern)("anything")
	requireNoSecret(t, err)
}
