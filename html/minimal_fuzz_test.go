package html

import (
	stdhtml "html"
	"net/url"
	"regexp"
	"slices"
	"testing"
)

// minimalAllowList names every element Minimal may keep, and the attributes each may carry besides lang
var minimalAllowList = map[string][]string{
	"p": nil, "br": nil, "hr": nil, "div": nil, "span": nil, "pre": nil, "blockquote": nil,
	"h1": nil, "h2": nil, "h3": nil, "h4": nil, "h5": nil, "h6": nil,
	"b": nil, "strong": nil, "i": nil, "em": nil, "u": nil, "s": nil, "del": nil, "code": nil, "sub": nil, "sup": nil,
	"ruby": nil, "rt": nil, "rp": nil,
	"ul": nil, "ol": {"start"}, "li": {"value"},
	"figure": nil, "figcaption": nil,
	"a":   {"href", "rel"},
	"img": {"src", "alt", "width", "height"},
}

// sanitizedTag matches one whole tag as bluemonday writes it, with every attribute value quoted and escaped
var sanitizedTag = regexp.MustCompile(`^</?([a-z0-9]+)((?:\s[a-z-]+="[^"]*")*)\s*/?>$`)

// sanitizedAttribute matches one attribute inside a sanitizedTag
var sanitizedAttribute = regexp.MustCompile(`\s([a-z-]+)="([^"]*)"`)

// FuzzMinimal_KeepsOnlyTheAllowList asserts that every tag Minimal leaves is on the allow-list,
// carries only that element's attributes, and points only to an absolute web or mail address.
func FuzzMinimal_KeepsOnlyTheAllowList(f *testing.F) {

	addHTMLSeeds(f)
	f.Add(`<p id="modal-window" class="h-entry" style="color:red" title="t" dir="rtl" lang="ja">x</p>`)
	f.Add(`<a href="https://example.com/@bob" class="mention" target="_blank" rel="me">@bob</a>`)
	f.Add(`<a href="/@me/settings">x</a><a href="https:/@me">y</a><a href="mailto:a@example.com">z</a>`)
	f.Add(`<img src="https://example.com/p.png" alt="a" width="10" usemap="#m" align="left">`)
	f.Add(`<img src="mailto:a@example.com"><img src="data:image/png;base64,AAAA">`)
	f.Add(`<ol start="3" type="a"><li value="5">x</li></ol>`)
	f.Add(`<table><tr><td>a</td></tr></table><details open><summary>s</summary>x</details>`)

	f.Fuzz(func(t *testing.T, html string) {

		result := Minimal(html)

		for _, tag := range tagSpans(result) {

			// Every tag must have the shape bluemonday writes
			match := sanitizedTag.FindStringSubmatch(tag)

			if match == nil {
				t.Fatalf("Minimal(%q) = %q, whose tag %q has an unexpected shape", html, result, tag)
			}

			// Every element must be on the allow-list
			name := match[1]
			allowed, isAllowed := minimalAllowList[name]

			if !isAllowed {
				t.Fatalf("Minimal(%q) = %q, which keeps the element %q", html, result, name)
			}

			// Every attribute must be allowed on this element, and every address must be absolute
			for _, attribute := range sanitizedAttribute.FindAllStringSubmatch(match[2], -1) {

				key, value := attribute[1], stdhtml.UnescapeString(attribute[2])

				if (key != "lang") && !slices.Contains(allowed, key) {
					t.Fatalf("Minimal(%q) = %q, which keeps %q on %q", html, result, key, name)
				}

				switch key {

				case "href":
					requireMinimalAddress(t, html, value, "http", "https", "mailto")

				case "src":
					requireMinimalAddress(t, html, value, "http", "https")

				case "rel":
					if value != "nofollow noreferrer" {
						t.Fatalf("Minimal(%q) = %q, which writes rel=%q", html, result, value)
					}
				}
			}
		}
	})
}

// requireMinimalAddress fails unless the address uses one of the schemes, and names a host when it is a web address
func requireMinimalAddress(t *testing.T, html string, address string, schemes ...string) {

	t.Helper()

	parsed, err := url.Parse(address)

	if err != nil {
		t.Fatalf("Minimal(%q) keeps the address %q, which does not parse", html, address)
	}

	if !slices.Contains(schemes, parsed.Scheme) {
		t.Fatalf("Minimal(%q) keeps the address %q, whose scheme is not one of %v", html, address, schemes)
	}

	if (parsed.Scheme == "mailto") || (parsed.Hostname() != "") {
		return
	}

	t.Fatalf("Minimal(%q) keeps the web address %q, which names no host", html, address)
}
