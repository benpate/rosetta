// Package equal compares values of a comparable type parameter without the panic that ==
// raises when two interfaces hold the same uncomparable type, such as a slice or a map.
//
// A Comparer uses == wherever == is safe. Where a value can hold an uncomparable type (an
// interface, a struct, or an array of either), it still tries == first and, only when that
// panics, compares the two values as == would, with the slices, maps, and functions inside
// them compared by contents. A Set does the same for values used as map keys, keeping the
// ones that no Go map can hold in buckets by a hash that agrees with that comparison.
//
// The kind of the type parameter is read once, when the Comparer or Set is made, so a
// comparison between two strings or two ints costs exactly what == costs.
package equal
