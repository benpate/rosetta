# maps

Generic free functions over plain Go maps: `Equal`/`NotEqual` (value comparison), `Keys`/`Values` (extract slices), and `KeysSorted`. Part of [rosetta](../README.md).

This is the map analogue of [slice](../slice/); for typed map *values* with accessors, see [mapof](../mapof/).

## What matters here

- **`Keys` and `Values` return results in map-iteration order, which Go randomizes — they do NOT sort.** If you need deterministic output (for comparison, display, or golden tests), use `KeysSorted`. Reaching for `Keys` and expecting stable order is a silent flakiness bug.
- **`Equal` compares values with `==`, and by their contents only where `==` would panic.** A `map[string]any` that holds a slice or a map is compared with `reflect.DeepEqual` at that value, following [slice](../slice/)'s rule. Every other value still compares by `==`: pointers by address, and NaN never equal.
