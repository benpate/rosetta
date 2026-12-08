package sliceof

import (
	"testing"

	"github.com/benpate/rosetta/compare"
	"github.com/stretchr/testify/require"
)

// TestCompareContains confirms that compare.Contains searches every list of scalar values,
// which it finds through each type's ContainsInterface method
func TestCompareContains(t *testing.T) {

	cases := map[string]struct {
		list    any
		present any
		absent  any
	}{
		"Any":    {NewAny(1, "two", 3.5), "two", "nine"},
		"String": {NewString("a", "b"), "b", "z"},
		"Int":    {NewInt(1, 2, 3), 2, 9},
		"Float":  {NewFloat(1.5, 2.5), 2.5, 9.5},
	}

	for name, c := range cases {
		require.Implements(t, (*compare.ContainsInterfacer)(nil), c.list, name)
		require.True(t, compare.Contains(c.list, c.present), name)
		require.False(t, compare.Contains(c.list, c.absent), name)
	}

	// A number written as text is converted before it is compared
	require.True(t, compare.Contains(NewFloat(1.5, 2.5), "2.5"))
	require.True(t, compare.NotContains(NewFloat(1.5, 2.5), "two"))
}
