# compare

Comparison helpers for values of different or unknown data types. `Interface(a, b)` coerces two arbitrary values to a common kind and returns `-1`/`0`/`1`; `WithOperator(a, op, b)` evaluates one of the `Operator` constants (`>`, `=`, `CONTAINS`, `BEGINS`, …) to a bool. Typed helpers (`Bool`, `Int`/`Int8`/…/`Int64`, `UInt`/…/`UInt64`, `Float32`/`Float64`, `String`) cover the known-type cases, and `BeginsWith`, `Contains`, and `EndsWith` test containment. Part of [rosetta](../README.md).

[![Go Reference](https://pkg.go.dev/badge/github.com/benpate/rosetta/compare.svg)](https://pkg.go.dev/github.com/benpate/rosetta/compare)

## What matters here

- **A `bool` on either side coerces the *other* operand to bool, and this runs before the numeric block.** `Interface(true, 1)` and `Interface(1, true)` both succeed symmetrically, and a bool is never treated as a number. Know this before comparing mixed bool/number data — the bool wins.
- **Numbers compare on a common numeric kind, not per-type-pair.** Any signed/unsigned/float combination is handled symmetrically through a single numeric path, so you don't get spurious "incompatible types" between, say, an `int` and a `float64`.
- **Incompatible types return an error, not a silent `0`.** `Interface` (and `WithOperator`) return a non-nil error when the two values can't be coerced to a common comparable kind — callers must check it rather than assuming `0` means "equal".
- **A nil pointer has no receiver, so its methods are never called.** `Interface` returns the incompatible-types error when either side is a nil pointer, `Contains` returns FALSE for a nil pointer container, and `IsZero` reports TRUE. A nil pointer to a type with a value-receiver `String()` or `ContainsInterface()` panicked here until `isNilPointer` guarded both dispatches. A nil slice or map is not a nil pointer, and still answers through its own methods.
- **`Maps` compares values with `==`, and by their contents only where `==` would panic.** A `map[string]any` that holds a slice or a map is compared with `reflect.DeepEqual` at that value, following [slice](../slice/)'s rule.
- **`BeginsWith`/`Contains`/`EndsWith` are substring operators handled outside the ordering path** (see `WithOperator`). They answer a containment question, not a `-1/0/1` ordering, so they're routed before the `Interface` coercion runs.

This package works around Go's pre-generics comparison gaps and will likely shrink as the standard library grows; lean on the typed helpers when the type is known and reserve `Interface` for genuinely dynamic data.
