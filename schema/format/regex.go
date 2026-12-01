package format

import (
	"errors"
	"regexp"

	"github.com/benpate/rosetta/internal/describe"
)

// MatchRegex returns a StringFormat that requires the value to match the regular expression arg.
func MatchRegex(arg string) StringFormat {

	rx, err := regexp.Compile(arg)

	return func(value string) (string, error) {

		// The compile error quotes the pattern, so it is described and not passed along
		if err != nil {
			return "", errors.New(describe.Regexp(err))
		}

		if rx.Match([]byte(value)) {
			return value, nil
		}

		return value, errors.New("Does not match Regular Expression: " + arg)
	}
}
