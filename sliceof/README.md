# sliceof

Generic, slice-backed types (`sliceof.Any`, `sliceof.Int`, `sliceof.Float`, `sliceof.String`, `sliceof.Object[T]`, and the `MapOfAny`/`MapOfString` variants) that add typed accessors, grouping, and schema integration on top of a plain Go slice. The slice analogue of [mapof](../mapof/); part of [rosetta](../README.md).

## What matters here

- **`Shuffle` uses `math/rand/v2`, not `crypto/rand` — intentionally.** Ordering randomization is not security-sensitive, so the cheaper PRNG is correct here. Do not "upgrade" it to `crypto/rand`.
- **These types implement the `schema` array interfaces** (`Length`, `GetIndex`, `SetIndex`, `SetValue`, plus `GetPointer` on `Any`, `Object[T]`, `MapOfAny`, and `MapOfString`). That is the seam the [schema](../schema/) engine walks for array paths; index access there is bounds-checked by `schema.Index`, so out-of-range paths fail safely rather than panicking.
- **`sliceof.Object[T]` is generic over the element type**, while the scalar types (`Any`, `Int`, …) are concrete named slices. Reach for the concrete types when the element type is fixed; use `Object[T]` only when you genuinely need the type parameter.
- **Reads are bounds-safe; `SetIndex` grows the slice to fit.** `GetIndex` past the end returns the zero value with `ok=false` (via `slice.AtOK`); `SetIndex` at an out-of-range index *extends* the slice (`growSlice`) rather than failing, so setting index 100 on an empty slice yields a length-101 slice with zero-value gaps. Know this before using `SetIndex` with caller-supplied indices.
- **A nil receiver returns the method's failure.** Through a nil `*sliceof.X`, `SetIndex`, the `SetXxx` setters, `Remove`, and `RemoveAt` return FALSE, `GetPointer` returns `(nil, false)`, `SetValue` returns an error, and `Append` does nothing. A nil slice behind a non-nil pointer still works, and so do value methods on a nil slice.
- **A nil predicate matches nothing.** `Filter` returns an empty slice, `Find` returns `(zero, false)`, and `Contains(func)` on `MapOfAny`, `MapOfString`, and `Object[T]` returns FALSE.
- **`Any` compares values that `==` cannot compare by their contents.** `Contains`, `ContainsInterface`, `ContainsAny`, `ContainsAll`, and `Equal` follow [slice](../slice/)'s rule, so `Any{[]int{1}}.Contains([]int{1})` is TRUE.
- **The `Any` and `Object[T]` groupers read a nil pointer element as an empty field,** because it has no receiver to call `GetStringOK` on. An element without `GetStringOK` still makes `IsHeader` and `IsFooter` FALSE.
- **`Clone` exists only on the scalar types (`Int`, `Float`, and `String`),** where one `slices.Clone` copies everything. A `Clone` on a type that holds maps, slices, or `T` must copy deeply, so do not add a shallow one.
