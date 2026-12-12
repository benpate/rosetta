package schema

import (
	"maps"
	"slices"
	"strings"
)

// sortedPaths returns the paths of a set of values in the order that SetAll and SetURLValues
// set them, which is the order of comparePaths
func sortedPaths[V any](values map[string]V) []string {
	return slices.SortedFunc(maps.Keys(values), comparePaths)
}

// comparePaths orders two dotted paths segment by segment, so that "tags.2" comes before
// "tags.10", and a parent ("data") comes before its children ("data.name")
func comparePaths(first string, second string) int {

	for {

		// Compare the next segment of each path
		firstHead, firstTail, firstHasMore := strings.Cut(first, ".")
		secondHead, secondTail, secondHasMore := strings.Cut(second, ".")

		if result := compareSegments(firstHead, secondHead); result != 0 {
			return result
		}

		// RULE: A path that ends first is the parent, so it is set before its children
		if !firstHasMore && !secondHasMore {
			return 0
		}

		if !firstHasMore {
			return -1
		}

		if !secondHasMore {
			return 1
		}

		// Move on to the next segment of both
		first, second = firstTail, secondTail
	}
}

// compareSegments orders two path segments: an index before a name, two list indexes as
// numbers, and two names as text
func compareSegments(first string, second string) int {

	firstIsIndex := isIndex(first)

	// RULE: Every index sorts before every name, which keeps the order total, so the first error is stable
	if firstIsIndex != isIndex(second) {

		if firstIsIndex {
			return -1
		}

		return 1
	}

	// Two names compare as text
	if !firstIsIndex {
		return strings.Compare(first, second)
	}

	// An index has no leading zeros, so a shorter one is the smaller number.  Comparing the
	// text never converts it, so an index too long for an int still sorts.
	if len(first) != len(second) {
		return len(first) - len(second)
	}

	// Indexes of the same length are in the same order as their text
	return strings.Compare(first, second)
}
