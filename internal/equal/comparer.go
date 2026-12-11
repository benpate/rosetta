package equal

import "reflect"

// Comparer compares two values of type T with ==, and with reflect.DeepEqual where == panics.
type Comparer[T comparable] struct {
	guarded bool // TRUE when a value of T can hold a type that == cannot compare
}

// For returns the Comparer for type T.
func For[T comparable]() Comparer[T] {
	return Comparer[T]{guarded: mayHoldUncomparable(reflect.TypeFor[T]())}
}

// Equal returns TRUE if the two values are equal.
func (comparer Comparer[T]) Equal(a T, b T) bool {

	// RULE: Only a type that can hold an uncomparable value pays for the guarded comparison
	if comparer.guarded {
		return guardedEqual(a, b)
	}

	return a == b
}

// mayHoldUncomparable returns TRUE if == on two values of the type can panic.
func mayHoldUncomparable(valueType reflect.Type) bool {

	switch valueType.Kind() {

	// Reading every field of a struct type would allocate, so every struct is guarded
	case reflect.Interface, reflect.Struct:
		return true

	case reflect.Array:
		return mayHoldUncomparable(valueType.Elem())
	}

	return false
}

// guardedEqual compares two values with ==, and with reflect.DeepEqual when == panics.
func guardedEqual[T comparable](a T, b T) (result bool) {

	// RULE: Two values that == cannot compare are compared by their contents instead.
	// A guard would need reflect on every call, which allocates; recover does not.
	defer func() {
		if recover() != nil {
			result = reflect.DeepEqual(a, b)
		}
	}()

	return a == b
}
