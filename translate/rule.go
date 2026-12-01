package translate

import (
	"encoding/json"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/internal/describe"
	"github.com/benpate/rosetta/mapof"
)

// Rule represents a single mapping rule
type Rule struct {
	Runner
}

// MarshalJSON implements the json.Marshaler interface, encoding the rule's underlying Runner.
func (rule *Rule) MarshalJSON() ([]byte, error) {

	if rule.Runner == nil {
		return []byte("null"), nil
	}

	return json.Marshal(rule.Runner)
}

// MarshalMap returns the rule's underlying Runner as a map[string]any.
func (rule *Rule) MarshalMap() map[string]any {

	if rule.Runner == nil {
		return make(map[string]any)
	}

	return rule.Runner.MarshalMap()
}

// UnmarshalJSON implements the json.Unmarshaller interface
func (rule *Rule) UnmarshalJSON(data []byte) error {

	const location = "rosetta.translate.Rule.UnmarshalJSON"

	temp := mapof.NewAny()

	if err := json.Unmarshal(data, &temp); err != nil {
		return derp.Internal(location, "Error unmarshalling JSON", describe.JSON(err))
	}

	return rule.UnmarshalMap(temp)
}

// UnmarshalMap populates this object from a mapof.Any
func (rule *Rule) UnmarshalMap(data mapof.Any) error {

	const location = "rosetta.translate.Rule.UnmarshalMap"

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
