# iterator

Agent notes for the `iterator` package. See [README.md](README.md) for what the package is.

## Every goroutine defers recoverPanic first

**`Channel` and `ChannelWithCancel` defer `recoverPanic(location)` above `defer close(result)`.** Deferred calls run last-first, so the recover runs after the close. The goroutine calls the caller's `Next` and constructor, and a panic in either would otherwise end the program.

## recoverPanic and closedChannel have copies in channel

**[channel](../channel/utilities.go) keeps its own `recoverPanic` and `closedChannel`, because neither package imports the other.** Change both together. The report names the panic's Go type with `%T`, never its value, under the root AGENTS.md's Errors rule.
