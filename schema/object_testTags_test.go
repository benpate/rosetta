package schema

import "github.com/benpate/rosetta/sliceof"

// testTags is a struct whose GetPointer returns the address of its list, as Emissary's models do
type testTags struct{ Tags sliceof.Any }

// GetPointer returns the address of the Tags list
func (r *testTags) GetPointer(name string) (any, bool) {
	if name == "tags" {
		return &r.Tags, true
	}
	return nil, false
}
