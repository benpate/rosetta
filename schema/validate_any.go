package schema

import (
	"github.com/benpate/derp"
	"github.com/benpate/rosetta/compare"
)

// validate_Any checks that the provided value meets the requirements of the schema element.
// An Any constrains nothing but presence, so the value is always returned as it was given.
func validate_Any[T any](element Any, value T) (T, bool, error) {

	// RULE: A required Any needs a present value, by the same test its required-if applies.
	// A struct hands back a pointer to its field, so the value it points to is what is tested.
	if element.Required && compare.IsZero(pointedValue(value)) {
		return value, false, derp.Validation("Value is required")
	}

	return value, false, nil
}
