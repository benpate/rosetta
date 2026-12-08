package html

import (
	stdhtml "html"
	"regexp"
	"strings"
)

// Patterns and replacements that Summary applies, in the order it applies them
var (
	// summaryHidden matches a script or style element and its content, to the end of the text when it is never closed
	summaryHidden = regexp.MustCompile(`(?is)<script(?:[\s/][^>]*)?>.*?(?:</script\s*>|$)|<style(?:[\s/][^>]*)?>.*?(?:</style\s*>|$)`)

	// summaryBlock matches a tag that opens or closes a block, or that breaks a line
	summaryBlock = regexp.MustCompile(`(?i)</?(?:address|article|aside|blockquote|br|caption|dd|details|div|dl|dt|figcaption|figure|footer|h[1-6]|header|hr|li|main|nav|ol|p|pre|section|summary|table|td|th|tr|ul)(?:[\s/][^>]*)?>`)

	// summaryEscaper escapes the characters that could turn the excerpt back into markup
	summaryEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
)

// Summary returns an excerpt of an HTML document with no tags, cut to 200 characters plus "...".
// Its entities are decoded and escaped again, so the result is safe to place in an element's text.
func Summary(html string) string {

	// Remove the text a reader never sees, and keep words apart where blocks meet
	result := summaryHidden.ReplaceAllLiteralString(html, "")
	result = summaryBlock.ReplaceAllLiteralString(result, " ")
	result = RemoveTags(result)

	// Decode entities only after the tags are gone, so that "&lt;b&gt;" stays text
	result = stdhtml.UnescapeString(result)
	result = strings.Join(strings.Fields(result), " ")

	// Cut the decoded text, so the limit counts what a reader sees and no entity is split
	if runes := []rune(result); len(runes) > 200 {
		result = string(runes[:200]) + "..."
	}

	// RULE: Escape last, because callers render the result as HTML
	return summaryEscaper.Replace(result)
}
