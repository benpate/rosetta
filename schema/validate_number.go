package schema

import (
	"math"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/convert"
	"golang.org/x/exp/constraints"
)

// validate_Number checks that the provided value meets the requirements of the Number schema element, and updates the value if necessary.
func validate_Number(element Number, value any) (float64, bool, error) {

	// Convert the value to a Float64 (we don't do Float32)
	value64, ok := convert.FloatOk(value, 0)

	if !ok {
		return value64, false, derp.Validation("Value must be a valid floating point number")
	}

	// RULE: Number cannot be NaN
	if math.IsNaN(value64) {
		return value64, false, derp.Validation("Floating point value must not be NaN")
	}

	changed := false

	// RULE: Number cannot be "positive Infinity", but it can be clamped to a maximum
	if math.IsInf(value64, 1) && element.Maximum.IsNull() {
		return value64, false, derp.Validation("Floating point value must not be positive infinity")
	}

	// RULE: Number cannot be "negative Infinity", but it can be clamped to a minimum
	if math.IsInf(value64, -1) && element.Minimum.IsNull() {
		return value64, false, derp.Validation("Floating point value must not be negative infinity")
	}

	// RULE: Required value cannot be zero
	if element.Required && (value64 == 0) {
		return value64, false, derp.Validation("Floating point value is required")
	}

	// RULE: Rewrite value if it is below the minimum
	if element.Minimum.IsPresent() && (value64 < element.Minimum.Float()) {
		value64 = element.Minimum.Float()
		changed = true
	}

	// RULE: Rewrite value if it is above the maximum
	if element.Maximum.IsPresent() && (value64 > element.Maximum.Float()) {
		value64 = element.Maximum.Float()
		changed = true
	}

	// The remaining rules judge the clamped value, which is the one that will be stored

	// RULE: Value must be a multiple of the specified value
	if element.MultipleOf.IsPresent() && notMultipleOfFloat(value64, element.MultipleOf.Float()) {
		return value64, false, derp.Validation("Floating point value must be a multiple of " + convert.String(element.MultipleOf))
	}

	// RULE: Value must be one of the specified values
	if (len(element.Enum) > 0) && !compare.Contains(element.Enum, value64) {
		return value64, false, derp.Validation("Floating point value must be one of the specified values")
	}

	// The value satisfies every rule
	return value64, changed, nil
}

// isMultipleOfFloat reports whether value is a multiple of multipleOf.
// A multipleOf of zero is treated as "no constraint".
func isMultipleOfFloat[T constraints.Float](value, multipleOf T) bool {

	// A zero divisor is treated as "no constraint" and must not panic.
	if multipleOf == 0 {
		return true
	}

	// math.Mod cannot be used: math.Mod(0.3, 0.1) is ~0.0999, because neither operand is exact
	// in float64.  Measure how far the quotient sits from a whole number instead.
	quotient := float64(value) / float64(multipleOf)
	distance := math.Abs(quotient - math.Round(quotient))

	// The division is wrong by a few units in the last place, which grows with the QUOTIENT.
	// Below about 1e6 a fixed allowance is larger, and forgives a value built by arithmetic.
	tolerance := math.Max(multipleOfTolerance, 4*floatEpsilon*math.Abs(quotient))

	return distance <= tolerance
}

// notMultipleOfFloat returns TRUE when the value is not a multiple of multipleOf, within the
// tolerance that isMultipleOfFloat allows.
func notMultipleOfFloat[T constraints.Float](value, multipleOf T) bool {
	return !isMultipleOfFloat(value, multipleOf)
}
