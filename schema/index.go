package schema

import (
	"strconv"
)

// Index converts a string into an array index, and TRUE if it is a plain run of digits below every
// maximum provided. Otherwise it returns FALSE, with 0 or one less than the first maximum reached.
func Index(token string, maxLengths ...int) (int, bool) {

	// RULE: One item has one name.  A sign, a leading zero, or a space ("+1", "01", " 1") is
	// refused, as isIndex refuses it beneath Any, so that it cannot alias the item it parses to.
	if !isIndex(token) {
		return 0, false
	}

	// Only a run of digits too long for an int fails here
	result, err := strconv.Atoi(token)

	if err != nil {
		return 0, false
	}

	for _, maxLength := range maxLengths {
		if result >= maxLength {
			return maxLength - 1, false
		}
	}

	return result, true
}
