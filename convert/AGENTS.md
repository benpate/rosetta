# convert

Agent notes for the `convert` package. See [README.md](README.md) for what the package is, and the `convert` section of the [root AGENTS.md](../AGENTS.md) for its conversion rules.

## Every recursive call passes depth+1 to the lowercase twin

**Each exported converter that recurses only calls its lowercase twin at depth 0 (`StringOk` calls `stringOk`), and the twin returns its default past `maxDepth`.** This covers the six scalar `…Ok` converters, the six `SliceOf…Ok` converters, `IsSlice`, `IsMap`, `SliceLength`, and `BaseTypeOK`. A recursive call that goes back through the exported function starts the count at zero again, and a value that contains itself then overflows the stack, which no `recover` catches. A call into a different converter may start at zero, as long as that converter never calls back into the one that called it.

## Interface never returns a reflect.Value

**`Interface` unwraps a `reflect.Value` that holds another, up to `maxDepth`, and returns nil for one it cannot read.** The map converters and `JoinString` have no depth twin, and rely on this to recurse through their `reflect.Value` case only once.

## readsAsScalar keeps a pointer chain linear

**The slice converters ask `isSlice` only about a value that has a scalar getter.** `isSlice` follows every pointer to the end, so asking it at each level of a pointer chain is quadratic, and a pointer that leads to itself would then take seconds per call to reach the depth limit.

## Unexported fields read differently in BaseTypeOK

**`Interface` returns nil for a value read from an unexported struct field, but `BaseTypeOK` and `mapKeyOk` read one through its kind (`Int()`, `String()`) and return it.** Those accessors do not panic on such a value. Making the two agree means refusing `CanInterface() == false` in `baseTypeOk`, which would change what callers get today.
