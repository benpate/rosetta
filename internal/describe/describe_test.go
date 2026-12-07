package describe

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"regexp"
	"strings"
	"testing"
	"text/template"

	"github.com/stretchr/testify/require"
)

// secret is planted in every input, and must appear in no description.
const secret = "PLANTED~SECRET~9f3a"

// xmlSecret is planted where XML reads a name, which cannot hold the "~" in secret.
const xmlSecret = "PlantedSecret9f3a"

// secretNumber is a number that fits no small integer, which encoding/json quotes.
const secretNumber = "4111111111111111"

// holder is a template subject whose method fails with the secret in its error.
type holder struct {
	Name string
}

// Token always fails, repeating the secret
func (holder) Token() (string, error) {
	return "", errors.New("lookup failed for " + secret)
}

// requireClean fails when a description repeats either planted value
func requireClean(t *testing.T, description string) {
	t.Helper()
	require.NotEmpty(t, description)
	require.NotContains(t, description, secret)
	require.NotContains(t, description, secretNumber)
}

func TestJSON(t *testing.T) {

	var small struct {
		Card int8 `json:"card"`
	}

	numberErr := json.Unmarshal([]byte(`{"card":`+secretNumber+`}`), &small)
	requireClean(t, JSON(numberErr))
	require.Equal(t, "cannot read a JSON number into Go type int8, at field card", JSON(numberErr))

	stringErr := json.Unmarshal([]byte(`{"card":"`+secret+`"}`), &small)
	require.Equal(t, "cannot read a JSON string into Go type int8, at field card", JSON(stringErr))

	syntaxErr := json.Unmarshal([]byte(`{"card": `+secret+`}`), &small)
	requireClean(t, JSON(syntaxErr))
	require.Contains(t, JSON(syntaxErr), "JSON syntax error at offset ")

	_, valueErr := json.Marshal(math.NaN())
	require.Equal(t, "cannot write this float64 value as JSON", JSON(valueErr))

	//lint:ignore SA1026 the invalid input is what this test is for
	_, typeErr := json.Marshal(make(chan int)) //nolint:staticcheck // golangci-lint does not read the lint:ignore line above
	require.Equal(t, "cannot write Go type chan int as JSON", JSON(typeErr))

	require.Equal(t, "JSON ended before the value was complete", JSON(io.ErrUnexpectedEOF))
	require.Equal(t, "JSON could not be read: *errors.errorString", JSON(errors.New(secret)))
	require.Empty(t, JSON(nil))
}

func TestTemplateParse(t *testing.T) {

	_, undefinedErr := template.New("").Parse("line one\n{{nope .}}")
	require.Equal(t, "template calls a function that is not defined: nope, on line 2", TemplateParse(undefinedErr))

	//lint:ignore SA1001 the invalid input is what this test is for
	_, syntaxErr := template.New("").Parse(`{{if "` + secret + `"}}`) //nolint:staticcheck // golangci-lint does not read the lint:ignore line above
	requireClean(t, TemplateParse(syntaxErr))
	require.Equal(t, "template syntax error, on line 1", TemplateParse(syntaxErr))

	require.Empty(t, TemplateParse(nil))
}

func TestTemplateExecute(t *testing.T) {

	execute := func(source string, data any) error {
		return template.Must(template.New("").Parse(source)).Execute(io.Discard, data)
	}

	subject := holder{Name: secret}

	require.Equal(t,
		"template names a field that does not exist: Nmae in type describe.holder",
		TemplateExecute(execute("{{.Nmae}}", subject)),
	)

	require.Equal(t,
		"template called Token, which returned an error: *errors.errorString",
		TemplateExecute(execute("{{.Token}}", subject)),
	)

	// A range over a string prints the value in text/template's own message
	rangeErr := execute("{{range .Name}}{{end}}", subject)
	require.Contains(t, rangeErr.Error(), secret)
	require.Equal(t, "template could not be evaluated against this data", TemplateExecute(rangeErr))

	var missing *holder
	requireClean(t, TemplateExecute(execute("{{.Name}}", missing)))

	require.Equal(t, "template could not be executed: *errors.errorString", TemplateExecute(errors.New(secret)))
	require.Empty(t, TemplateExecute(nil))
}

func TestRegexp(t *testing.T) {

	//lint:ignore SA1000 the invalid input is what this test is for
	_, err := regexp.Compile(`^(` + secret + `[a-z`) //nolint:staticcheck // golangci-lint does not read the lint:ignore line above
	requireClean(t, Regexp(err))
	require.True(t, strings.HasPrefix(Regexp(err), "invalid regular expression: missing closing"))

	require.Equal(t, "invalid regular expression", Regexp(errors.New(secret)))
	require.Empty(t, Regexp(nil))
}

// TestXML proves that an XML error is described by its line alone, where the parser's own
// message quotes the entity and element names it read.
func TestXML(t *testing.T) {

	for _, document := range []string{
		"<n>&" + xmlSecret + ";</n>",
		"<n>1</" + xmlSecret + ">",
		"\n\n<n>&" + xmlSecret + ";</n>",
	} {
		var text string
		err := xml.Unmarshal([]byte(document), &text)
		require.Error(t, err, document)
		require.Contains(t, err.Error(), xmlSecret, "the parser must quote the input for this case to mean anything")
		requireClean(t, XML(err))
		require.NotContains(t, XML(err), xmlSecret)
		require.True(t, strings.HasPrefix(XML(err), "XML syntax error on line "), XML(err))
	}

	// The line number is kept
	var text string
	require.Equal(t, "XML syntax error on line 3", XML(xml.Unmarshal([]byte("\n\n<n>&"+xmlSecret+";</n>"), &text)))

	require.Equal(t, "XML ended before the element was complete", XML(io.ErrUnexpectedEOF))
	require.Equal(t, "XML ended before the element was complete", XML(io.EOF))
	require.Equal(t, "XML could not be read: *errors.errorString", XML(errors.New(secret)))
	require.Empty(t, XML(nil))
}
