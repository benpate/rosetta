package html

import (
	stdhtml "html"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// htmlSeeds are shared starting inputs for the HTML-processing fuzzers: well-formed tags, malformed
// tags, unterminated tags, nested and doubled brackets, entities, and multi-byte runes near brackets.
var htmlSeeds = []string{
	"",
	"<\x00script>",
	"<\xffscript>",
	"5 <\tb",
	"plain text",
	"<p>hello</p>",
	"<a href=\"x\">link</a>",
	"<<br>>",
	"<unterminated",
	"unopened>",
	"<>",
	"<<>>",
	"a < b > c",
	"<<x>script>",
	"<a title=\"x>y\">z</a>",
	"<!-- a > b -->c",
	"<p>日本語です</p>",
	"日本<語>です",
	"<style>body{}</style>",
	"&lt;&gt;&amp;&nbsp;",
	"<br><br><br>",
	"&#169; &copy; &mdash;",
	strings.Repeat("<b>x</b>", 100),
	strings.Repeat("é", 300),
}

// hasUnsafeLessThan reports whether a `<` in the value is followed by a character that opens a
// tag, or by anything but a printable character or whitespace.  It is written apart from
// RemoveTags' own helpers, so that a mistake in them cannot hide here.
func hasUnsafeLessThan(value string) bool {

	for index := 0; index+1 < len(value); index++ {

		if value[index] != '<' {
			continue
		}

		switch next, size := utf8.DecodeRuneInString(value[index+1:]); {
		case (next == utf8.RuneError) && (size <= 1):
			return true
		case ('a' <= next && next <= 'z') || ('A' <= next && next <= 'Z'):
			return true
		case (next == '/') || (next == '!') || (next == '?'):
			return true
		case !unicode.IsPrint(next) && !unicode.IsSpace(next):
			return true
		}
	}

	return false
}

// addHTMLSeeds registers the shared seed corpus on a fuzzer.
func addHTMLSeeds(f *testing.F) {
	for _, seed := range htmlSeeds {
		f.Add(seed)
	}
}

// FuzzRemoveTags asserts that RemoveTags leaves no `<` before a tag or an unprintable character,
// is idempotent, never lengthens its input, and never panics or corrupts UTF-8
func FuzzRemoveTags(f *testing.F) {
	addHTMLSeeds(f)

	f.Fuzz(func(t *testing.T, html string) {

		result := RemoveTags(html)

		// No tag may survive, or be formed by joining the text around a removed one
		if hasUnsafeLessThan(result) {
			t.Fatalf("RemoveTags(%q) = %q keeps a `<` that a tag or a later step could use", html, result)
		}

		// A result with no tags has nothing left to remove
		if again := RemoveTags(result); again != result {
			t.Fatalf("RemoveTags is not idempotent: %q -> %q -> %q", html, result, again)
		}

		// Removing tags can only shorten the text, never lengthen it
		if len(result) > len(html) {
			t.Fatalf("RemoveTags(%q) = %q is longer than its input", html, result)
		}

		// Valid input must stay valid: the function must not slice through a multi-byte rune.
		// (Invalid input is passed through as-is, which is acceptable.)
		if utf8.ValidString(html) && !utf8.ValidString(result) {
			t.Fatalf("RemoveTags(%q) = %q corrupted valid UTF-8", html, result)
		}
	})
}

// FuzzSummary asserts Summary's length bound, its tag-free output escaped exactly once, and valid UTF-8.
func FuzzSummary(f *testing.F) {
	addHTMLSeeds(f)
	f.Add("<p>Tom &amp; Jerry</p><p>&lt;script&gt;</p>")
	f.Add("&amp;lt; &notit; &#0; &#x110000; &zzz;")
	f.Add("a<script>x</script>b<style>y")

	f.Fuzz(func(t *testing.T, html string) {

		result := Summary(html)
		decoded := stdhtml.UnescapeString(result)

		// Summary truncates its decoded text to 200 runes plus an optional "..." ellipsis.
		if runes := utf8.RuneCountInString(decoded); runes > 203 {
			t.Fatalf("Summary(%q) = %q decodes to %d runes, want <= 203", html, result, runes)
		}

		// Summary strips tags and escapes what is left, so no angle brackets may survive.
		if strings.ContainsAny(result, "<>") {
			t.Fatalf("Summary(%q) = %q still contains an angle bracket", html, result)
		}

		// Every "&" in the result begins an escape that Summary wrote, so escaping the decoded text gives it back
		if summaryEscaper.Replace(decoded) != result {
			t.Fatalf("Summary(%q) = %q is not escaped exactly once", html, result)
		}

		// Rune-slicing at 200 must never split a multi-byte character of otherwise-valid input.
		if utf8.ValidString(html) && !utf8.ValidString(result) {
			t.Fatalf("Summary(%q) = %q corrupted valid UTF-8", html, result)
		}
	})
}

// FuzzCollapseWhitespace asserts the normalization invariants: no leading/trailing space, no runs of
// two or more spaces, valid UTF-8, and idempotence.
func FuzzCollapseWhitespace(f *testing.F) {
	addHTMLSeeds(f)
	f.Add("   ")
	f.Add("a\t\tb")
	f.Add("\n\n\nx\n\n\n")
	f.Add("trailing   ")

	f.Fuzz(func(t *testing.T, text string) {

		result := CollapseWhitespace(text)

		// No leading or trailing single space should remain after trimming.
		if strings.HasPrefix(result, " ") || strings.HasSuffix(result, " ") {
			t.Fatalf("CollapseWhitespace(%q) = %q has a leading/trailing space", text, result)
		}

		// Whitespace runs must collapse to a single space, so "  " must never appear.
		if strings.Contains(result, "  ") {
			t.Fatalf("CollapseWhitespace(%q) = %q contains a double space", text, result)
		}

		if utf8.ValidString(text) && !utf8.ValidString(result) {
			t.Fatalf("CollapseWhitespace(%q) = %q corrupted valid UTF-8", text, result)
		}

		// Collapsing an already-collapsed string must change nothing.
		if again := CollapseWhitespace(result); again != result {
			t.Fatalf("CollapseWhitespace is not idempotent: %q -> %q -> %q", text, result, again)
		}
	})
}

// FuzzMinimal asserts what Minimal is actually FOR: the sanitized result must never carry a
// script-bearing element, an inline event handler, or a javascript: URL. FuzzHTMLDecoders only
// confirms it does not panic, which would still hold if the policy stopped sanitizing entirely.
func FuzzMinimal(f *testing.F) {
	addHTMLSeeds(f)
	f.Add("<img src=x onerror=alert(1)>")
	f.Add("<iframe src=\"evil\"></iframe>")
	f.Add("<a href=\"javascript:alert(1)\">x</a>")
	f.Add("<a href=\"JaVaScRiPt:alert(1)\">x</a>")
	f.Add("<script>alert(1)</script>")
	f.Add("<svg onload=alert(1)>")
	f.Add("<object data=\"evil\"></object>")
	f.Add("<body onload=alert(1)>")

	// forbidden are substrings that must never appear INSIDE A TAG of the sanitized output.
	// The check is scoped to tag spans on purpose: bluemonday escapes `<` in text content to
	// `&lt;`, so a literal `<` in the output always opens a real tag, while the bare words
	// "onerror" or "javascript:" appearing as ordinary prose are harmless and must not fail.
	// Compared lower-cased so mixed-case evasion (`JaVaScRiPt:`) is caught too.
	forbidden := []string{
		"script", "style", "iframe", "object", "embed", "svg", "link", "meta", "base",
		"onerror", "onload", "onclick", "onmouseover", "onfocus", "javascript:",
	}

	f.Fuzz(func(t *testing.T, html string) {

		result := strings.ToLower(Minimal(html))

		for _, tag := range tagSpans(result) {
			for _, needle := range forbidden {
				if strings.Contains(tag, needle) {
					t.Fatalf("Minimal(%q) = %q, whose tag %q contains %q", html, result, tag, needle)
				}
			}
		}
	})
}

// tagSpans returns every `<...>` span in the value, which for sanitizer output is exactly the
// set of real tags -- text content can no longer contain a literal `<`.
func tagSpans(value string) []string {

	result := make([]string, 0)

	for index := 0; index < len(value); index++ {

		if value[index] != '<' {
			continue
		}

		end := strings.IndexByte(value[index:], '>')

		if end == -1 {
			result = append(result, value[index:])
			break
		}

		result = append(result, value[index:index+end+1])
		index = index + end
	}

	return result
}

// FuzzHTMLDecoders is a no-panic + valid-UTF-8 sweep over the remaining HTML helpers, all of which
// accept untrusted markup.
func FuzzHTMLDecoders(f *testing.F) {
	addHTMLSeeds(f)

	f.Fuzz(func(t *testing.T, html string) {

		// Call every decoder on the raw (possibly invalid) input to confirm none panic.
		outputs := map[string]string{
			"ToText":                  ToText(html),
			"ToSearchText":            ToSearchText(html),
			"RemoveSpecialCharacters": RemoveSpecialCharacters(html),
			"RemoveAnchors":           RemoveAnchors(html),
			"Minimal":                 Minimal(html),
		}

		// IsHTML is a predicate; just confirm it never panics on arbitrary input.
		_ = IsHTML(html)

		// Valid input must not be corrupted into invalid UTF-8 (invalid input may pass through).
		if !utf8.ValidString(html) {
			return
		}

		for name, output := range outputs {
			if !utf8.ValidString(output) {
				t.Fatalf("%s(%q) = %q corrupted valid UTF-8", name, html, output)
			}
		}
	})
}
