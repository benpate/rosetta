package schema

import (
	"github.com/benpate/derp"
	"github.com/benpate/rosetta/list"
)

// validateOwnRequiredIf returns an error if the condition holds and the element's value is absent,
// by the same test that Required applies
func validateOwnRequiredIf(
	schema Schema, element Element, condition string, path list.List, globalValue any,
) error {

	const location = "schema.validateOwnRequiredIf"

	if condition == "" {
		return nil
	}

	// Evaluate the condition against the whole value
	isRequired, err := schema.evaluateCondition(globalValue, condition)

	if err != nil {
		return derp.Wrap(err, location, "Evaluating required-if condition", path.String())
	}

	if !isRequired {
		return nil
	}

	// Find this element's value, measured from the schema root
	isPresent, err := hasValue(schema, element, path, globalValue)

	if err != nil {
		return derp.Wrap(err, location, "Getting value for path", path.String())
	}

	if isPresent {
		return nil
	}

	return derp.Validation(
		"Field: " + path.String() + " is required based on condition: " + condition,
	)
}
