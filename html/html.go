package html

import (
	stdhtml "html"
	"regexp"
	"strings"
	"unicode"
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

	// RULE: Every other tag goes through RemoveTags, so the two never disagree about what is markup
	result = RemoveTags(result)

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

// RemoveTags strips every HTML tag and comment from a string, and keeps a `<` or `>` that a
// browser reads as text, as in "6 > 5".  Each `<` kept is followed by a printable character.
func RemoveTags(html string) string {

	// Allocate once: the result is never longer than the input
	var builder strings.Builder
	builder.Grow(len(html))

	held := 0      // Literal `<` characters not yet written
	textStart := 0 // Start of the text not yet written

	// write adds a run of text, after the literal `<` characters held before it
	write := func(text string) {

		if text == "" {
			return
		}

		// RULE: A held `<` is dropped unless this text starts with a printable character that
		// opens no tag, so removing a tag can never join a `<` to what follows it
		if keepsLessThan(text) {
			writeLessThan(&builder, held)
		}

		held = 0
		builder.WriteString(text)
	}

	for index := 0; index < len(html); {

		// Text continues until the next `<`.  A `>` outside a tag is text.
		if html[index] != '<' {
			index++
			continue
		}

		write(html[textStart:index])

		// A `<` that does not open a tag is text, held until the next character is known
		if (index+1 >= len(html)) || !opensTag(html[index+1]) {
			held++
			index++
			textStart = index
			continue
		}

		// Skip the comment or tag.  One left open at the end drops the rest of the string.
		index = tagEnd(html, index)
		textStart = index
	}

	write(html[textStart:])

	// Held `<` characters at the very end open nothing
	writeLessThan(&builder, held)

	return builder.String()
}

// keepsLessThan reports whether a literal `<` may stay before this text.  A tag opener would make
// it markup, and a control character or invalid byte could be deleted later, leaving one behind.
func keepsLessThan(text string) bool {

	if opensTag(text[0]) {
		return false
	}

	character, size := utf8.DecodeRuneInString(text)

	if (character == utf8.RuneError) && (size <= 1) {
		return false
	}

	return unicode.IsPrint(character) || unicode.IsSpace(character)
}

// writeLessThan adds `count` literal `<` characters, without allocating
func writeLessThan(builder *strings.Builder, count int) {
	for range count {
		builder.WriteByte('<')
	}
}

// opensTag reports whether a character after `<` makes a browser read it as markup: a tag name,
// an end tag, a comment or declaration, or a processing instruction
func opensTag(character byte) bool {

	switch {
	case ('a' <= character) && (character <= 'z'):
		return true
	case ('A' <= character) && (character <= 'Z'):
		return true
	default:
		return (character == '/') || (character == '!') || (character == '?')
	}
}

// tagEnd returns the index just past the tag or comment that starts at `start`, or the length of
// the string when it never closes
func tagEnd(html string, start int) int {

	// A comment ends at `-->`, and may contain `>` before that
	const (
		commentStart = "<!--"
		commentEnd   = "-->"
	)

	if strings.HasPrefix(html[start:], commentStart) {

		if end := strings.Index(html[start+len(commentStart):], commentEnd); end >= 0 {
			return start + len(commentStart) + end + len(commentEnd)
		}

		return len(html)
	}

	// A tag ends at the first `>` that is not inside a quoted attribute value
	for index := start + 1; index < len(html); index++ {

		if html[index] == '>' {
			return index + 1
		}

		if html[index] == '=' {
			index = skipQuotedValue(html, index+1) - 1
		}
	}

	return len(html)
}

// skipQuotedValue returns the index just past an attribute value that starts at `start` with a
// quote, after any spaces; or `start` itself when the value is not quoted
func skipQuotedValue(html string, start int) int {

	index := start

	for (index < len(html)) && strings.IndexByte(" \t\n\r\f", html[index]) >= 0 {
		index++
	}

	if (index >= len(html)) || ((html[index] != '"') && (html[index] != '\'')) {
		return start
	}

	// An unterminated value runs to the end of the string
	if end := strings.IndexByte(html[index+1:], html[index]); end >= 0 {
		return index + 1 + end + 1
	}

	return len(html)
}
