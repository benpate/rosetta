package translate

import (
	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
)

// valueRunner applies a constant value to the output object
type valueRunner struct {
	Value  any
	Target string
}

// Value creates a new Rule that writes a constant value to the output object
func Value(value any, target string) Rule {
	return Rule{newValueRunner(value, target)}
}

// newValueRunner returns a fully initialized valueRunner object
func newValueRunner(value any, target string) valueRunner {
	return valueRunner{
		Value:  value,
		Target: target,
	}
}

// Execute implements the Runner interface
func (runner valueRunner) Execute(_ schema.Schema, _ any, targetSchema schema.Schema, targetObject any) error {

	const location = "rosetta.translate.valueRunner.Execute"

	// Write a copy, because this rule is shared by every caller
	value, err := copyValue(runner.Value)

	if err != nil {
		return derp.Wrap(err, location, "Copying value", runner.Target)
	}

	if err := targetSchema.Set(targetObject, runner.Target, value); err != nil {
		return derp.Wrap(err, location, "Unable to set value in target", runner.Target)
	}

	return nil
}

/******************************************
 * Serialization Methods
 ******************************************/

// MarshalMap converts this `value` rule back into its map representation.
func (runner valueRunner) MarshalMap() map[string]any {
	return mapof.Any{
		"value":  runner.Value,
		"target": runner.Target,
	}
}

// UnmarshalMap populates this `value` rule from its map representation.
func (runner *valueRunner) UnmarshalMap(data mapof.Any) error {

	runner.Value = upscale(data.GetAny("value"))
	runner.Target = data.GetString("target")

	return nil
}
