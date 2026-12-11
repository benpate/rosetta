package translate

import (
	"bytes"
	"fmt"
	"reflect"
	"text/template"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/internal/describe"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/sliceof"
)

// executeTemplate is just some syntax sugar to execute a template and return the result as a string
func executeTemplate(t *template.Template, data any) string {

	const location = "rosetta.translate.executeTemplate"

	// A nil template means construction failed earlier (e.g. a malformed condition);
	// guard here so a reported-but-unrecoverable parse error can't panic at execution time.
	if t == nil {
		derp.Report(derp.Internal(location, "Template must not be nil"))
		return ""
	}

	var buffer bytes.Buffer

	// The data is often a whole record, so the report names its type and nothing more
	if err := t.Execute(&buffer, data); err != nil {
		derp.Report(derp.Internal(location, "Executing template", fmt.Sprintf("%T", data), describe.TemplateExecute(err)))
		return ""
	}

	return buffer.String()
}

// upscale boosts standarg Golang types to their Rosetta equivalents
func upscale(value any) any {

	switch typed := value.(type) {

	case []any:
		return sliceof.Any(typed)

	case map[string]any:
		return mapof.Any(typed)

	default:
		return typed
	}
}

// copyValue returns a deep copy of a rule's constant value, so that no output object ever
// shares a map or a list with the rule, which every caller reuses
func copyValue(value any) (any, error) {

	const location = "rosetta.translate.copyValue"

	result, ok := copyValueAt(value, 0)

	if !ok {
		return nil, derp.Internal(location, "Value is nested too deeply to copy", fmt.Sprintf("%T", value))
	}

	return result, nil
}

// copyValueAt copies a value at one level of nesting, and returns FALSE past maxCopyDepth
func copyValueAt(value any, depth int) (any, bool) {

	// RULE: A constant that contains itself would recurse forever, and a stack overflow cannot
	// be recovered, so the copy stops at the same limit as the path rule
	if depth > maxCopyDepth {
		return nil, false
	}

	switch typed := value.(type) {

	case mapof.Any:
		result, ok := copyMap(typed, depth)
		return mapof.Any(result), ok

	case map[string]any:
		return copyMap(typed, depth)

	case sliceof.Any:
		result, ok := copySlice(typed, depth)
		return sliceof.Any(result), ok

	case []any:
		return copySlice(typed, depth)
	}

	// Scalars are copied by value already
	return value, true
}

// copyMap returns a deep copy of a map, and FALSE if any value is nested too deeply
func copyMap(value map[string]any, depth int) (map[string]any, bool) {

	result := make(map[string]any, len(value))

	for key, item := range value {

		duplicate, ok := copyValueAt(item, depth+1)

		if !ok {
			return nil, false
		}

		result[key] = duplicate
	}

	return result, true
}

// copySlice returns a deep copy of a slice, and FALSE if any item is nested too deeply
func copySlice(value []any, depth int) ([]any, bool) {

	result := make([]any, len(value))

	for index, item := range value {

		duplicate, ok := copyValueAt(item, depth+1)

		if !ok {
			return nil, false
		}

		result[index] = duplicate
	}

	return result, true
}

// isNil returns TRUE for a nil value, and for a nil pointer, slice, map, channel, or function
// held in an interface
func isNil(value any) bool {

	if value == nil {
		return true
	}

	// RULE: IsNil panics on a kind that cannot be nil, so only those kinds are asked
	switch reflect.TypeOf(value).Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
		return reflect.ValueOf(value).IsNil()
	}

	// Every other kind always holds a value
	return false
}
