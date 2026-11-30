package schema

import "strings"

// rewrite records the path of a single value that was modified during validation.
// It never holds the value itself, which can be private data.
type rewrite struct {
	Path string // Dot-separated path to the rewritten value ("" means the root value)
}

// rewriteList collects every value that was modified during a validation pass.
// An empty list means the value already conforms to the schema.
type rewriteList []rewrite

// newRewriteList returns a single-item rewriteList when a leaf value has been
// changed, or nil when it has not.  Parent objects and arrays fill in the Path
// as the change bubbles up through them.
func newRewriteList(changed bool) rewriteList {

	if !changed {
		return nil
	}

	return rewriteList{{}}
}

// prefix prepends a path segment (a property name or array index) to every
// rewrite in the list, and returns the list for chaining.
func (list rewriteList) prefix(segment string) rewriteList {

	for index := range list {
		if list[index].Path == "" {
			list[index].Path = segment
		} else {
			list[index].Path = segment + "." + list[index].Path
		}
	}

	return list
}

// paths returns the dot-separated path of every rewrite in the list, so that
// callers can report which values were modified.
func (list rewriteList) paths() []string {

	result := make([]string, len(list))

	for index, item := range list {
		result[index] = item.Path
	}

	return result
}

// details names every rewritten path as one derp error detail
func (list rewriteList) details() string {
	return strings.Join(list.paths(), ", ")
}
