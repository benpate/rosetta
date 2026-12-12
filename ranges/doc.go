// Package ranges provides combinators for iter.Seq iterators: Filter, Map,
// Limit, Join, Unique, Empty, and Values, plus Slice to collect one.
//
// Everything here is lazy. Each combinator returns a new iter.Seq that pulls
// from its source only as the consumer ranges over it, so chaining them
// composes a single pass rather than building intermediate slices, and stopping
// early stops the whole chain.
//
// Each combinator takes its source sequence and returns a new one, so the
// output of one can be passed straight into the next.
package ranges
