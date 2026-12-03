package html

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Patterns used to recognize and strip HTML markup.  They are compiled once, at
// startup, because ToText and IsHTML are called on every rendered message.
var (
	findHTML   *regexp.Regexp // Matches anything that "looks like" an opening HTML tag
	spaces     *regexp.Regexp // Matches a run of whitespace
	breaks     *regexp.Regexp // Matches a <BR> tag
	paragraphs *regexp.Regexp // Matches a closing </P> tag
	divs       *regexp.Regexp // Matches a closing </DIV> tag
	headings   *regexp.Regexp // Matches an opening or closing heading tag (H1-H9)
	styles     *regexp.Regexp // Matches a <STYLE> element, along with its contents
	anchors    *regexp.Regexp // Matches an <A> element, capturing its link text
	tags       *regexp.Regexp // Matches any remaining HTML tag
)

// init compiles the HTML-matching patterns used throughout this package.
func init() {
	findHTML = regexp.MustCompile(`(?i)<[A-Z]+.*?>`)
	spaces = regexp.MustCompile(`[[:space:]]+`)
	breaks = regexp.MustCompile(`(?i)<br[^>]*>`)
	paragraphs = regexp.MustCompile(`(?i)<\/p>`)
	headings = regexp.MustCompile(`(?i)<\/?h[0-9][^>]*>`)
	divs = regexp.MustCompile(`(?i)<\/div>`)
	styles = regexp.MustCompile(`(?is)<style(?:\s[^>]*)?>.*?</style\s*>`)
	anchors = regexp.MustCompile(`(?is)<a(?:\s[^>]*)?>(.*?)</a\s*>`)
	tags = regexp.MustCompile(`<[^>]+>`)
}

// IsHTML returns TRUE if the string provided "looks like" HTML, in that, it has
// one or more substrings that appear to be an HTML tag
func IsHTML(html string) bool {
	return findHTML.Match([]byte(html))
}

// ToText returns a string that has been converted from HTML into plain text.
// Mostly, this means replacing block level tags (BR, P, DIV) with newlines.
func ToText(html string) string {

	result := html

	// Replace HTML tags
	result = spaces.ReplaceAllLiteralString(result, " ")
	result = breaks.ReplaceAllLiteralString(result, "\n")
	result = paragraphs.ReplaceAllLiteralString(result, "\n\n")
	result = headings.ReplaceAllLiteralString(result, "\n\n")
	result = divs.ReplaceAllLiteralString(result, "\n")
	result = styles.ReplaceAllLiteralString(result, "")
	result = tags.ReplaceAllLiteralString(result, "")

	// Replace HTML entities
	result = RemoveSpecialCharacters(result)
	result = strings.Trim(result, " ")

	return result
}

// ToSearchText removes tags in a way that is suitable to text searches.
// This means that it will remove all tags, but adds regular whitespace in between them.
func ToSearchText(html string) string {
	result := html
	result = strings.ReplaceAll(result, "<", " <") // Add space before every HTML tag
	result = RemoveTags(result)
	result = RemoveSpecialCharacters(result)
	return result
}

