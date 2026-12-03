package slice

import (
	"reflect"

	"github.com/benpate/rosetta/compare"
)

// NonZero filters out all zero values from a slice
func NonZero[T comparable](original []T) []T {

	// A list of interfaces is judged by the value each item holds, so an any holding "" is zero
	if reflect.TypeFor[T]().Kind() == reflect.Interface {
		return Filter(original, func(item T) bool {
			return compare.NotZero(item)
		})
	}

	// Every other item is compared with the zero value of its own type
	var zero T

	return Filter(original, func(item T) bool {
		return item != zero
	})
}
