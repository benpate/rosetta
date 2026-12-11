# equal

Compares values of a `comparable` type parameter without the panic that `==` raises when two interfaces hold the same uncomparable type, such as `[]int` or `map[string]any`. It is shared by [slice](../../slice/), [maps](../../maps/), [ranges](../../ranges/), [mapof](../../mapof/), and `compare.Maps`, so that they all follow one rule; see [rosetta](../../README.md).

- **`==` first, `reflect.DeepEqual` only where `==` panics.** Two values that `==` cannot compare are equal when their contents are, and every other pair compares exactly as `==` compares it: pointers by address, and NaN never equal.
- **The guard costs nothing for a type that cannot hold an uncomparable value.** `For`, `Index`, `NewSet`, and `Hashable` read the kind of the type parameter once. Strings, numbers, pointers, and arrays of those use `==` alone; interfaces, structs, and arrays of either take the guarded path, which recovers from the panic instead of calling reflect on every comparison, because reflect allocates and recover does not.
- **`Set` holds values that no Go map can hold in a list,** and compares them by contents, so `ranges.Unique` does not panic on a slice in an `any`.
