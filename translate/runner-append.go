package translate

import (
	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
)

// appendRunner appends a constant value to a list in the output object
type appendRunner struct {
	Append any
	Target string
}

// Append creates a Rule that appends a constant value to the list at target in the output object
func Append(append any, target string) Rule {
	return Rule{newAppendRunner(append, target)}
}

// newAppendRunner returns a fully initialized appendRunner object
func newAppendRunner(append any, target string) appendRunner {
	return appendRunner{
		Append: append,
		Target: target,
	}
}

// Execute implements the Runner interface
func (runner appendRunner) Execute(_ schema.Schema, _ any, targetSchema schema.Schema, targteObject any) error {

	// Append a copy, because this rule is shared by every caller
	value, err := copyValue(runner.Append)

	if err != nil {
		return derp.Wrap(err, "rosetta.translate.appendRunner.Execute", "Copying value", runner.Target)
	}

	if err := targetSchema.Append(targteObject, runner.Target, value); err != nil {
		return derp.Wrap(err, "rosetta.translate.appendRunner.Set", "Unable to set value in target", runner.Target)
	}

	return nil
}

/******************************************
 * Serialization Methods
 ******************************************/

// MarshalMap converts this `append` rule back into its map representation.
func (runner appendRunner) MarshalMap() map[string]any {
	return mapof.Any{
		"append": runner.Append,
		"target": runner.Target,
	}
}

// UnmarshalMap populates this `append` rule from its map representation.
func (runner *appendRunner) UnmarshalMap(data mapof.Any) error {

	runner.Append = upscale(data.GetAny("append"))
	runner.Target = data.GetString("target")

	return nil
}
