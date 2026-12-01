package schema

import (
	"regexp"
	"unicode/utf8"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/internal/describe"
)

// validate_String checks that the provided value meets the requirements of the String schema element, and updates the value if necessary.
func validate_String(element String, value string) (string, bool, error) {

	// Steps that REWRITE the value run first (format, truncate, format again), and only then do
	// the accept/reject rules run, against the value as it will actually be stored.  This is
	// what lets a value produced by Set always pass a subsequent Validate.

	const location = "schema.validate_String"

	// Remember the original so we can report whether any rewrite step changed the value.
	original := value

	// REWRITE: apply formatting functions (they may shrink or rewrite the value).
	value, err := applyStringFormats(element, value)
	if err != nil {
		return value, false, derp.Wrap(err, location, "Applying format functions")
	}

	// REWRITE: truncate to the maximum length, and format the result once more
	value, err = truncateFormatted(element, value)
	if err != nil {
		return value, false, derp.Wrap(err, location, "Applying format functions")
	}

	changed := (value != original)

	// All rewriting is complete; the remaining rules only accept or reject the final value.

	// Verify required fields
	if element.Required && (value == "") {
		return value, false, derp.Validation("Value is required")
	}

	// Validate minimum value
	if (element.MinValue != "") && (value < element.MinValue) {
		return value, false, derp.Validation("Minimum value is " + element.MinValue)
	}

	// Validate maximum value
	if (element.MaxValue != "") && (value > element.MaxValue) {
		return value, false, derp.Validation("Maximum value is " + element.MaxValue)
	}

	// Validate minimum length (measured in runes, not bytes)
	if (element.MinLength > 0) && (utf8.RuneCountInString(value) < element.MinLength) {
		return value, false, derp.Validation("Minimum length is " + convert.String(element.MinLength))
	}

	// Validate enumerated values
	if len(element.Enum) > 0 {
		if (value != "") && (compare.NotContains(element.Enum, value)) {
			return value, false, derp.Validation("Must be one of the specified values")
		}
	}

	// Validate regex Pattern (accept/reject only; it never rewrites the value)
	if element.Pattern != "" {
		if matched, err := regexp.MatchString(element.Pattern, value); err != nil {
			return value, false, derp.Internal(location, "Evaluating pattern", describe.Regexp(err))
		} else if !matched {
			// Name neither the pattern nor the value: patterns guard secrets such as API keys
			return value, false, derp.Validation("Value must match pattern")
		}
	}

	// Successfully validated/updated the value.
	return value, changed, nil
}

// truncateFormatted cuts a formatted value to the element's MaxLength (in runes, never splitting
// one) and formats the result again, because a cut can leave something the formatter rewrites.
func truncateFormatted(element String, value string) (string, error) {

	// RULE: Only a value that is too long is cut
	if (element.MaxLength <= 0) || (utf8.RuneCountInString(value) <= element.MaxLength) {
		return value, nil
	}

	runes := []rune(value)

	// A format can lengthen the cut text (html escapes a cut "&am" as "&amp;am"), so cut one
	// rune earlier until the formatted result fits
	for cut := element.MaxLength; cut > 0; cut-- {

		result, err := applyStringFormats(element, string(runes[:cut]))

		if err != nil {
			return value, err
		}

		if utf8.RuneCountInString(result) <= element.MaxLength {
			return result, nil
		}
	}

	// Nothing fits, which happens when one character formats to more than MaxLength
	return applyStringFormats(element, "")
}

// applyStringFormats runs every formatting function for the element over the value in order,
// returning the rewritten value or the first formatting error.
func applyStringFormats(element String, value string) (string, error) {
	for _, formatFunc := range element.formatFunctions() {
		formatted, err := formatFunc(value)
		if err != nil {
			return value, err
		}
		value = formatted
	}
	return value, nil
}
