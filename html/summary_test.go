package html

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSummary_PlainText(t *testing.T) {
	content := "This is the first paragraph of the content.  There is NO HTML."
	require.Equal(t, "This is the first paragraph of the content. There is NO HTML.", Summary(content))
}

func TestSummary1(t *testing.T) {
	content := "<p>This is the first, but really, really long paragraph of the content.  I'm testing to see that we can still truncate to 200 characters even though the first paragraph says otherwise.  I wonder what else I'll have to say in order to make this truncate correctly?</p><p>Here's the second paragraph</p>"
	require.Equal(t, "This is the first, but really, really long paragraph of the content. I'm testing to see that we can still truncate to 200 characters even though the first paragraph says otherwise. I wonder what else ...", Summary(content))
}

func TestSummary2(t *testing.T) {
	content := "<p>This is the first, but really, really long paragraph of the content.  I'm testing to see that we can still truncate to 200 characters even though the first paragraph says otherwise.  I wonder what else I'll have to say in order to make this truncate correctly?</p><p>Here's the second paragraph</p>"
	require.Equal(t, "This is the first, but really, really long paragraph of the content. I'm testing to see that we can still truncate to 200 characters even though the first paragraph says otherwise. I wonder what else ...", Summary(content))
}

// TestSummary_SpacesBetweenBlocks confirms that words on either side of a block or line break stay apart
func TestSummary_SpacesBetweenBlocks(t *testing.T) {

	cases := map[string]struct {
		input  string
		expect string
	}{
		"line break":       {"a<br>b", "a b"},
		"closed break":     {"a<br/>b<BR />c", "a b c"},
		"paragraphs":       {"<p>One</p><p>Two</p>", "One Two"},
		"paragraph styles": {`<p class="x">One</p><P>Two</P>`, "One Two"},
		"divisions":        {"<div>a</div><div>b</div>", "a b"},
		"list":             {"<ul><li>one</li><li>two</li></ul>after", "one two after"},
		"headings":         {"<h1>Title</h1><h6>Sub</h6>Body", "Title Sub Body"},
		"quote":            {"said<blockquote>hello</blockquote>then", "said hello then"},
		"table":            {"<table><tr><th>a</th><td>b</td></tr><tr><td>c</td></tr></table>", "a b c"},
		"rule":             {"above<hr>below", "above below"},
		"details":          {"<details><summary>More</summary>hidden</details>", "More hidden"},
	}

	for name, c := range cases {
		require.Equal(t, c.expect, Summary(c.input), name)
	}
}

// TestSummary_KeepsInlineMarkupTogether confirms that inline tags, such as the spans inside a
// Mastodon mention or a shortened link, never add a space inside a word
func TestSummary_KeepsInlineMarkupTogether(t *testing.T) {

	cases := map[string]struct {
		input  string
		expect string
	}{
		"mention": {
			input:  `<p><span class="h-card"><a href="https://example.com/@bob" class="u-url mention">@<span>bob</span></a></span> hi</p>`,
			expect: "@bob hi",
		},
		"shortened link": {
			input:  `<a href="https://example.com/long"><span class="invisible">https://</span><span class="ellipsis">example.com/lo</span><span class="invisible">ng</span></a>`,
			expect: "https://example.com/long",
		},
		"bold letter": {"<b>W</b>ord", "Word"},
		"near names":  {"<pre>a</pre><predicate>b</predicate><bdi>c</bdi><paragraph>d</paragraph>", "a bcd"},
	}

	for name, c := range cases {
		require.Equal(t, c.expect, Summary(c.input), name)
	}
}

// TestSummary_DecodesAndEscapesEntities confirms that every entity is decoded once, and that
// the result escapes &, <, and > so it can never become markup
func TestSummary_DecodesAndEscapesEntities(t *testing.T) {

	cases := map[string]struct {
		input  string
		expect string
	}{
		"named":           {"<p>Tom &amp; Jerry caf&eacute; it&#39;s&nbsp;here</p>", "Tom &amp; Jerry café it's here"},
		"numeric":         {"&#38; &#x26; &#128512; &quot;q&quot;", `&amp; &amp; 😀 "q"`},
		"bare ampersand":  {"Tom & Jerry", "Tom &amp; Jerry"},
		"encoded tag":     {"<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>", "&lt;script&gt;alert(1)&lt;/script&gt;"},
		"encoded entity":  {"&amp;lt;b&amp;gt;", "&amp;lt;b&amp;gt;"},
		"greater than":    {"6 &gt; 5", "6 &gt; 5"},
		"spaces":          {"a&nbsp;&nbsp;  b", "a b"},
		"unknown entity":  {"&zzz; x", "&amp;zzz; x"},
		"no semicolon":    {"&copy 2026 &notit;", "© 2026 ¬it;"},
		"no quote escape": {`"quoted" and 'single'`, `"quoted" and 'single'`},
	}

	for name, c := range cases {
		require.Equal(t, c.expect, Summary(c.input), name)
	}
}

// TestSummary_RemovesScriptsAndStyles confirms that the text inside a script or style element
// never reaches the summary, even when the element is never closed
func TestSummary_RemovesScriptsAndStyles(t *testing.T) {

	cases := map[string]struct {
		input  string
		expect string
	}{
		"both":           {"<style>p{color:red}</style><script>alert(1)</script>Hello", "Hello"},
		"attributes":     {`<script type="module">x()</script>a<style media="print">p{}</style>b`, "ab"},
		"upper case":     {"<SCRIPT>x()</SCRIPT>Hello", "Hello"},
		"multiple lines": {"<style>\np {\n color: red;\n}\n</style>Hello", "Hello"},
		"never closed":   {"Hello<script>alert(1)", "Hello"},
		"near names":     {"<scripts>a</scripts><styles>b</styles>", "ab"},
	}

	for name, c := range cases {
		require.Equal(t, c.expect, Summary(c.input), name)
	}
}

// TestSummary_CutsDecodedText confirms that the 200-character limit counts decoded characters,
// and that the cut never splits an entity
func TestSummary_CutsDecodedText(t *testing.T) {

	// An entity that straddles the limit is cut as one character, before it is escaped
	input := strings.Repeat("x", 197) + "&amp;more"
	require.Equal(t, strings.Repeat("x", 197)+"&amp;mo...", Summary(input))

	// Each "&amp;" counts as one character, not five
	input = strings.Repeat("&amp;", 250)
	require.Equal(t, strings.Repeat("&amp;", 200)+"...", Summary(input))

	// Exactly 200 decoded characters are kept whole
	input = strings.Repeat("&lt;", 200)
	require.Equal(t, strings.Repeat("&lt;", 200), Summary(input))
}
