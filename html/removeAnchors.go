package html

import "strings"

// attributeState names the part of a tag that anchorEnd is reading
type attributeState int

const (
	betweenAttributes attributeState = iota
	inAttributeName
	beforeAttributeValue
	inUnquotedValue
)

// RemoveAnchors strips every anchor tag from a string, and keeps the text between them.
// Everything from an anchor tag that never ends is escaped, so it reads as text.
func RemoveAnchors(html string) string {

	start, nameEnd, found := nextAnchor(html, 0)

	// Most text has no anchors, and is returned without a copy
	if !found {
		return html
	}

	var result strings.Builder
	result.Grow(len(html))

	kept := 0 // The end of the last anchor tag, where the text to keep begins

	for found {

		writeBeforeAnchor(&result, html[kept:start])

		end, isClosed := anchorEnd(html, nameEnd)

		// RULE: A tag that never ends would take its ">" from whatever follows this string in the
		// page, and become a live link.  A browser reads the rest as part of it, so all is escaped.
		if !isClosed {
			result.WriteString(strings.ReplaceAll(html[start:], "<", "&lt;"))
			return result.String()
		}

		kept = end
		start, nameEnd, found = nextAnchor(html, kept)
	}

	result.WriteString(html[kept:])
	return result.String()
}

// nextAnchor finds the first anchor tag, opening or closing, at or after an index.  It returns
// where the tag starts, and where its name ends.
func nextAnchor(html string, index int) (int, int, bool) {

	for index < len(html) {

		offset := strings.IndexByte(html[index:], '<')

		if offset < 0 {
			break
		}

		start := index + offset
		nameStart := start + 1

		if strings.HasPrefix(html[nameStart:], "/") {
			nameStart++
		}

		nameEnd := tagNameEnd(html, nameStart)

		if strings.EqualFold(html[nameStart:nameEnd], "a") {
			return start, nameEnd, true
		}

		index = nameEnd
	}

	return 0, 0, false
}

// tagNameEnd returns the index where the tag name that begins at an index ends.  A name begins
// with a letter, so anything else has no name, and ends where it begins.
func tagNameEnd(html string, index int) int {

	if (index >= len(html)) || !isASCIILetter(html[index]) {
		return index
	}

	// RULE: A name runs to a space, "/", or ">", so "<a<a>" is one oddly named tag.  Finding an
	// anchor inside that name would leave "<a" behind, to join the text after it.
	for index < len(html) {

		if character := html[index]; (character == '>') || (character == '/') || isHTMLSpace(character) {
			break
		}

		index++
	}

	return index
}

// writeBeforeAnchor writes the text that comes before a removed anchor tag
func writeBeforeAnchor(result *strings.Builder, text string) {

	// RULE: A "<" or "</" just before the tag is escaped, or it would join the text after the
	// tag: "<<a>a href=x>" would become a new "<a href=x>".
	for _, opening := range []string{"</", "<"} {
		if before, isOpening := strings.CutSuffix(text, opening); isOpening {
			result.WriteString(before)
			result.WriteString("&lt;")
			result.WriteString(opening[1:])
			return
		}
	}

	result.WriteString(text)
}

// anchorEnd returns the index just past the ">" that ends an anchor tag, reading from the end of
// the tag's name, and FALSE if the tag never ends
func anchorEnd(html string, index int) (int, bool) {

	for state := betweenAttributes; index < len(html); {

		character := html[index]
		index++

		// RULE: A quote means something only where a value begins.  Anywhere else it is an
		// ordinary character, so a stray quote (title=it's) cannot hide the end of the tag.
		if (state == beforeAttributeValue) && isHTMLQuote(character) {

			length := strings.IndexByte(html[index:], character)

			if length < 0 {
				return 0, false
			}

			index += length + 1
			state = betweenAttributes
			continue
		}

		if character == '>' {
			return index, true
		}

		state = nextAttributeState(state, character)
	}

	return 0, false
}

// nextAttributeState returns the state that follows an ordinary character inside a tag
func nextAttributeState(state attributeState, character byte) attributeState {

	switch {

	// A space ends an unquoted value, and may stand on either side of the "="
	case isHTMLSpace(character):
		if state == inUnquotedValue {
			return betweenAttributes
		}
		return state

	// Anything else begins or continues an unquoted value, even "/" and "="
	case (state == beforeAttributeValue) || (state == inUnquotedValue):
		return inUnquotedValue

	case character == '/':
		return betweenAttributes

	// An "=" with no name before it is the first character of a name
	case (character == '=') && (state == inAttributeName):
		return beforeAttributeValue
	}

	return inAttributeName
}

// isASCIILetter returns TRUE for the letters that can begin a tag name
func isASCIILetter(character byte) bool {
	return ((character >= 'a') && (character <= 'z')) || ((character >= 'A') && (character <= 'Z'))
}

// isHTMLSpace returns TRUE for the characters that HTML treats as space inside a tag
func isHTMLSpace(character byte) bool {
	return strings.IndexByte(" \t\n\r\f", character) >= 0
}

// isHTMLQuote returns TRUE for the characters that can enclose an attribute's value
func isHTMLQuote(character byte) bool {
	return (character == '"') || (character == '\'')
}
