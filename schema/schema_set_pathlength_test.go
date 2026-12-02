package schema

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestSet_LongPathIsNeverRepeated pins that a path longer than maxPathLength is refused, and that
// no error from Set, SetAll, or SetURLValues carries it
func TestSet_LongPathIsNeverRepeated(t *testing.T) {

	s := New(Object{Properties: ElementMap{"name": String{}}})

	marker := "CLIENT-CHOSEN-PATH"
	longPath := marker + strings.Repeat("x", 1<<20)

	requireRefused := func(t *testing.T, err error) {
		t.Helper()
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err))
		require.Equal(t, "Field path is too long", derp.RootMessage(err))

		// Every form a reporter stores: the message chain and the details
		stored := fmt.Sprintf("%v %+v %#v", err, err, err)
		require.NotContains(t, stored, marker)
		require.Less(t, len(stored), 4096)
	}

	value := mapof.NewAny()

	requireRefused(t, s.Set(&value, longPath, "x"))
	requireRefused(t, s.SetAll(&value, mapof.Any{longPath: "x"}))
	requireRefused(t, s.SetURLValues(&value, url.Values{longPath: []string{"x"}}))
	require.Empty(t, value)

	// A path of ordinary length is still named, because a form shows the message to its user
	err := s.Set(&value, "missing", "x")
	require.Equal(t, "Unknown field: missing", derp.RootMessage(err))

	// The longest path that is accepted is still repeated, and no longer
	edgePath := strings.Repeat("x", maxPathLength)
	err = s.SetAll(&value, mapof.Any{edgePath: "x"})
	require.Equal(t, "Unknown field: "+edgePath, derp.RootMessage(err))
}

// TestPathDetail pins the detail that stands in for a path
func TestPathDetail(t *testing.T) {
	require.Equal(t, "name.first", pathDetail("name.first"))
	require.Equal(t, "path of 1025 bytes", pathDetail(strings.Repeat("x", maxPathLength+1)))
}
