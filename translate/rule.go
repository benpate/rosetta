package translate

import (
	"encoding/json"
	"reflect"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/internal/describe"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
)

// Rule represents a single mapping rule
type Rule struct {
	Runner
}

// Execute runs the rule's Runner, and returns an error for a Rule that has no Runner
func (rule Rule) Execute(
	inSchema schema.Schema, inObject any, outSchema schema.Schema, outObject any,
) error {

	const location = "rosetta.translate.Rule.Execute"

	// RULE: A zero Rule has no Runner, and calling it would panic
	if rule.Runner == nil {
		return derp.Internal(location, "Rule is empty")
	}

	return rule.Runner.Execute(inSchema, inObject, outSchema, outObject)
}

// MarshalJSON implements the json.Marshaler interface, encoding the rule's underlying Runner.
func (rule *Rule) MarshalJSON() ([]byte, error) {

	// RULE: A nil or empty Rule has no Runner to encode, and reading it would panic
	if (rule == nil) || (rule.Runner == nil) {
		return []byte("null"), nil
	}

	return json.Marshal(rule.Runner)
}

// MarshalMap returns the rule's underlying Runner as a map[string]any.
func (rule *Rule) MarshalMap() map[string]any {

	// RULE: A nil or empty Rule has no Runner to read, and reading it would panic
	if (rule == nil) || (rule.Runner == nil) {
		return make(map[string]any)
	}

	return rule.Runner.MarshalMap()
}

// UnmarshalJSON implements the json.Unmarshaller interface
func (rule *Rule) UnmarshalJSON(data []byte) error {

	const location = "rosetta.translate.Rule.UnmarshalJSON"

	// RULE: A nil Rule has nowhere to store the Runner
	if rule == nil {
		return derp.Internal(location, "Rule must not be nil")
	}

	temp := mapof.NewAny()

	if err := json.Unmarshal(data, &temp); err != nil {
		return derp.Internal(location, "Error unmarshalling JSON", describe.JSON(err))
	}

	return rule.UnmarshalMap(temp)
}

// UnmarshalMap populates this object from a mapof.Any
func (rule *Rule) UnmarshalMap(data mapof.Any) error {

	const location = "rosetta.translate.Rule.UnmarshalMap"

	// RULE: A nil Rule has nowhere to store the Runner
	if rule == nil {
		return derp.Internal(location, "Rule must not be nil")
	}

	// RULE: Nested rules are parsed by recursion, so a map that contains itself would overflow the stack
	if isTooDeep(reflect.ValueOf(map[string]any(data)), 0) {
		return derp.Internal(location, "Rule is nested too deeply")
	}

	// Append Runner
	if append := data.GetAny("append"); append != nil {

		runner := appendRunner{}

		if err := runner.UnmarshalMap(data); err != nil {
			return derp.Wrap(err, location, "Error unmarshalling AppendRunner")
		}

		rule.Runner = runner
		return nil
	}

	// Condition Runner
	if condition := data.GetString("if"); condition != "" {

		runner := conditionRunner{}

		if err := runner.UnmarshalMap(data); err != nil {
			return derp.Wrap(err, location, "Error unmarshalling ConditionRunner")
		}

		rule.Runner = runner
		return nil
	}

	// First Runner
	if first := data.GetAny("first"); first != nil {

		runner := firstRunner{}

		if err := runner.UnmarshalMap(data); err != nil {
			return derp.Wrap(err, location, "Error unmarshalling FirstRunner")
		}

		rule.Runner = runner
		return nil
	}

	// ForEach Runner
	if sourcePath := data.GetString("forEach"); sourcePath != "" {

		runner := forEachRunner{}

		if err := runner.UnmarshalMap(data); err != nil {
			return derp.Wrap(err, location, "Error unmarshalling ForEachRunner")
		}

		rule.Runner = runner
		return nil
	}

	// Path Runner
	if path := data.GetString("path"); path != "" {

		runner := pathRunner{}

		if err := runner.UnmarshalMap(data); err != nil {
			return derp.Wrap(err, location, "Error unmarshalling ForEachRunner")
		}

		rule.Runner = runner
		return nil
	}

	// Expression Runner
	if expression := data.GetString("expression"); expression != "" {

		runner := expressionRunner{}

		if err := runner.UnmarshalMap(data); err != nil {
			return derp.Wrap(err, location, "Error unmarshalling ExpressionRunner")
		}

		rule.Runner = runner
		return nil
	}

	// Value Runner
	if value := data.GetAny("value"); value != nil {

		runner := valueRunner{}

		if err := runner.UnmarshalMap(data); err != nil {
			return derp.Wrap(err, location, "Error unmarshalling ValueRunner")
		}

		rule.Runner = runner
		return nil
	}

	// Unrecognized Ruleset
	return derp.Internal(location, "No valid runner found in rule")
}
