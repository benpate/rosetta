// Package describe turns an error from a standard-library parser into a description that is
// built only from names: an error kind, a field, a Go type, a line, or an offset. It never
// repeats the parser's own text, which can quote the input it was given.
package describe

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"regexp/syntax"
	"strconv"
	"strings"
	"text/template"
)

// These patterns pick the names out of messages that text/template builds from names alone.
var (
	templateLine  = regexp.MustCompile(`^template: [^:]*:(\d+)`)
	undefinedFunc = regexp.MustCompile(`function "([A-Za-z_][A-Za-z0-9_]*)" not defined`)
	calledFunc    = regexp.MustCompile(`error calling ([A-Za-z_][A-Za-z0-9_]*): `)
	missingField  = regexp.MustCompile(`: can't evaluate field ([A-Za-z_][A-Za-z0-9_]*) in type (\S+)$`)
	nilPointer    = regexp.MustCompile(`: nil pointer evaluating (\S+)$`)
	wrongType     = regexp.MustCompile(`: wrong type for value; expected (\S+); got (\S+)$`)
	notEnoughArgs = regexp.MustCompile(`: wrong number of args for ([A-Za-z_][A-Za-z0-9_]*): want (\d+) got (\d+)$`)
)

// JSON describes an error returned by encoding/json
func JSON(err error) string {

	var syntaxError *json.SyntaxError
	var typeError *json.UnmarshalTypeError
	var unsupportedType *json.UnsupportedTypeError
	var unsupportedValue *json.UnsupportedValueError
	var marshalerError *json.MarshalerError

	switch {

	case err == nil:
		return ""

	case errors.As(err, &syntaxError):
		return "JSON syntax error at offset " + strconv.FormatInt(syntaxError.Offset, 10)

	// RULE: Value reads "number 123" for a number, so only its first word is safe to keep
	case errors.As(err, &typeError):
		kind, _, _ := strings.Cut(typeError.Value, " ")
		result := "cannot read a JSON " + kind + " into Go type " + typeError.Type.String()

		if typeError.Field != "" {
			result += ", at field " + typeError.Field
		}

		return result

	case errors.As(err, &unsupportedType):
		return "cannot write Go type " + unsupportedType.Type.String() + " as JSON"

	case errors.As(err, &unsupportedValue):
		return "cannot write this " + unsupportedValue.Value.Type().String() + " value as JSON"

	case errors.As(err, &marshalerError):
		return "MarshalJSON failed for Go type " + marshalerError.Type.String()

	case errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, io.EOF):
		return "JSON ended before the value was complete"
	}

	return "JSON could not be read: " + typeName(err)
}

// TemplateParse describes an error returned when text/template parses a template
func TemplateParse(err error) string {

	if err == nil {
		return ""
	}

	message := err.Error()
	result := "template syntax error"

	if match := undefinedFunc.FindStringSubmatch(message); match != nil {
		result = "template calls a function that is not defined: " + match[1]
	}

	if match := templateLine.FindStringSubmatch(message); match != nil {
		result += ", on line " + match[1]
	}

	return result
}

// TemplateExecute describes an error returned when text/template executes a template
func TemplateExecute(err error) string {

	if err == nil {
		return ""
	}

	var execError template.ExecError

	if !errors.As(err, &execError) {
		return "template could not be executed: " + typeName(err)
	}

	message := execError.Err.Error()

	// RULE: An error returned by a function or method the template called carries text that
	// this package cannot vouch for, so it names the function and the error's type only.
	if inner := errors.Unwrap(execError.Err); inner != nil {

		if match := calledFunc.FindStringSubmatch(message); match != nil {
			return "template called " + match[1] + ", which returned an error: " + typeName(inner)
		}

		return "template called a function that returned an error: " + typeName(inner)
	}

	if match := missingField.FindStringSubmatch(message); match != nil {
		return "template names a field that does not exist: " + match[1] + " in type " + match[2]
	}

	if match := nilPointer.FindStringSubmatch(message); match != nil {
		return "template reads a field through a nil pointer: " + match[1]
	}

	if match := wrongType.FindStringSubmatch(message); match != nil {
		return "template passes the wrong type to a function: expected " + match[1] + ", got " + match[2]
	}

	if match := notEnoughArgs.FindStringSubmatch(message); match != nil {
		return "template calls " + match[1] + " with " + match[3] + " arguments, and it takes " + match[2]
	}

	return "template could not be evaluated against this data"
}

// Regexp describes an error returned when a regular expression fails to compile
func Regexp(err error) string {

	if err == nil {
		return ""
	}

	var syntaxError *syntax.Error

	if errors.As(err, &syntaxError) {
		return "invalid regular expression: " + string(syntaxError.Code)
	}

	return "invalid regular expression"
}

// XML describes an error returned by encoding/xml
func XML(err error) string {

	if err == nil {
		return ""
	}

	var syntaxError *xml.SyntaxError

	// RULE: Msg quotes the entity and element names it read, so only the line is kept
	if errors.As(err, &syntaxError) {
		return "XML syntax error on line " + strconv.Itoa(syntaxError.Line)
	}

	if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
		return "XML ended before the element was complete"
	}

	return "XML could not be read: " + typeName(err)
}

// typeName names an error's Go type
func typeName(err error) string {
	return fmt.Sprintf("%T", err)
}
