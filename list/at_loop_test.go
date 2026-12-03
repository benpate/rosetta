package list

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAt_LongList proves that an index that is negative, or past the end, returns "" on a list
// long enough that recursing once per item overflowed the stack.
func TestAt_LongList(t *testing.T) {

	const count = 16_000_000
	long := strings.Repeat(",", count)

	require.Equal(t, "", At(long, ',', -1))
	require.Equal(t, "", At(long, ',', count+5))
	require.Equal(t, "", At(long, ',', count))

	// The last item is still reachable
	require.Equal(t, "z", At(long+"z", ',', count))
}

// TestAt_Edges pins the answers at the edges of a short list.
func TestAt_Edges(t *testing.T) {

	tests := []struct {
		list     string
		index    int
		expected string
	}{
		{"a,b,c", 0, "a"},
		{"a,b,c", 1, "b"},
		{"a,b,c", 2, "c"},
		{"a,b,c", 3, ""},
		{"a,b,c", -1, ""},
		{"a,b,c", -100, ""},
		{"a,", 1, ""},
		{"a,,c", 1, ""},
		{"a,,c", 2, "c"},
		{",b", 0, ""},
		{",b", 1, "b"},
		{"a", 0, "a"},
		{"a", 1, ""},
		{"", 0, ""},
		{"", 1, ""},
	}

	for _, test := range tests {
		require.Equal(t, test.expected, At(test.list, ',', test.index), "%q at %d", test.list, test.index)
	}
}
