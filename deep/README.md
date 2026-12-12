# deep

Functions that reach every level of nested data: `deep.Clone` makes a copy that shares nothing with the original, and `deep.Remove` and `deep.RemoveFunc` delete properties wherever they appear. Both are written for the maps and slices that a JSON or database decoder returns. Part of [rosetta](../README.md).

[![Go Reference](https://pkg.go.dev/badge/github.com/benpate/rosetta/deep.svg)](https://pkg.go.dev/github.com/benpate/rosetta/deep)

A shallow copy such as `maps.Clone` still shares every nested map and slice, so a change to the copy's `object` changes the original's too. `deep.Clone` shares none of them, which makes it safe to change a document that something else still reads.

```go
// Clone the activity, so that the stored original keeps its blind recipients
outbound, err := deep.Clone(activity)

if err != nil {
	return err
}

// Remove `bto` and `bcc` from the activity, its object, and everything inside them
if err := deep.Remove(outbound, "bto", "bcc"); err != nil {
	return err
}
```

### What can be copied and searched

Booleans, numbers, strings, `time.Time`, and every map, slice, and array of them, to any depth. That includes the named types in [mapof](../mapof/README.md) and [sliceof](../sliceof/README.md), and types this package has never heard of, such as the MongoDB driver's `primitive.M` and `primitive.A`. A struct or array that holds none of the things below, such as the driver's `ObjectID`, `Decimal128`, and `Timestamp`, counts as a simple value. A copy keeps the type of every container, and a nil map or slice stays nil.

`deep.Clone` returns the type it was given, so a `map[string]any` comes back as a `map[string]any` with no type assertion. An untyped `nil` has no type to return, so a literal is written as `deep.Clone[any](nil)`.

### What is refused

A pointer, function, channel, or a struct that holds a map, slice, pointer, or interface is an error in both functions, wherever it is nested. `Remove` also returns an error for a struct of simple fields when one of them is written out under a name it was asked to remove, since it cannot delete a struct field. A copy that still shared a pointer would not be a deep copy, and a property left behind inside a struct would go unnoticed. That rules out the driver's `primitive.D`, which is a slice of such structs. The one pointer both functions follow is a `*sliceof.Any`, which is how [schema](../schema/README.md) stores a new list. A type can opt in by implementing `deep.Cloner` or `deep.Remover`. Each is handed a `deep.Counter`, and passes `counter.Next()` for every value it holds:

```go
// DeepClone returns a deep copy of this Envelope. Passing counter.Next() for the value
// it holds is what stops a value that contains itself.
func (envelope *Envelope) DeepClone(counter deep.Counter) (any, error) {

	body, err := deep.CloneWith(envelope.Body, counter.Next())

	if err != nil {
		return nil, err
	}

	return &Envelope{Body: body}, nil
}
```

`deep.Remove` changes the value it is given, so clone first when the original must survive. If it returns an error, some names may already be gone and others not, so a value that failed must not be used as if it were clean.

### Choosing what to remove

`deep.Remove` matches whole, case-sensitive property names. `deep.RemoveFunc` takes a `deep.Matcher`, a function that is asked about each property name, for every other rule:

```go
// Remove every property in a reserved namespace
err := deep.RemoveFunc(document, deep.HasPrefix("emissary:", "x-"))

// Combine rules
err = deep.RemoveFunc(document, deep.AnyOf(deep.Named("bto", "bcc"), deep.HasPrefix("x-")))

// Or write one
err = deep.RemoveFunc(document, func(name string) bool {
	return strings.EqualFold(name, "bcc")
})
```

`deep.Named`, `deep.HasPrefix`, and `deep.AnyOf` are the Matchers that come with the package. `deep.HasPrefix` ignores an empty prefix, which would otherwise match every property.

### Maximum depth

Both functions stop with an error once they are 10,000 levels deep, which is the deepest document Go's JSON decoder will read. The limit is what stops a map or slice that contains itself, which would otherwise never end.

A `deep.Counter` carries that count into a `Cloner` or `Remover`. Its fields are private, so the only ways to move it are `Next()`, one level deeper, and `Done()`, which reports the limit. `CloneWith` and `RemoveWith` refuse the Counter a hook was handed if it is passed on without `Next()`, and refuse a zero `Counter{}`, so either mistake is an error on the first call, not a stack overflow on a cycle. A hook must reach its children only through `CloneWith` and `RemoveWith`: calling `deep.Clone`, `deep.Remove`, or a child's own `DeepClone` starts a new count, and a cycle through that hook overflows the stack.
