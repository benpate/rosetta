package schema

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// TestValidateString_FormatNeverExceedsMaxLength pins that a format which lengthens text cannot
// leave a value longer than MaxLength, or one that a second validation would change
func TestValidateString_FormatNeverExceedsMaxLength(t *testing.T) {

	inputs := []string{
		"abc&def",
		"&&&&&&&&&&&&",
		"a&b&c&d&e&f&g",
		"abcde&",
		"<b>bold</b> & more",
		"áé&íóú&ñ",
		strings.Repeat("&", 5000),
	}

	for _, maxLength := range []int{1, 2, 5, 6, 7, 10, 64} {

		element := String{Format: "html", MaxLength: maxLength}

		for _, input := range inputs {

			result, _, err := validate_String(element, input)
			require.NoError(t, err)
			require.LessOrEqual(t, utf8.RuneCountInString(result), maxLength, "input %q, max %d, result %q", input, maxLength, result)
			require.True(t, utf8.ValidString(result))

			// The stored value passes a second validation unchanged
			again, changed, err := validate_String(element, result)
			require.NoError(t, err)
			require.False(t, changed, "input %q, max %d: %q became %q", input, maxLength, result, again)
		}
	}

	// A cut entity is dropped whole, never left as a fragment
	result, _, err := validate_String(String{Format: "html", MaxLength: 6}, "abc&def")
	require.NoError(t, err)
	require.Equal(t, "abc", result)
}
