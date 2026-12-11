package translate

import (
	"fmt"
	"reflect"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	deepcopy "github.com/tiendc/go-deepcopy"
)

// pathRunner retrieves a value from the input object, and writes it to the output object
type pathRunner struct {
	Path   string
	Target string
}

// Path creates a new Rule that copies a value from one location to another
func Path(from string, target string) Rule {
	return Rule{newPathRunner(from, target)}
}

// newPathRunner returns a fully initialized pathRunner object
func newPathRunner(path string, target string) pathRunner {
	return pathRunner{
		Path:   path,
		Target: target,
	}
}

// Execute implements the Runner interface
func (runner pathRunner) Execute(sourceSchema schema.Schema, sourceObject any, targetSchema schema.Schema, targetObject any) error {

	const location = "rosetta.translate.pathRunner.Execute"

	var duplicateValue any = ""

	// Get the source value from the source object
	sourceValue, err := sourceSchema.Get(sourceObject, runner.Path)

	// A source that holds nil is written as a missing one is.  deepcopy refuses to copy nil.
	if (err == nil) && (sourceValue != nil) {

		// RULE: deepcopy has no depth limit, so a value that contains itself would overflow the
		// stack, which no recover catches.  It is refused before the copy instead.
		if isTooDeep(reflect.ValueOf(sourceValue), 0) {
			return derp.Internal(location, "Value is nested too deeply to copy", runner.Path, fmt.Sprintf("%T", sourceValue))
		}

		// Make a deep copy of the source (to prevent pointer shenanigans). This moves to
		// rosetta/deep once it can copy pointers and structs; see AGENTS.md.
		if err := deepcopy.Copy(&duplicateValue, sourceValue); err != nil {
			return derp.Internal(location, "Unable to deep copy value", runner.Path, fmt.Sprintf("%T", sourceValue), fmt.Sprintf("%T", err))
		}

		// Dereference pointers (if applicable)
		duplicateValue = convert.Element(duplicateValue)
	}

	// Set the value in the target object. Errors name the value's type, never the value,
	// because a path may name a whole sub-record
	if err := targetSchema.Set(targetObject, runner.Target, duplicateValue); err != nil {
		return derp.Wrap(err, location, "Unable to set target value", runner.Target, fmt.Sprintf("%T", sourceValue))
	}

	// Success.
	return nil
}

/******************************************
 * Serialization Methods
 ******************************************/

// MarshalMap converts this `path` rule back into its map representation.
func (runner pathRunner) MarshalMap() map[string]any {
	return map[string]any{
		"path":   runner.Path,
		"target": runner.Target,
	}
}

// UnmarshalMap populates this `path` rule from its map representation.
func (runner *pathRunner) UnmarshalMap(data mapof.Any) error {

	runner.Path = data.GetString("path")
	runner.Target = data.GetString("target")

	return nil
}
