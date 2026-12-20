package html

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRemoveTags(t *testing.T) {
	require.Equal(t, "Regular string", RemoveTags("Regular string"))
	require.Equal(t, "Regular string with tags", RemoveTags("Regular string <b>with tags</b>"))
	require.Equal(t, "Regular string with tags and attributes.", RemoveTags(`Regular string <span class="some-class">with tags</span> and <i>attributes</i>.`))

	require.Equal(t, "Do something bold.", RemoveTags("Do something <strong>bold</strong>."))

	// A `<` or `>` that opens no tag is text, as a browser shows it
	require.Equal(t, "h1>I broke this", RemoveTags("h1>I broke this</h1>"))
	require.Equal(t, "This is >broken link.", RemoveTags("This is <a href='#'>>broken link</a>."))
	require.Equal(t, "I don't know >start this tag<.",
		RemoveTags("I don't know ><where to <<em>start</em> this tag<."))
}

// TestRemoveTags_RepeatedLessThan confirms that a run of `<` inside one tag writes the text before
// it once, so the output never grows past the input however many there are
func TestRemoveTags_RepeatedLessThan(t *testing.T) {

	require.Equal(t, "ab", RemoveTags("a<<br>b"))
	require.Equal(t, "xy", RemoveTags("x<<<<b>y"))

	// Before 2026-10-22, these 20 KB produced 100 MB of output and allocated 504 MB
	text := strings.Repeat("a", 10_000)
	payload := text + strings.Repeat("<", 10_000)

	var result string
	allocs := testing.AllocsPerRun(1, func() {
		result = RemoveTags(payload)
	})

	require.Equal(t, payload, result, "a `<` that opens no tag is text")
	require.LessOrEqual(t, allocs, 1.0, "one allocation, sized to the input")
}

// TestRemoveTags_Multibyte confirms that text ending in a multi-byte rune is
// not dropped (the trailing run must be flushed regardless of rune width).
func TestRemoveTags_Multibyte(t *testing.T) {
	require.Equal(t, "日本語です", RemoveTags("日本語です"))
	require.Equal(t, "日本語です", RemoveTags("<b>日本語です</b>"))
	require.Equal(t, "日本語です", RemoveTags("<b>日本語</b>です"))
	require.Equal(t, "emoji 😀", RemoveTags("emoji <i>😀</i>"))
}

func TestRemoveAnchors(t *testing.T) {
	require.Equal(t, "Regular string", RemoveAnchors("Regular string"))
	require.Equal(t, "Regular string <b>with tags</b>", RemoveAnchors("Regular string <b>with tags</b>"))
	require.Equal(t, `Regular string <span class="some-class">with tags</span> and <i>attributes</i>.`, RemoveAnchors(`Regular string <span class="some-class">with tags</span> and <i>attributes</i>.`))

	require.Equal(t, "A string with anchors and stuff", RemoveAnchors("A string with <a href='#'>anchors</a> and stuff"))
	require.Equal(t, `A string with anchors and stuff`, RemoveAnchors(`A string with <a href="#">anchors</a> and stuff`))
	require.Equal(t, `Begins with an anchor`, RemoveAnchors(`<a href="#">Begins with</a> an anchor`))
	require.Equal(t, `Begins with an anchor`, RemoveAnchors(`<a href="#">Begins with </a>an anchor`))
	require.Equal(t, `Ends with an anchor`, RemoveAnchors(`Ends with <a href="#">an anchor</a>`))
}

func TestIsHTML(t *testing.T) {
	require.Equal(t, true, IsHTML("<b>This is HTML</b>"))
	require.Equal(t, false, IsHTML("This is not HTML"))
}

func TestToText(t *testing.T) {
	require.Equal(t, "Hello Gordon", ToText("<i>Hello</i> <b>Gordon</b>"))
	require.Equal(t, "Without Stylesheets", ToText("<style>* {font-weight:bold;}</style> Without Stylesheets"))
	require.Equal(t, "\u2026", ToText("&hellip;"))
}

