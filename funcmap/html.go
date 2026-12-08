package funcmap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"net/url"
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/html"
	"github.com/benpate/rosetta/internal/describe"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

// addHTMLFuncs registers the HTML, Markdown, and URL helpers in the template funcmap.
func addHTMLFuncs(target map[string]any) {

	// addQueryParams appends query parameters to a URL, ahead of any fragment
	target["addQueryParams"] = func(extraParams string, url string) string {

		// RULE: A query string ends at the fragment, so the fragment is set aside and put back
		url, fragment, hasFragment := strings.Cut(url, "#")

		if hasFragment {
			fragment = "#" + fragment
		}

		// A URL that already ends its query with a separator needs no other
		if strings.HasSuffix(url, "?") || strings.HasSuffix(url, "&") {
			return url + extraParams + fragment
		}

		if strings.Contains(url, "?") {
			return url + "&" + extraParams + fragment
		}

		return url + "?" + extraParams + fragment
	}

	// attr marks a string as a trusted HTML attribute, which html/template emits
	// with NO escaping inside a tag (inside an attribute value it still escapes it).
	// To keep that safe by construction it first confirms the value cannot break out
	// of the attribute or inject a new one: any value containing a quote, angle
	// bracket, `=`, `&`, backtick, or whitespace is rejected and returns empty.
	// Legitimate attribute values (class/id tokens, data values, ARIA states) pass.
	target["attr"] = func(value string) template.HTMLAttr {
		return safeAttr(value)
	}

	// css marks a string as trusted CSS, so html/template emits it with NO
	// escaping. It is UNSAFE by construction: only pass owner- or admin-scoped
	// values (e.g. a profile's custom stylesheet). Never pass remote, federated,
	// or query-string data — use `cssValue` for a single computed property value.
	target["css"] = func(value string) template.CSS {
		return template.CSS(value) // #nosec G203 -- deliberate trust cast, documented above: owner/admin-scoped values only, never remote or federated data
	}

	// cssValue marks a single CSS property value as trusted, but ONLY after
	// confirming it contains no context-breakout characters. It is the safe
	// choice when the value is computed from data (colors, sizes, gradients)
	// rather than authored by the owner. Anything containing a character outside
	// the conservative property-value allowlist is rejected and returns empty,
	// so a crafted value cannot escape the `style` attribute or the property it
	// sits in. The allowlist covers identifiers, numbers, colors (#rrggbb),
	// units (%), functions (rgba(), linear-gradient()), and their separators.
	target["cssValue"] = func(value string) template.CSS {
		return safeCSSValue(value)
	}

	// highlight escapes text, and wraps each occurrence of search in <b class="highlight">
	target["highlight"] = func(text string, search string) template.HTML {

		// Both arguments are untrusted (display names, query params), so every piece is
		// HTML-escaped and the only live markup in the result is the <b> wrapper added here.
		if search == "" {
			return template.HTML(template.HTMLEscapeString(text)) // #nosec G203 -- text is HTML-escaped; no live markup remains
		}

		// RULE: Match on the raw text, then escape each piece. Matching on escaped text finds
		// the search term inside an entity, such as "amp" inside "&amp;".
		pieces := strings.Split(text, search)

		for index := range pieces {
			pieces[index] = template.HTMLEscapeString(pieces[index])
		}

		wrapper := `<b class="highlight">` + template.HTMLEscapeString(search) + "</b>"
		return template.HTML(strings.Join(pieces, wrapper)) // #nosec G203 -- every piece and the search term are HTML-escaped above; the only live markup is the <b> wrapper
	}

	target["domainOnly"] = func(value string) string {
		result := strings.TrimPrefix(value, "http://")
		result = strings.TrimPrefix(result, "https://")
		result, _, _ = strings.Cut(result, "/")
		return result
	}

	target["hasImage"] = func(value string) bool {
		if strings.Contains(value, "<img") {
			return true
		}

		if strings.Contains(value, "<picture") {
			return true
		}

		return false
	}

	// html marks a string as trusted HTML, so html/template emits it with NO
	// escaping. It is UNSAFE by construction: only pass content that has already
	// been sanitized (or is owner-authored). Call sites are audited in Emissary.
	target["html"] = func(value string) template.HTML {
		return template.HTML(value) // #nosec G203 -- deliberate trust cast, documented above; call sites audited
	}

	// htmlMinimal reduces the value to a minimal allowlisted tag set before
	// marking it as trusted, so arbitrary markup cannot survive the cast.
	target["htmlMinimal"] = func(value string) template.HTML {
		return template.HTML(html.Minimal(value)) // #nosec G203 -- html.Minimal sanitizes to a minimal tag allowlist first
	}

	target["js"] = func(value string) string {
		return template.JSEscapeString(value)
	}

	target["json"] = func(value any) string {
		result, err := json.Marshal(value)

		if err != nil {
			derp.Report(derp.Internal("tools.templates.functions.json", "Error marshaling JSON", describe.JSON(err)))
		}

		return string(result)
	}

	target["jsonIndent"] = func(value any) string {
		result, err := json.MarshalIndent(value, "", "    ")
		if err != nil {
			derp.Report(derp.Internal("tools.templates.functions.jsonIndent", "Error marshaling JSON with indentation", describe.JSON(err)))
		}
		return string(result)
	}

	target["markdown"] = func(value any) template.HTML {

		valueBytes := convert.Bytes(value)

		// https://github.com/yuin/goldmark#built-in-extensions
		var buffer bytes.Buffer

		md := goldmark.New(
			goldmark.WithExtensions(
				extension.Table,
				extension.Linkify,
				extension.Typographer,
				extension.DefinitionList,
			),
			goldmark.WithRendererOptions(),
		)

		if err := md.Convert(valueBytes, &buffer); err != nil {
			derp.Report(derp.Internal("tools.templates.functions.markdown", "Error converting Markdown to HTML", fmt.Sprintf("%T", err)))
		}

		return template.HTML(buffer.String()) // #nosec G203 -- goldmark output; raw HTML in the source is omitted by default (no html.WithUnsafe)
	}

	target["queryEscape"] = func(value string) string {
		return url.QueryEscape(value)
	}

	// safeURL returns a URL only if it is safe to use as a navigation target
	// (href, redirect, or a data attribute read back by script); otherwise it
	// returns empty. It permits same-site relative paths and absolute http(s)
	// URLs, and rejects dangerous schemes (javascript:, data:, …), scheme-relative
	// hosts, and unparseable values. The result is a plain string, so html/template
	// still applies its own contextual escaping on top.
	target["safeURL"] = safeURL

	// summary returns a short excerpt with no tags, already escaped, so a template may cast it with html
	target["summary"] = html.Summary

	target["stripProtocol"] = func(value string) string {
		if after, found := strings.CutPrefix(value, "http://"); found {
			return after
		}
		if after, found := strings.CutPrefix(value, "https://"); found {
			return after
		}
		return value
	}

	target["textOnly"] = html.RemoveTags

	// text escapes plain text and converts line breaks to markup, so the only
	// live HTML in the result is what html.FromText itself generates.
	target["text"] = func(value string) template.HTML {
		return template.HTML(html.FromText(value)) // #nosec G203 -- html.FromText escapes the input; only its own <br> markup is live
	}

	// select is used to select <option> values in a <select> box.
	// This survives the aggressive "lowercase-ification" that
	// the minifier performs on HTML templates.
	target["select"] = func(matchValue string, value string) template.HTMLAttr {
		if strings.EqualFold(matchValue, value) {
			return "selected"
		}
		return ""
	}

}

