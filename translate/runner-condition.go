package translate

import (
	"text/template"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/funcmap"
	"github.com/benpate/rosetta/internal/describe"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
)

// conditionRunner evaluates a condition, and executes a list of rules if the condition is true
type conditionRunner struct {
	Condition    *template.Template
	ConditionRaw string
	ThenRules    Pipeline
	ElseRules    Pipeline
}

// Condition creates a new Rule that executes a condition, and then runs a set of rules based on the result
func Condition(condition string, thenRules []Rule, elseRules []Rule) Rule {

	conditionTemplate, err := template.New("").Funcs(funcmap.All()).Parse(condition)

	// This constructor cannot return an error, so a malformed condition is reported and the
	// template left nil; executeTemplate guards against the nil so Execute simply takes the ELSE branch.
	if err != nil {
		derp.Report(derp.Internal("rosetta.translate.Condition", "Error parsing `if` condition template", describe.TemplateParse(err)))
	}

	return Rule{
		conditionRunner{
			Condition:    conditionTemplate,
			ConditionRaw: condition,
			ThenRules:    thenRules,
			ElseRules:    elseRules,
		},
	}
}

// Execute implements the Runner interface
func (runner conditionRunner) Execute(sourceSchema schema.Schema, sourceValue any, targetSchema schema.Schema, targetValue any) error {

	const location = "rosetta.translate.conditionRunner.Execute"

	// If the condition is true, execute the THEN rules
	if condition := executeTemplate(runner.Condition, sourceValue); convert.Bool(condition) {

		if err := runner.ThenRules.Execute(sourceSchema, sourceValue, targetSchema, targetValue); err != nil {
			return derp.Wrap(err, location, "Error executing rules")
		}

		return nil
	}

	// Otherwise, execute the ELSE rules
	if err := runner.ElseRules.Execute(sourceSchema, sourceValue, targetSchema, targetValue); err != nil {
		return derp.Wrap(err, location, "Error executing rules")
	}

	return nil
}

/******************************************
 * Serialization Methods
 ******************************************/

// MarshalMap converts this `condition` rule back into its map representation.
func (runner conditionRunner) MarshalMap() map[string]any {
	return map[string]any{
		"if":   runner.ConditionRaw,
		"then": runner.ThenRules.MarshalSliceOfMap(),
		"else": runner.ElseRules.MarshalSliceOfMap(),
	}
}

// UnmarshalMap populates this `condition` rule from its map representation.
func (runner *conditionRunner) UnmarshalMap(data mapof.Any) error {

	return runner.populate(
		data.GetString("if"),
		data.GetSliceOfPlainMap("then"),
		data.GetSliceOfPlainMap("else"),
	)
}

// populate assigns the parsed fields of this `condition` rule for UnmarshalMap. The Condition
// constructor takes rules that are already built, so it does not go through here.
func (runner *conditionRunner) populate(condition string, thenRules []map[string]any, elseRules []map[string]any) error {

	const location = "rosetta.translate.conditionRunner.UnmarshalMap"

	// Parse Condition, with the same funcmap that the Condition constructor uses
	conditionTemplate, err := template.New("").Funcs(funcmap.All()).Parse(condition)

	if err != nil {
		return derp.Internal(location, "Error parsing `if` condition template", describe.TemplateParse(err))
	}

	// Parse Then Rules
	thenPipeline, err := NewFromMap(thenRules...)

	if err != nil {
		return derp.Wrap(err, location, "Unable to create `then` rules")
	}

	// Parse Else Rules
	elsePipeline, err := NewFromMap(elseRules...)

	if err != nil {
		return derp.Wrap(err, location, "Unable to create `else` rules")
	}

	// Apply values
	runner.Condition = conditionTemplate
	runner.ConditionRaw = condition
	runner.ThenRules = thenPipeline
	runner.ElseRules = elsePipeline

	return nil
}
