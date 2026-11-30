package schema

import "strings"

// rewriteList holds the dot-separated path of every value that was modified during a
// validation pass ("" means the root value). It never holds a value, which can be private data.
type rewriteList []string

// newRewriteList returns a single-item rewriteList when a leaf value has been
// changed, or nil when it has not. Parent objects and arrays fill in the path.
func newRewriteList(changed bool) rewriteList {

	if !changed {
		return nil
	}

	return rewriteList{""}
}

// prefix prepends a path segment (a property name or array index) to every
// path in the list, and returns the list for chaining.
func (list rewriteList) prefix(segment string) rewriteList {

	for index, path := range list {
		if path == "" {
			list[index] = segment
		} else {
			list[index] = segment + "." + path
		}
	}

	return list
}

// paths returns the list as a plain slice that is never nil
func (list rewriteList) paths() []string {
	return append([]string{}, list...)
}

// details names every rewritten path as one derp error detail
func (list rewriteList) details() string {
	return strings.Join(list, ", ")
}