// TestRemoveAnchors_OtherTagsStartingWithA proves that a tag whose name only begins with "a",
// such as <aside>, is not mistaken for the start of an anchor.
func TestRemoveAnchors_OtherTagsStartingWithA(t *testing.T) {

	require.Equal(t,
		`<aside>note</aside> buy`,
		RemoveAnchors(`<aside>note</aside> <a href="https://spam.example">buy</a>`),
	)

	require.Equal(t, `<abbr title="x">HTML</abbr> link`, RemoveAnchors(`<abbr title="x">HTML</abbr> <a href="#">link</a>`))
	require.Equal(t, `<article>text</article>`, RemoveAnchors(`<article><a href="#">text</a></article>`))
	require.Equal(t, `<address>here</address>`, RemoveAnchors(`<address>here</address>`))
}

// TestRemoveAnchors_AcrossLines proves that an anchor is removed when its tag or its text spans
// more than one line.
func TestRemoveAnchors_AcrossLines(t *testing.T) {

	require.Equal(t, "see\nthis", RemoveAnchors("see\n<a\nhref=\"https://spam.example\"\nclass=\"x\">this</a>"))
	require.Equal(t, "two\nlines", RemoveAnchors("<a href=\"#\">two\nlines</a>"))
}

// TestRemoveAnchors_Variations covers an anchor with no attributes, upper case, a space in the
// closing tag, and several anchors in one string.
func TestRemoveAnchors_Variations(t *testing.T) {

	require.Equal(t, "bare", RemoveAnchors("<a>bare</a>"))
	require.Equal(t, "UPPER", RemoveAnchors(`<A HREF="#">UPPER</A>`))
	require.Equal(t, "spaced", RemoveAnchors(`<a href="#">spaced</a >`))
	require.Equal(t, "one and two", RemoveAnchors(`<a href="#1">one</a> and <a href="#2">two</a>`))
	require.Equal(t, "<b>bold</b>", RemoveAnchors(`<a href="#"><b>bold</b></a>`))
}

// TestToText_StyleWithAttributes proves that a <style> element is removed along with its CSS
// when its opening tag carries attributes, where the CSS used to be left in the text.
func TestToText_StyleWithAttributes(t *testing.T) {

	require.Equal(t, "Hello", ToText(`<style type="text/css">body{color:red}</style>Hello`))
	require.Equal(t, "Hello", ToText(`<STYLE media="screen">body{color:red}</STYLE>Hello`))
	require.Equal(t, "Hello", ToText("<style\ntype=\"text/css\">\nbody{color:red}\n</style >Hello"))
	require.Equal(t, "One Two", ToText(`<style nonce="a">p{}</style>One <style>b{}</style>Two`))

	// A bare <style> is still removed
	require.Equal(t, "Hello", ToText(`<style>body{color:red}</style>Hello`))
}

// TestRemoveSpecialCharacters_DecodesOnce proves that text produced by decoding an entity is
// not decoded a second time, so an escaped entity comes out as the entity it describes.
func TestRemoveSpecialCharacters_DecodesOnce(t *testing.T) {

	require.Equal(t, "&#39;", RemoveSpecialCharacters("&amp;#39;"))
	require.Equal(t, "&nbsp;", RemoveSpecialCharacters("&amp;nbsp;"))
	require.Equal(t, "&lt;b&gt;", RemoveSpecialCharacters("&amp;lt;b&amp;gt;"))
	require.Equal(t, "&copy;", RemoveSpecialCharacters("&#38;copy;"))
	require.Equal(t, "&amp;", RemoveSpecialCharacters("&amp;amp;"))

	// A single level of encoding still decodes
	require.Equal(t, `<b> "Tom" & 'Jerry' (C) ...`, RemoveSpecialCharacters("&lt;b&gt; &quot;Tom&quot; &amp; &#39;Jerry&#39; &copy; &hellip;"))
}

// TestIsHTML_TagAcrossLines proves that a tag is recognized when its attributes are split
// across lines, where a line break inside the tag used to hide it.
func TestIsHTML_TagAcrossLines(t *testing.T) {

	require.True(t, IsHTML("<a\nhref=\"https://example.com\">link</a>"))
	require.True(t, IsHTML("text\n<img\r\n  src=\"a.png\"\r\n  alt=\"\">"))
	require.True(t, IsHTML("<p\n>"))

	// Unchanged answers
	require.True(t, IsHTML("<b>bold</b>"))
	require.True(t, IsHTML("<BR>"))
	require.False(t, IsHTML("1 < 2 and\n3 > 2"))
	require.False(t, IsHTML("a <\nb>"))
	require.False(t, IsHTML("<unclosed"))
	require.False(t, IsHTML(""))
}
