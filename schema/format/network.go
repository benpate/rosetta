package format

import (
	"net/netip"
	"net/url"
	"regexp"
	"slices"

	"github.com/benpate/derp"
)

// hostnamePattern matches a valid RFC-1123 hostname: dot-separated labels of letters,
// digits, and hyphens, where no label begins or ends with a hyphen.
var hostnamePattern = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*$`)

// maxURILength is the longest URI/URL (in bytes) that the URI and URL formats accept.
const maxURILength = 2048

// IPv4 returns a StringFormat that validates a value as an IPv4 address.
func IPv4(arg string) StringFormat {

	return func(value string) (string, error) {

		// Allow empty values
		if value == "" {
			return "", nil
		}

		// A valid IPv4 address is written in dotted form.  An IPv4-mapped IPv6 literal is not one.
		if parsed, err := netip.ParseAddr(value); (err == nil) && parsed.Is4() {
			return value, nil
		}

		return "", derp.Validation("Value is not a valid IPv4 address")
	}
}

// IPv6 returns a StringFormat that validates a value as an IPv6 address.
func IPv6(arg string) StringFormat {

	return func(value string) (string, error) {

		// Allow empty values
		if value == "" {
			return "", nil
		}

		// A valid IPv6 address is written in IPv6 form, IPv4-mapped literals included, with no
		// zone (which names an interface on one machine)
		if parsed, err := netip.ParseAddr(value); (err == nil) && parsed.Is6() && (parsed.Zone() == "") {
			return value, nil
		}

		return "", derp.Validation("Value is not a valid IPv6 address")
	}
}

// Hostname returns a StringFormat that validates a value as an RFC-1123 hostname.
func Hostname(arg string) StringFormat {

	return func(value string) (string, error) {

		// Allow empty values
		if value == "" {
			return "", nil
		}

		// A hostname is limited to 253 characters and must match the label grammar.
		if len(value) <= 253 && hostnamePattern.MatchString(value) {
			return value, nil
		}

		return "", derp.Validation("Value is not a valid hostname")
	}
}

// URI returns a StringFormat that validates a value as an absolute URI.
func URI(arg string) StringFormat {

	return func(value string) (string, error) {

		// Allow empty values
		if value == "" {
			return "", nil
		}

		if len(value) > maxURILength {
			return "", derp.Validation("Value is too long to be a valid URI")
		}

		// A valid URI must parse AND carry a scheme; ParseRequestURI alone accepts absolute paths
		// like "/foo", so we also require parsed.Scheme to reject relative references.
		if parsed, err := url.ParseRequestURI(value); err != nil || parsed.Scheme == "" {
			return "", derp.Validation("Value is not a valid URI")
		}

		return value, nil
	}
}

// URL returns a StringFormat that validates a value as an absolute URL — one that
// parses with both a scheme and a host. This is stricter than URI, which also accepts
// opaque values like "mailto:" addresses and "urn:" references that have no host.
func URL(arg string) StringFormat {

	validSchemes := []string{"http", "https"}

	return func(value string) (string, error) {

		// Allow empty values
		if value == "" {
			return "", nil
		}

		if len(value) > maxURILength {
			return "", derp.Validation("Value is too long to be a valid URL")
		}

		parsed, err := url.Parse(value)

		if err != nil {
			return "", derp.Validation("Value is not a valid URL")
		}

		// url.Parse alone accepts relative references like "/foo", so the value must
		// also be absolute (carry a scheme).
		if !parsed.IsAbs() {
			return "", derp.Validation("Value must be an absolute URL (with a scheme and domain)")
		}

		// Only allow valid protocol schemes. This rejects opaque URIs like "javascript:"
		if !slices.Contains(validSchemes, parsed.Scheme) {
			return "", derp.Validation("Value must have a valid protocol scheme (http or https only)")
		}

		// IsAbs only checks the scheme, so a host is required separately. This rejects
		// opaque URIs like "mailto:user@example.com" and "javascript:alert(1)".
		if parsed.Host == "" {
			return "", derp.Validation("Value must be an absolute URL (with a scheme and domain)")
		}

		return value, nil
	}
}