// safeURL returns value unchanged if it is safe to use as a navigation target,
// or empty otherwise. It is the guard for URLs built from remote-influenced data
// (federated object IDs, actor URLs) that flow into an href, a redirect, or a
// data attribute that script later navigates to. Two shapes are permitted:
//
//   - A same-site relative path (empty scheme AND empty host), e.g. "/stream/123".
//     A scheme-relative "//host/path" is rejected: it has an empty scheme but a
//     non-empty host, so a browser treats it as an off-site absolute URL.
//   - An absolute http:// or https:// URL. Off-site http(s) targets are allowed;
//     only the scheme is bounded, which is what blocks javascript:, data:, urn:,
//     and similar dangerous or non-navigational schemes.
//
// A value that cannot be parsed returns empty (fail closed), which also rejects
// the leading-whitespace "\tjavascript:" trick that url.Parse errors on but a
// browser would strip and execute.
func safeURL(value string) string {

	// RULE: No backslashes. A browser reads one as a slash, so "/\host" is the off-site
	// "//host", while url.Parse sees a harmless relative path.
	if strings.Contains(value, `\`) {
		return ""
	}

	// RULE: No outer spaces or control characters. A browser strips them before it reads the
	// URL, so " //host" is the off-site "//host", while url.Parse sees a relative path.
	if strings.TrimFunc(value, isURLPadding) != value {
		return ""
	}

	// RULE: No leading "//". url.Parse finds no host in "///host", and a browser does.
	if strings.HasPrefix(value, "//") {
		return ""
	}

	parsed, err := url.Parse(value)

	if err != nil {
		return ""
	}

	// Absolute URLs are allowed only with an http(s) scheme.
	if parsed.Scheme != "" {

		if parsed.Scheme == "http" || parsed.Scheme == "https" {
			return value
		}

		return ""
	}

	// A schemeless value is safe only if it is a true relative path, i.e. it has
	// no host either (this rejects scheme-relative "//host/path").
	if parsed.Host != "" {
		return ""
	}

	return value
}

// isURLPadding reports whether a browser strips this rune from either end of a URL: a space
// or a C0 control character
func isURLPadding(r rune) bool {
	return r <= ' '
}

// safeAttr validates an HTML attribute value and returns it as a trusted
// template.HTMLAttr only if it cannot break out of the attribute or inject a new
// one; otherwise it returns empty. Because template.HTMLAttr is emitted inside a tag
// without escaping, any value carrying a quote, angle bracket, `=`, `&`, backtick, or
// whitespace — the characters needed to close the attribute, open a tag, or start
// an adjacent attribute like `onmouseover=` — is rejected wholesale.
func safeAttr(value string) template.HTMLAttr {

	if strings.IndexFunc(value, isUnsafeAttrRune) >= 0 {
		return template.HTMLAttr("")
	}

	return template.HTMLAttr(value) // #nosec G203 -- guarded above: any attribute-breakout character rejects the whole value
}

// isUnsafeAttrRune reports whether a rune must not appear in a raw (unescaped)
// HTML attribute value. It rejects the attribute-breakout characters directly,
// plus the space and every ASCII control rune (which could split the value into an
// additional attribute). Everything else — the characters that make up class and
// id tokens, data values, and ARIA states — is permitted.
func isUnsafeAttrRune(r rune) bool {

	switch r {

	case '"', '\'', '`', '<', '>', '=', '&':
		return true
	}

	return r <= ' ' || r == 0x7f
}

