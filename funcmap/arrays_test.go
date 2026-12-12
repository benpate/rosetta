package funcmap

import (
	"bytes"
	"testing"
	"text/template"

	"github.com/stretchr/testify/require"
)

func TestArraysFuncs(t *testing.T) {

	f := All()

	array := f["array"].(func(...any) []any)
	require.Equal(t, []any{1, "two", 3.0}, array(1, "two", 3.0))

	seq := f["seq"].(func(int) []int)
	require.Equal(t, []int{0, 1, 2, 3}, seq(4))
	require.Equal(t, []int{}, seq(0))

	first := f["first"].(func(...any) any)
	require.Equal(t, "found", first("", 0, "found", "other"))
	require.Nil(t, first("", 0, false))

	in := f["in"].(func(any, ...any) bool)
	require.True(t, in("b", "a", "b", "c"))
	require.False(t, in("z", "a", "b", "c"))
}

// TestSeq_NegativeCount proves that a negative count yields an empty sequence, where it used to
// panic and abort the render.
func TestSeq_NegativeCount(t *testing.T) {

	seq := All()["seq"].(func(int) []int)

	require.NotPanics(t, func() {
		require.Equal(t, []int{}, seq(-1))
	})
}

// TestSeq_HugeCount proves that a count too large to allocate yields maxSequence integers
func TestSeq_HugeCount(t *testing.T) {

	seq := All()["seq"].(func(int) []int)

	require.NotPanics(t, func() {
		result := seq(1 << 62)
		require.Len(t, result, maxSequence)
		require.Equal(t, maxSequence-1, result[maxSequence-1])
	})
}

// TestIn_NumbersOfDifferentTypes proves that a number matches a number of another type, as an
// int64 field must match the int that a template constant becomes.
func TestIn_NumbersOfDifferentTypes(t *testing.T) {

	in := All()["in"].(func(any, ...any) bool)

	require.True(t, in(int64(2), 1, 2, 3))
	require.True(t, in(2, int64(2)))
	require.True(t, in(uint8(2), 2.0))
	require.False(t, in(int64(4), 1, 2, 3))

	// The same comparison, made the way a template makes it
	var buffer bytes.Buffer
	tmpl := template.Must(template.New("test").Funcs(All()).Parse(`{{in .Count 1 2 3}}`))
	require.Nil(t, tmpl.Execute(&buffer, map[string]any{"Count": int64(2)}))
	require.Equal(t, "true", buffer.String())
}

// TestIn_NeverPanics proves that values that cannot be compared with == are still compared,
// where they used to panic and abort the render.
func TestIn_NeverPanics(t *testing.T) {

	in := All()["in"].(func(any, ...any) bool)

	require.NotPanics(t, func() {
		require.True(t, in([]string{"a"}, []string{"b"}, []string{"a"}))
		require.False(t, in([]string{"a"}, []string{"b"}))
		require.True(t, in(map[string]any{"a": 1}, map[string]any{"a": 1}))
		require.False(t, in(inTestItem{Tags: []string{"a"}}, inTestItem{Tags: []string{"b"}}))
		require.True(t, in(inTestItem{Name: "a"}, inTestItem{Name: "a"}))
	})
}

// TestIn_OnlyNumbersMatchAcrossTypes pins the answers that == already gave, so that matching
// numbers by value does not also start matching unrelated types.
func TestIn_OnlyNumbersMatchAcrossTypes(t *testing.T) {

	in := All()["in"].(func(any, ...any) bool)

	// Unchanged matches
	require.True(t, in(nil, nil))
	require.True(t, in(inTestName("a"), inTestName("a")))
	require.True(t, in(inTestPoint{X: 1}, inTestPoint{X: 1}))

	// Unchanged misses
	require.False(t, in("2", 2))
	require.False(t, in(2, "2"))
	require.False(t, in(false, ""))
	require.False(t, in(false, nil))
	require.False(t, in(true, 1))
	require.False(t, in(nil, 0))
	require.False(t, in(inTestName("a"), "a"))
}

// inTestName is a named string type
type inTestName string

// inTestPoint is a struct that == can compare
type inTestPoint struct {
	X int
}

// inTestItem is a struct that == cannot compare, because it holds a slice
type inTestItem struct {
	Name string
	Tags []string
}
