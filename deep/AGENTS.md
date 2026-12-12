# deep

Agent notes for the `deep` package. See [README.md](README.md) for what the package is and how to use it.

## Unknown types are an error in both functions, on purpose

**`Clone` and `Remove` refuse a pointer, function, channel, or a struct that is not simple, at any depth.** `Remove` strips `bto` and `bcc` before delivery, so skipping a container it cannot search would send a blind recipient out with no warning. Do not make either function pass an unknown value through. The error is `derp.Internal`, because a value of the wrong type is the program's mistake and not the client's.

## Simple types are copied by value and never searched

**`isSimpleType` accepts a boolean, number, or string, and any array or struct made only of those.** Such a value holds no map, slice, pointer, or interface, so nothing in it can be shared or hide a property. This is how the MongoDB driver's `ObjectID`, `Decimal128`, `Timestamp`, and `Regex` pass. A type that implements `Cloner` or `Remover` is never simple, so its own method is still called inside a typed slice. `time.Time` holds a pointer, so it has its own case in both switches.

## Remove refuses a simple struct that would be written out with a matching name

**`refuseMatchingField` returns an error when an exported field of a simple struct, at any depth, is written out under a name the `Matcher` selects.** `Remove` receives the struct by value and cannot delete a field, so passing it through would report success and leave a `bcc` in place. The names tested are the Go name, that name in lowercase (the BSON default), and the names in the `json` and `bson` tags. Unexported fields and a tag of `-` are skipped, which is how the driver's `Decimal128` and `Timestamp` still pass. `Clone` is not affected.

## A *sliceof.Any is the one pointer both functions follow

**It has its own case in both switches because `schema` stores every new list as one.** `Clone` returns a new pointer to a copied slice. Every other pointer is refused.

## Raw JSON is copied but never searched

**`Remove` returns an error for a `json.RawMessage`, at any depth.** It is a slice of bytes to reflection, so it would pass as a simple value, and `json.Marshal` then writes it out as an object that no one searched. `Clone` copies its bytes. A simple type with its own `MarshalJSON` that writes an object has the same gap and is not caught, since refusing every `json.Marshaler` would refuse database IDs and dates.

## Map keys are copied as they are, and never checked

**`cloneReflectedMap` deep-copies a map's values and reuses its keys, and `Remove` never looks inside a key.** A map keyed by a pointer, or by a struct that holds one, therefore copies without an error and the copy shares that pointer, which is the one gap in the rule above. No JSON or BSON decoder builds such a key. Closing it means refusing a key type that `isSimpleType` rejects, while still allowing the `any` keys of a `map[any]any`.

## The type lists in Clone and Remove must agree

**A type added to one switch belongs in the other.** The reflection fallback catches a type that is missing from a list, so a gap costs speed and not correctness, but only while both fallbacks handle the same kinds.

## Reflection covers the types rosetta cannot import

**`cloneReflected` and `removeReflected` handle every map, slice, and array by kind.** That is how the MongoDB driver's `primitive.A`, `M`, `DateTime`, and `ObjectID` are supported without importing it. The tests use look-alike types in [testTypes_test.go](testTypes_test.go) for the same reason. `primitive.D` is refused: its items are structs that hold an interface, and `Remove` could not shorten a slice it was handed by value.

## A copy keeps every container's type

**`cloneMap` and `cloneSlice` take `~map` and `~[]` constraints so that they build the caller's own type.** With a plain `map[K]V` parameter, Go infers the underlying type and a `mapof.Any` comes back as a `map[string]any`. That then fails the type assertion in `cloneAs` for any typed container that holds one, such as a `sliceof.MapOfAny`.

## Clone is generic, and cloneValue does the work

**`cloneAs[T]` asserts the result of `cloneValue` back to the caller's type; every recursive call goes through one of the two, and `Clone` only starts the walk.** A `Cloner` that returns a different type than its own is an error wherever the caller's type is concrete, and passes through where it is `any`.

## A nil item is stored as the zero value

**`cloneAs` and `cloneReflectedItem` check for a nil copy before they assert its type.** A nil interface matches no type assertion, even `.(any)`, so without the check every JSON `null` inside a container fails the copy.

## Nil containers stay nil

**A nil map or slice copies to a nil of the same type, as `maps.Clone` and `slices.Clone` do.** The simple-type cases call those two functions directly, and `cloneMap`, `cloneSlice`, and the reflected copies guard for nil to match them.

## A nil Cloner or Remover pointer is never called

**`cloneValue` and `removeValue` check `isNilPointer` before they call `DeepClone` or `DeepRemove`.** A nil pointer to a type that implements either interface with a value receiver panics when the method is called. It leads to nothing, so it copies to itself and has nothing to remove, as a nil `*sliceof.Any` does. `nilReceiver_test.go` pins both.

