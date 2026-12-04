package format

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmail(t *testing.T) {

	// Validate a "valid" email address
	{
		result, err := Email("")("sara@sky.net")
		require.Nil(t, err)
		require.Equal(t, "sara@sky.net", result)
	}

	// Allow empty strings
	{
		result, err := Email("")("")
		require.Nil(t, err)
		require.Equal(t, "", result)
	}

	// Validate something else
	{
		result, err := Email("")("this is not an email address")
		require.NotNil(t, err)
		require.Equal(t, "", result)
	}
}

// TestEmail_ReturnsTheBareAddress proves that a display name, angle brackets, a comment, and
// surrounding spaces are dropped, so only a bare user@host is ever stored.
func TestEmail_ReturnsTheBareAddress(t *testing.T) {

	for _, value := range []string{
		"bg@example.com",
		"Barry Gibbs <bg@example.com>",
		"\"Barry\" <bg@example.com>",
		"<bg@example.com>",
		"bg@example.com (Barry)",
		" bg@example.com ",
	} {
		result, err := Email("")(value)
		require.NoError(t, err, value)
		require.Equal(t, "bg@example.com", result, value)
	}
}

// TestEmail_RefusesAQuotedLocalPart proves that an address whose bare form would not pass this
// format a second time is refused, where it would otherwise be stored and then fail validation.
func TestEmail_RefusesAQuotedLocalPart(t *testing.T) {

	for _, value := range []string{
		`"barry gibbs"@example.com`,
		`"bg@example.com"@example.com`,
		`Barry <"<bg@example.com>"@example.com>`,
	} {
		result, err := Email("")(value)
		require.Error(t, err, value)
		require.Equal(t, "", result, value)
	}
}

// FuzzEmail proves that whatever this format accepts, it accepts again unchanged.
func FuzzEmail(f *testing.F) {

	f.Add("bg@example.com")
	f.Add("Barry Gibbs <bg@example.com>")
	f.Add(`"barry gibbs"@example.com`)
	f.Add(" bg@example.com (Barry)")

	f.Fuzz(func(t *testing.T, value string) {

		result, err := Email("")(value)

		if err != nil {
			return
		}

		again, err := Email("")(result)
		require.NoError(t, err, "accepted once, refused the second time")
		require.Equal(t, result, again)
	})
}
