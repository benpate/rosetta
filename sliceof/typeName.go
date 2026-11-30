package sliceof

import "fmt"

// typeName names a value's Go type for an error detail
func typeName(value any) string {

	// Errors name the type and never the value, because a slice can hold private data
	return fmt.Sprintf("%T", value)
}
