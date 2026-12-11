# iterator

Adapters that drain a cursor-style `Iterator` (`Next(any) bool` + `Count() int`) into a slice, channel, or mapped result. Part of [rosetta](../README.md).

This is the **legacy** iteration interface, predating Go 1.23 range-over-func. For new code using `iter.Seq`, see [ranges](../ranges/); reach for this package only when adapting a type that already implements the `Iterator` interface (e.g. a database cursor).

## What matters here

- **`Next` populates a value through a pointer, so the `constructor func() T` must return a FRESH value each call.** `Slice`, `Channel`, and `ChannelWithCancel` call the constructor before every call to `Next` and pass `&value` to it. If the constructor returns a shared/aliased value, every slice entry ends up pointing at the same mutated item. Allocate a new zero value each time. `Map` takes no constructor: it resets its value to the zero value after each item.
- **`Channel` spawns a goroutine that closes its output and runs until the iterator is exhausted.** If the consumer stops reading early, the goroutine blocks forever (leak). Use `ChannelWithCancel` and signal its `cancel` channel to stop early.
- **`Map` and `Slice` pre-allocate capacity from `Count()`, up to 1,024 items.** An `Iterator` whose `Count()` is wrong, negative, or too large to allocate is still read in full; only the first allocation is affected.
- **A nil argument returns an empty result.** `Map` and `Slice` return an empty slice for a nil `Iterator`, `fn`, or constructor, and `Channel` and `ChannelWithCancel` return a closed channel without starting a goroutine. A nil `cancel` channel is allowed, and never cancels.
- **A panic in the goroutine that `Channel` or `ChannelWithCancel` starts is recovered, reported, and closes the channel.** A panic in `Next` or the constructor is reported through `derp.Report` as an internal error that names the function and the panic's Go type, never its value. `Map` and `Slice` run on the caller's goroutine, so a panic there reaches the caller as usual.
