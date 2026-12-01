package format

import (
	"net/http"
	"strings"
	"testing"

	"github.com/benpate/derp"
	"github.com/stretchr/testify/require"
)

// TestFormats_RefusalIsValidationError confirms that every format refuses bad input with a 422,
// because a malformed value is the client's fault and must not be logged as a server error.
func TestFormats_RefusalIsValidationError(t *testing.T) {

	refuse := func(name string, format StringFormat, value string) {
		_, err := format(value)
		require.NotNil(t, err, name)
		require.Equal(t, http.StatusUnprocessableEntity, derp.ErrorCode(err), name)
	}

	refuse("color", Color(""), "not-a-color")
	refuse("email", Email(""), "not an email")
	refuse("hostname", Hostname(""), "bad host!")
	refuse("ipv4", IPv4(""), "999.1.1.1")
	refuse("ipv6", IPv6(""), "not-an-address")
	refuse("objectId", ObjectID(""), "not-an-id")
	refuse("uri", URI(""), "://missing-scheme")
	refuse("uri too long", URI(""), "https://example.com/"+strings.Repeat("a", 100_000))
	refuse("url", URL(""), "://missing-scheme")
	refuse("url too long", URL(""), "https://example.com/"+strings.Repeat("a", 100_000))
	refuse("url relative", URL(""), "/relative/path")
	refuse("url scheme", URL(""), "ftp://example.com/file")
	refuse("url no host", URL(""), "https:///path")
	refuse("username", Username(""), "has-dash")
	refuse("webfinger no @", WebFinger(""), "user@example.com")
	refuse("webfinger unparsable", WebFinger(""), "@not a handle")
	refuse("webfinger display name", WebFinger(""), "@Barry Gibbs <bg@example.com>")
}