// RemoveSpecialCharacters replaces non-breaking spaces and a fixed set of HTML entities
// with plain-text equivalents
func RemoveSpecialCharacters(html string) string {

	result := html

	result = strings.ReplaceAll(result, "\u00a0", " ")

	result = strings.ReplaceAll(result, "&#60;", "<")
	result = strings.ReplaceAll(result, "&lt;", "<")

	result = strings.ReplaceAll(result, "&#62;", ">")
	result = strings.ReplaceAll(result, "&gt;", ">")

	result = strings.ReplaceAll(result, "&#34;", `"`)
	result = strings.ReplaceAll(result, "&quot;", `"`)

	result = strings.ReplaceAll(result, "&#38;", "&")
	result = strings.ReplaceAll(result, "&amp;", "&")

	result = strings.ReplaceAll(result, "&#39;", "'")
	result = strings.ReplaceAll(result, "&apos;", "'")
	result = strings.ReplaceAll(result, "&apos;", "'")
	result = strings.ReplaceAll(result, "&lsquo;", "'")
	result = strings.ReplaceAll(result, "&rsquo;", "'")

	result = strings.ReplaceAll(result, "&#124;", "|")
	result = strings.ReplaceAll(result, "&#145;", "'")
	result = strings.ReplaceAll(result, "&#146;", "'")
	result = strings.ReplaceAll(result, "&#147;", `"`)
	result = strings.ReplaceAll(result, "&#148;", `"`)
	result = strings.ReplaceAll(result, "&ldquo;", `"`)
	result = strings.ReplaceAll(result, "&rdquo;", `"`)

	result = strings.ReplaceAll(result, "&ndash;", `-`)
	result = strings.ReplaceAll(result, "&mdash;", `-`)
	result = strings.ReplaceAll(result, "&#150;", `-`)
	result = strings.ReplaceAll(result, "&#151;", `-`)

	result = strings.ReplaceAll(result, "&#160;", " ")
	result = strings.ReplaceAll(result, "&nbsp;", " ")

	result = strings.ReplaceAll(result, "&#169;", "(C)")
	result = strings.ReplaceAll(result, "&copy;", "(C)")

	result = strings.ReplaceAll(result, "&#171;", "<<")
	result = strings.ReplaceAll(result, "&laquo;", "<<")

	result = strings.ReplaceAll(result, "&#187;", ">>")
	result = strings.ReplaceAll(result, "&raquo;", ">>")

	result = strings.ReplaceAll(result, "&#174;", "(R)")
	result = strings.ReplaceAll(result, "&reg;", "(R)")

	result = strings.ReplaceAll(result, "&#8230;", "...")
	result = strings.ReplaceAll(result, "&hellip;", "...")

	result = strings.ReplaceAll(result, "&#8249;", "<")
	result = strings.ReplaceAll(result, "&lsaquo;", "<")

	result = strings.ReplaceAll(result, "&#8250;", ">")
	result = strings.ReplaceAll(result, "&rsaquo;", ">")

	return result
}

// RemoveAnchors strips all HTML anchor tags from a string.
func RemoveAnchors(html string) string {
	return string(anchors.ReplaceAll([]byte(html), []byte("$1")))
}

// RemoveTags aggressively strips HTML tags from a string.  It will only keep anything between `>` and `<`.
// From: https://stackoverflow.com/questions/55036156/how-to-replace-all-html-tag-with-empty-string-in-golang
// Original code by: Daniel Morell <https://stackoverflow.com/users/10463261/daniel-morell>
func RemoveTags(html string) string {

	const (
		htmlTagStart = 60 // Unicode `<`
		htmlTagEnd   = 62 // Unicode `>`
	)

	// Setup a string builder and allocate enough memory for the new string.
	var builder strings.Builder
	builder.Grow(len(html) + utf8.UTFMax)

	in := false // True if we are inside an HTML tag.
	start := 0  // The index of the previous start tag character `<`
	end := 0    // The index of the previous end tag character `>`

	for i, c := range html {

		// Keep going if the character is not `<` or `>`
		if c != htmlTagStart && c != htmlTagEnd {
			continue
		}

		if c == htmlTagStart {

			// Opening a tag writes the text since the last tag closed.  A `<` inside a tag (as in
			// `<<br>`) writes nothing, or every extra `<` would write that same text again.
			if !in {
				start = i
				builder.WriteString(html[end:start])
			}

			in = true
			continue
		}
		// else c == htmlTagEnd
		in = false
		end = i + 1
	}

	// Flush any text following the last closed tag. Using a byte index from
	// `range` to detect the final character mis-fires on multi-byte runes, so
	// we write the trailing run after the loop instead. Skip it if we ended
	// inside an unterminated tag.
	if !in {
		builder.WriteString(html[end:])
	}

	return builder.String()
}
