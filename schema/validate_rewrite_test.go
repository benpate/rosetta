package schema

import (
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestValidate_RewriteIsAnError proves that Validate accepts a value that conforms as given, refuses
// one that a limit would rewrite, and leaves it to Normalize to report the rewritten path.
func TestValidate_RewriteIsAnError(t *testing.T) {

	s := New(Object{Properties: ElementMap{"name": String{MaxLength: 5}}})

	// A value that conforms as given validates without error, and is left alone
	clean := mapof.Any{"name": "short"}
	require.NoError(t, Validate(s, &clean))
	require.Equal(t, "short", clean["name"])

	// A value that had to be cut is refused.  Validate writes the cut value through as it
	// checks (see AGENTS.md), so the caller's record is changed even though it was refused.
	long := mapof.Any{"name": "too long for the schema"}
	require.Error(t, Validate(s, &long))
	require.Equal(t, "too l", long["name"])

	// The Schema method gives the same answer
	long = mapof.Any{"name": "too long for the schema"}
	require.Error(t, s.Validate(&long))

	// Normalize is the call that reports which paths were rewritten
	long = mapof.Any{"name": "too long for the schema"}
	rewrites, err := s.Normalize(&long)
	require.NoError(t, err)
	require.Equal(t, []string{"name"}, rewrites)
	require.Equal(t, "too l", long["name"])
}
