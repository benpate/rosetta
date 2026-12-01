package funcmap

import (
	"slices"
	"strings"

	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/first"
	"github.com/benpate/rosetta/sliceof"
)

// addStringFuncs registers the string manipulation helpers in the template funcmap.
func addStringFuncs(target map[string]any) {

	target["string"] = func(value any) string {
		return convert.String(value)
	}

	target["split"] = func(value string, separator string) sliceof.String {
		if value == "" {
			return sliceof.String{}
		}
		return strings.Split(value, separator)
	}

	target["firstNonZero"] = func(values ...string) string {
		return first.String(values...)
	}

	target["join"] = func(values ...string) string {
		return strings.Join(values, "")
	}

	target["append"] = func(first []string, second []string) sliceof.String {
		// Clip the spare capacity, so the result is a copy and never a write into the caller's data
		return append(slices.Clip(first), second...)
	}

	target["pluralize"] = func(count any, single string, plural string) string {

		if countInt := convert.Int(count); countInt == 1 {
			return single
		}

		return plural
	}

	target["lowerCase"] = func(name any) string {
		return strings.ToLower(convert.String(name))
	}

	target["trim"] = func(value string) string {
		return strings.TrimSpace(value)
	}

	target["hasPrefix"] = func(a string, b string) bool {
		return strings.HasPrefix(a, b)
	}

	target["concat"] = func(values ...any) string {
		result := ""
		for _, value := range values {
			result += convert.String(value)
		}
		return result
	}
}
