# channel

Agent notes for the `channel` package. See [README.md](README.md) for what the package is, and the `channel` section of the [root AGENTS.md](../AGENTS.md) for its known structural defects.

## Every goroutine defers recoverPanic first

**`defer recoverPanic(location)` is the first line of every goroutine this package starts, above `defer close(...)`.** Deferred calls run last-first, so the recover runs after the close and also catches a panic from the close. A goroutine without it ends the program when a caller's callback panics, and the caller's own `recover` never sees it.

## Arguments are checked before the goroutine starts

**A nil input or callback returns a closed channel at once, and a nil output makes `Pipe` do nothing.** A nil channel blocks forever, so a check inside the goroutine would leave the goroutine and its reader waiting instead of failing.

## recoverPanic and closedChannel have copies in iterator

**[iterator](../iterator/utilities.go) keeps its own `recoverPanic` and `closedChannel`, because neither package imports the other.** Change both together. The report names the panic's Go type with `%T`, never its value, under the root AGENTS.md's Errors rule.
