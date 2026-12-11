package deep

import "github.com/benpate/derp"

// Counter tracks how deep a walk has gone, which is what ends a value that contains itself.
// deep hands one to each Cloner and Remover, and its zero value is already done.
type Counter struct {
	depth  int  // The level of nesting the walk has reached
	limit  int  // The first level that the walk refuses
	issued bool // TRUE for the Counter handed to a Cloner or Remover, which must call Next
}

// Done returns TRUE once the walk has reached its maximum depth.
func (counter Counter) Done() bool {
	return counter.depth >= counter.limit
}

// Next returns a Counter one level deeper, for each value that a Cloner or Remover holds.
func (counter Counter) Next() Counter {
	return Counter{depth: counter.depth + 1, limit: counter.limit}
}

// newCounter returns the Counter that starts a walk at the top level.
func newCounter() Counter {
	return Counter{limit: maxDepth + 1}
}

// issue returns this Counter marked as the one handed to a Cloner or Remover.
func (counter Counter) issue() Counter {
	counter.issued = true
	return counter
}

// validate returns an error for a Counter that a Cloner or Remover did not pass on correctly.
func (counter Counter) validate(location string) error {

	// RULE: A zero Counter did not come from deep, so it has no walk to continue
	if counter.limit == 0 {
		return derp.Internal(location, "Counter must be the one deep handed to the hook")
	}

	// RULE: A Counter passed on without Next never counts a cycle that runs through its owner
	if counter.issued {
		return derp.Internal(location, "Call Next() on the Counter for each value a hook holds")
	}

	// Ready to roll
	return nil
}
