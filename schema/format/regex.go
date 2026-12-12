package format

import (
	"regexp"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/internal/describe"
)

// MatchRegex returns a StringFormat that requires the value to match the regular expression arg.
func MatchRegex(arg string) StringFormat {

	rx, err := regexp.Compile(arg)

	return func(value string) (string, error) {

		// RULE: A pattern that does not compile is the schema author's mistake: a 500.
		// The compile error quotes the pattern, so it is described and not passed along
		if err != nil {
			return "", derp.Internal("format.MatchRegex", "Evaluating pattern", describe.Regexp(err))
		}

		if rx.Match([]byte(value)) {
			return value, nil
		}

		// The message names neither the pattern nor the value
		return value, derp.Validation("Value must match pattern")
	}
}