// safeCSSValue validates a single CSS property value and returns it as trusted
// CSS only if it cannot break out of the value, the property, or the enclosing
// `style` attribute; otherwise it returns empty. Callers use it for values
// computed from data (colors, sizes, gradients) rather than authored by a
// trusted owner. Validation is two-stage: a conservative character allowlist,
// then a name check for the two dangerous functions (`expression`, `url`) whose
// spellings happen to fall entirely within that allowlist.
func safeCSSValue(value string) template.CSS {

	if strings.IndexFunc(value, isUnsafeCSSValueRune) >= 0 {
		return template.CSS("")
	}

	// The charset allowlist admits `()`, so it cannot block the two dangerous
	// CSS functions spelled with allowlisted characters: `expression(...)`
	// (legacy-IE script execution) and `url(...)` (can load remote or
	// `javascript:` resources). Reject them by name.
	if lower := strings.ToLower(value); strings.Contains(lower, "expression") ||
		strings.Contains(lower, "url") {
		return template.CSS("")
	}

	return template.CSS(value) // #nosec G203 -- guarded above: allowlist plus expression/url name check rejects breakout values
}

// isUnsafeCSSValueRune reports whether a rune is outside the conservative
// allowlist of characters permitted in a `cssValue` property value. The allowed
// set is intentionally narrow: it admits identifiers, numbers, colors, units,
// simple functions, and their separators, and nothing that could terminate the
// value, the property, or the surrounding `style` attribute. Notably absent are
// `"` `'` `;` `<` `>` `{` `}` `@` `\` `/` `*` and control characters but tab — the
// building blocks of quote/attribute breakouts, extra declarations, `@import`,
// comments, and CSS escapes.
func isUnsafeCSSValueRune(r rune) bool {

	switch {

	case r >= 'a' && r <= 'z':
		return false

	case r >= 'A' && r <= 'Z':
		return false

	case r >= '0' && r <= '9':
		return false

	case strings.ContainsRune(" \t,.()#%+-", r):
		return false
	}

	return true
}
