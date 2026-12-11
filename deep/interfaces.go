package deep

// Cloner is implemented by a value that returns a deep copy of itself. It clones each value
// it holds with CloneWith(value, counter.Next()).
type Cloner interface {
	DeepClone(counter Counter) (any, error)
}

// Remover is implemented by a value that deletes the matching properties from itself. It
// searches each value it holds with RemoveWith(value, counter.Next(), match).
type Remover interface {
	DeepRemove(counter Counter, match Matcher) error
}
