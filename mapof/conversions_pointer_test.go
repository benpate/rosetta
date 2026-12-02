package mapof

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestMapOfAny_PointersToTypedMaps proves that a pointer to each typed map converts exactly as
// the map itself does.
func TestMapOfAny_PointersToTypedMaps(t *testing.T) {

	inputs := map[string]struct {
		pointer  any
		expected Any
	}{
		"*Bool":   {&Bool{"a": true}, Any{"a": true}},
		"*Float":  {&Float{"a": 1.5}, Any{"a": 1.5}},
		"*Int":    {&Int{"a": 1}, Any{"a": 1}},
		"*Int64":  {&Int64{"a": int64(1)}, Any{"a": int64(1)}},
		"*String": {&String{"a": "b"}, Any{"a": "b"}},
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {

			result, ok := MapOfAny(input.pointer)
			require.True(t, ok)
			require.Equal(t, input.expected, result)

			target := NewAny()
			require.NoError(t, target.SetValue(input.pointer))
			require.Equal(t, input.expected, target)
		})
	}

	// A nil pointer to a typed map is refused, not dereferenced
	result, ok := MapOfAny((*String)(nil))
	require.False(t, ok)
	require.Nil(t, result)
}
