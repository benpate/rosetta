package deep

import (
	"testing"

	"github.com/benpate/derp"
	"github.com/stretchr/testify/require"
)

// testForgetfulBox is a Cloner and Remover that passes its Counter on without calling Next
type testForgetfulBox struct {
	Child any
}

// DeepClone passes the Counter it was handed, unchanged, which CloneWith refuses
func (box testForgetfulBox) DeepClone(counter Counter) (any, error) {
	return CloneWith(box.Child, counter)
}

// DeepRemove passes the Counter it was handed, unchanged, which RemoveWith refuses
func (box testForgetfulBox) DeepRemove(counter Counter, match Matcher) error {
	return RemoveWith(box.Child, counter, match)
}

// testRestartingBox is a Cloner and Remover that passes on a Counter it made itself
type testRestartingBox struct {
	Child any
}

// DeepClone passes a zero Counter, which CloneWith refuses
func (box testRestartingBox) DeepClone(Counter) (any, error) {
	return CloneWith(box.Child, Counter{})
}

// DeepRemove passes a zero Counter, which RemoveWith refuses
func (box testRestartingBox) DeepRemove(_ Counter, match Matcher) error {
	return RemoveWith(box.Child, Counter{}, match)
}

// TestCounter pins how a Counter moves through a walk
func TestCounter(t *testing.T) {

	t.Run("the zero value is already done", func(t *testing.T) {
		require.True(t, Counter{}.Done())
		require.True(t, Counter{}.Next().Done())
	})

	t.Run("a new walk starts at the top and allows maxDepth levels below it", func(t *testing.T) {

		counter := newCounter()
		require.Equal(t, 0, counter.depth)
		require.False(t, counter.Done())

		for range maxDepth {
			counter = counter.Next()
		}

		require.Equal(t, maxDepth, counter.depth)
		require.False(t, counter.Done())
		require.True(t, counter.Next().Done())
	})

	t.Run("Next leaves the original unchanged, so siblings share a depth", func(t *testing.T) {

		counter := newCounter()
		first := counter.Next()
		second := counter.Next()

		require.Equal(t, 0, counter.depth)
		require.Equal(t, first, second)
	})

	t.Run("Next clears the mark that deep puts on a handed Counter", func(t *testing.T) {

		handed := newCounter().issue()
		require.True(t, handed.issued)
		require.False(t, handed.Next().issued)
		require.NoError(t, handed.Next().validate("test"))
	})
}

// TestCounter_Misuse proves that a Cloner or Remover that passes its Counter on incorrectly
// gets an error on its first call, and never a stack overflow
func TestCounter_Misuse(t *testing.T) {

	t.Run("CloneWith refuses a Counter passed on without Next", func(t *testing.T) {

		result, err := Clone[any](testForgetfulBox{Child: map[string]any{"a": 1}})

		require.Error(t, err)
		require.True(t, derp.IsInternal(err))
		require.Contains(t, errorText(t, err), "Call Next()")
		require.Nil(t, result)
	})

	t.Run("a cycle through a forgetful Cloner ends in an error", func(t *testing.T) {

		box := map[string]any{}
		box["self"] = testForgetfulBox{Child: box}

		_, err := Clone(box)
		require.Error(t, err)
	})

	t.Run("CloneWith refuses a Counter that did not come from deep", func(t *testing.T) {

		_, err := Clone[any](testRestartingBox{Child: "a"})
		require.Error(t, err)
		require.Contains(t, errorText(t, err), "the one deep handed to the hook")

		_, err = CloneWith("a", Counter{})
		require.Error(t, err)
	})

	t.Run("RemoveWith refuses a Counter passed on without Next", func(t *testing.T) {

		value := map[string]any{"box": testForgetfulBox{Child: map[string]any{"bcc": 1}}}

		err := Remove(value, "bcc")
		require.Error(t, err)
		require.True(t, derp.IsInternal(err))
		require.Contains(t, errorText(t, err), "Call Next()")
	})

	t.Run("RemoveWith refuses a Counter that did not come from deep", func(t *testing.T) {

		err := Remove(testRestartingBox{Child: map[string]any{"bcc": 1}}, "bcc")
		require.Error(t, err)

		require.Error(t, RemoveWith(map[string]any{}, Counter{}, Named("bcc")))
	})
}
