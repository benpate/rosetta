package html

import (
	stdhtml "html"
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
	anchors    *regexp.Regexp // Matches an <A> element, capturing its link text
	tags       *regexp.Regexp // Matches any remaining HTML tag
)

// init compiles the HTML-matching patterns used throughout this package.
func init() {
	findHTML = regexp.MustCompile(`(?i)<[A-Z][^>]*>`)
	spaces = regexp.MustCompile(`[[:space:]]+`)
	breaks = regexp.MustCompile(`(?i)<br[^>]*>`)
	paragraphs = regexp.MustCompile(`(?i)<\/p>`)
	headings = regexp.MustCompile(`(?i)<\/?h[0-9][^>]*>`)
	divs = regexp.MustCompile(`(?i)<\/div>`)
	anchors = regexp.MustCompile(`(?is)<a(?:\s[^>]*)?>(.*?)</a\s*>`)
	tags = regexp.MustCompile(`<[^>]+>`)
}

// IsHTML returns TRUE if the string provided "looks like" HTML, in that, it has
// one or more substrings that appear to be an HTML tag
func IsHTML(html string) bool {
	return findHTML.Match([]byte(html))
}

// ToText converts HTML into plain text: block tags (BR, P, DIV) become newlines, script and
// style content is dropped, and every entity is decoded.
func ToText(html string) string {

	// Remove the text a reader never sees
	result := summaryHidden.ReplaceAllLiteralString(html, "")

	// Replace HTML tags
	result = spaces.ReplaceAllLiteralString(result, " ")
	result = breaks.ReplaceAllLiteralString(result, "\n")
	result = paragraphs.ReplaceAllLiteralString(result, "\n\n")
	result = headings.ReplaceAllLiteralString(result, "\n\n")
	result = divs.ReplaceAllLiteralString(result, "\n")
	result = tags.ReplaceAllLiteralString(result, "")

	// Decode entities only after the tags are gone, so that "&lt;b&gt;" stays text
	result = decodeEntities(result)
	result = strings.Trim(result, " ")

	return result
}

// ToSearchText converts HTML into text for searching: tags become whitespace, script and
// style content is dropped, and every entity is decoded.
func ToSearchText(html string) string {

	// Remove the text a reader never sees
	result := summaryHidden.ReplaceAllLiteralString(html, "")

	// Add a space before every HTML tag, so that words stay apart when the tags are removed
	result = strings.ReplaceAll(result, "<", " <")
	result = RemoveTags(result)

	// Decode entities only after the tags are gone, so that "&lt;b&gt;" stays text
	return decodeEntities(result)
}

// decodeEntities decodes every HTML entity, in one pass, and turns each non-breaking space
// into a plain space.
func decodeEntities(text string) string {
	result := stdhtml.UnescapeString(text)
	return strings.ReplaceAll(result, "\u00a0", " ")
}

// RemoveSpecialCharacters replaces non-breaking spaces and a fixed set of HTML entities
// with plain-text equivalents
func RemoveSpecialCharacters(html string) string {
	return specialCharacters.Replace(html)
}

// specialCharacters decodes each entity in ONE pass, so that text an entity decodes to is never
// decoded again. "&amp;lt;" is the text "&lt;", and not the character "<".
var specialCharacters = strings.NewReplacer(
	"\u00a0", " ",
	"&#60;", "<",
	"&lt;", "<",
	"&#62;", ">",
	"&gt;", ">",
	"&#34;", `"`,
	"&quot;", `"`,
	"&#38;", "&",
	"&amp;", "&",
	"&#39;", "'",
	"&apos;", "'",
	"&lsquo;", "'",
	"&rsquo;", "'",
	"&#124;", "|",
	"&#145;", "'",
	"&#146;", "'",
	"&#147;", `"`,
	"&#148;", `"`,
	"&ldquo;", `"`,
	"&rdquo;", `"`,
	"&ndash;", `-`,
	"&mdash;", `-`,
	"&#150;", `-`,
	"&#151;", `-`,
	"&#160;", " ",
	"&nbsp;", " ",
	"&#169;", "(C)",
	"&copy;", "(C)",
	"&#171;", "<<",
	"&laquo;", "<<",
	"&#187;", ">>",
	"&raquo;", ">>",
	"&#174;", "(R)",
	"&reg;", "(R)",
	"&#8230;", "...",
	"&hellip;", "...",
	"&#8249;", "<",
	"&lsaquo;", "<",
	"&#8250;", ">",
	"&rsaquo;", ">",
)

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