## Errors name the type, never the value

**Every error detail goes through `typeName`.** The values here are documents that hold blind recipients, and Emissary stores every reported error. On an error, `Clone` returns the zero value of the caller's type (nil for `any`) and never a partial copy.

## The depth limit is the only cycle guard

**`cloneValue` and `removeValue` ask `counter.Done()` first, and every container passes `counter.Next()` to what it holds.** Refusing pointers does not prevent a cycle, because maps and slices are references: `m["self"] = m` has no pointer in it. Without the limit that value overflows the stack, which is fatal and which no `recover` catches. A helper that recurses without `Next()` brings the crash back. The walk allows depths 0 through `maxDepth`, so `newCounter` sets the limit one past it, and a zero `Counter` is already done.

## Cloner and Remover are handed the Counter, and pass Next() on

**Each hook receives the `Counter` for its own level, and calls `CloneWith(value, counter.Next())` or `RemoveWith(value, counter.Next(), match)` for each value it holds.** `cloneValue` and `removeValue` mark the Counter they hand over (`issue`), and `Next()` returns an unmarked one, so `validate` refuses a handed Counter passed on as it is and a zero `Counter{}` made by the hook. Either mistake is an error on the first call, which a test of the type finds, and never an overflow that only a cycle finds. The one mistake left is a hook that calls `deep.Clone` or `deep.Remove` on its children, which starts a new count at zero. `CloneWith` and `RemoveWith` are exported for hooks alone, and return their errors unwrapped.

## The depth limit does not bound the work

**A value whose children are shared, such as `v = []any{v, v}` repeated 22 times, is walked once per path, so the work doubles with each level.** 22 levels take about 160 ms in `Clone`. JSON and BSON decoders never share a child, so only a value built in Go can reach this; do not pass one to `Clone` or `Remove`. A node budget in `Counter` would bound it, at the cost of a counter shared across siblings.

## Errors are wrapped once, at Clone and Remove

**The recursive helpers return an error as it is, including one from a `Cloner` or `Remover`, and only `Clone` and `Remove` call `derp.Wrap`.** Wrapping at every level would nest the error as deeply as the value, and the depth error would arrive 10,000 layers deep.

## A failed Remove leaves the value half-stripped

**`Remove` changes the value in place and stops at the first error.** Which names are already gone depends on map order. A caller must treat a value that failed as unusable, and never send it.

## Every removal runs on a Matcher

**`Remove` is `RemoveFunc` with `matchNames`, and the walk asks the `Matcher` about every string key.** A map of simple values is ranged over key by key, which costs more than deleting each name directly: 825 ns against 27 ns for a no-match `Remove` on a 100-key `map[string]string`. Give `Named` a fast path only with a benchmark that shows a caller needs it.

## Benchmark baseline

**[benchmark_test.go](benchmark_test.go) holds the baseline, measured 2026-11-14 on darwin/arm64 with go1.27.4.** Allocations are the number to compare, since they do not vary between runs.

| Benchmark | ns/op | allocs/op |
|---|---|---|
| `Clone_Listed` | 650 | 12 |
| `Clone_Reflected` | 1,700 | 45 |
| `Remove_Listed` | 255 | 2 |
| `Remove_Reflected` | 763 | 24 |
| `Remove_LargeStringMap` | 860 | 2 |

The listed types are why the two switches are long: reflection costs more than twice the time and allocations.

## The simple-type clause returns the value it was given

**`cloneValue` lists every simple type in one clause and returns `value`, never a typed copy of it.** A clause per type that returned its own typed variable boxed each value into a new `any`, which cost 10 more allocations on the sample document (22 against 12).

## The long switches stay flagged by revive

**`cloneValue` and `removeValue` exceed revive's length and cyclomatic limits, and that is accepted.** A clause that calls a generic helper needs its own typed variable, so those clauses cannot be merged, and moving them into helpers only moves the finding. Clauses that all do the same thing are merged into one.

## A Matcher sees the property name and nothing else

**It is not told the value, the path, or the depth.** A rule that needs one of those is a new function type, not a change to `Matcher`, because `Remover` implementations depend on its signature.

## Matchers refuse the inputs that would match everything or nothing by accident

**`HasPrefix` drops an empty prefix, and `RemoveFunc` and `RemoveWith` return an error for a nil `Matcher`.** An empty prefix begins every name, so it would delete every property. A nil `Matcher` that removed nothing would look like a successful strip.

## Functions are ordered callers first

**Each file lists its entry point, then that function's callees in the order they are first called, level by level.** A new helper goes where that order puts it, not at the end of the file. `clonerType` and `removerType` sit directly above `isSimpleType`, which is the only function that reads them.

## deep imports mapof and sliceof

**Neither `mapof` nor `sliceof` may import `deep`,** which would be a cycle.
