package html

import (
	"net/url"
	"regexp"

	"github.com/microcosm-cc/bluemonday"
)

// minimalHTMLPolicy is the allow-list that Minimal applies.
var minimalHTMLPolicy *bluemonday.Policy

// init builds the policy that Minimal applies. html/README.md explains each rule.
func init() {

	minimalHTMLPolicy = bluemonday.NewPolicy()

	// Allow text formatting, lists, and figures
	minimalHTMLPolicy.AllowElements(
		"p", "br", "hr", "div", "span", "pre", "blockquote",
		"h1", "h2", "h3", "h4", "h5", "h6",
		"b", "strong", "i", "em", "u", "s", "del", "code", "sub", "sup",
		"ruby", "rt", "rp",
		"ul", "ol", "li",
		"figure", "figcaption",
	)

	// RULE: No id, class, style, title, or dir on any element. An id could capture one of the
	// page's own htmx targets, and class and style would let a post restyle the page.
	minimalHTMLPolicy.AllowAttrs("lang").Matching(regexp.MustCompile(`^[a-zA-Z]{2,8}(-[a-zA-Z0-9]{1,8})*$`)).Globally()
	minimalHTMLPolicy.AllowAttrs("start").Matching(bluemonday.Integer).OnElements("ol")
	minimalHTMLPolicy.AllowAttrs("value").Matching(bluemonday.Integer).OnElements("li")

	// Allow links and images, which are removed when their address is refused
	minimalHTMLPolicy.AllowAttrs("href").OnElements("a")
	minimalHTMLPolicy.AllowAttrs("src").Matching(regexp.MustCompile(`(?i)^https?:`)).OnElements("img")
	minimalHTMLPolicy.AllowAttrs("alt").OnElements("img")
	minimalHTMLPolicy.AllowAttrs("width", "height").Matching(bluemonday.NumberOrPercent).OnElements("img")

	// RULE: Only absolute web and mail addresses survive. A relative link in a remote post
	// resolves against the reader's server, never the author's, and so does "https:/path".
	minimalHTMLPolicy.RequireParseableURLs(true)
	minimalHTMLPolicy.AllowRelativeURLs(false)
	minimalHTMLPolicy.AllowURLSchemeWithCustomPolicy("http", hasHostname)
	minimalHTMLPolicy.AllowURLSchemeWithCustomPolicy("https", hasHostname)
	minimalHTMLPolicy.AllowURLSchemes("mailto")
	minimalHTMLPolicy.RequireNoFollowOnLinks(true)
	minimalHTMLPolicy.RequireNoReferrerOnLinks(true)

	// Keep words apart where a table cell or other refused element is removed
	minimalHTMLPolicy.AddSpaceWhenStrippingTag(true)
}

// Minimal sanitizes untrusted HTML down to text formatting, lists, links, and images, with no
// id, class, or style attributes. html/README.md lists everything it keeps.
func Minimal(text string) string {
	return minimalHTMLPolicy.Sanitize(text)
}

// hasHostname returns TRUE if the address names a host, as every absolute web address must
func hasHostname(address *url.URL) bool {
	return address.Hostname() != ""
}
