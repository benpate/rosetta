package html

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestMinimal_KeepsTheAllowList confirms that every allowed element and attribute passes through unchanged
func TestMinimal_KeepsTheAllowList(t *testing.T) {

	for _, input := range []string{
		"<p>p</p>",
		"<br>",
		"<hr>",
		"<div>d</div>",
		"<span>s</span>",
		"<pre>pre</pre>",
		"<blockquote>q</blockquote>",
		"<h1>1</h1><h2>2</h2><h3>3</h3><h4>4</h4><h5>5</h5><h6>6</h6>",
		"<b>b</b><strong>s</strong><i>i</i><em>e</em><u>u</u><s>s</s><del>d</del>",
		"<code>c</code>",
		"H<sub>2</sub>O and E=mc<sup>2</sup>",
		"<ruby>漢<rp>(</rp><rt>kan</rt><rp>)</rp></ruby>",
		"<ul><li>u</li></ul>",
		`<ol start="3"><li value="5">o</li></ol>`,
		"<figure><figcaption>caption</figcaption></figure>",
		`<p lang="ja">こんにちは</p>`,
		`<span lang="en-US">hello</span>`,
		`<img src="https://example.com/photo.png" alt="A photo" width="640" height="50%">`,
	} {
		require.Equal(t, input, Minimal(input))
	}
}

// TestMinimal_RemovesAttributes confirms that no element keeps an id, class, style, title,
// dir, or event attribute, so a remote post cannot capture the page's htmx targets
func TestMinimal_RemovesAttributes(t *testing.T) {

	cases := map[string]struct {
		input  string
		expect string
	}{
		"paragraph": {
			input:  `<p id="modal-window" class="h-entry" style="color:red" title="t" dir="rtl" onclick="x()" lang="ja">x</p>`,
			expect: `<p lang="ja">x</p>`,
		},
		"id":                 {`<div id="htmx-response-message">x</div>`, `<div>x</div>`},
		"class":              {`<span class="invisible">https://</span>`, `<span>https://</span>`},
		"lang too short":     {`<p lang="x">x</p>`, `<p>x</p>`},
		"lang with a space":  {`<p lang="en US">x</p>`, `<p>x</p>`},
		"list type":          {`<ol type="a" reversed><li type="i">x</li></ol>`, `<ol><li>x</li></ol>`},
		"list start as text": {`<ol start="three"><li value="-">x</li></ol>`, `<ol><li>x</li></ol>`},
		"blockquote cite":    {`<blockquote cite="https://example.com/">q</blockquote>`, `<blockquote>q</blockquote>`},
		"image extras": {
			input:  `<img src="https://example.com/p.png" align="left" usemap="#m" class="c" id="i" style="s" title="t" onerror="x()">`,
			expect: `<img src="https://example.com/p.png">`,
		},
		"image size as text": {`<img src="https://example.com/p.png" width="wide">`, `<img src="https://example.com/p.png">`},
	}

	for name, c := range cases {
		require.Equal(t, c.expect, Minimal(c.input), name)
	}
}

// TestMinimal_Links confirms that absolute web and mail links are kept with rel="nofollow
// noreferrer", and that every other address leaves only the link's text
func TestMinimal_Links(t *testing.T) {

	kept := map[string]struct {
		input  string
		expect string
	}{
		"https":  {`<a href="https://example.com/x">x</a>`, `<a href="https://example.com/x" rel="nofollow noreferrer">x</a>`},
		"http":   {`<a href="http://example.com/">x</a>`, `<a href="http://example.com/" rel="nofollow noreferrer">x</a>`},
		"mailto": {`<a href="mailto:someone@example.com">x</a>`, `<a href="mailto:someone@example.com" rel="nofollow noreferrer">x</a>`},
		"upper-case scheme": {
			input:  `<a href="HTTPS://example.com/">x</a>`,
			expect: `<a href="https://example.com/" rel="nofollow noreferrer">x</a>`,
		},
		"mention": {
			input:  `<a href="https://example.com/@bob" class="u-url mention" target="_blank" rel="me">@bob</a>`,
			expect: `<a href="https://example.com/@bob" rel="nofollow noreferrer">@bob</a>`,
		},
	}

	for name, c := range kept {
		require.Equal(t, c.expect, Minimal(c.input), name)
	}

	for _, href := range []string{
		"/@me/settings",
		"settings",
		"#top",
		"?q=1",
		"//example.com/x",
		"https:/@me/settings",
		"https:settings",
		"http://:80/",
		"javascript:alert(1)",
		"JaVaScRiPt:alert(1)",
		"data:text/html,x",
		"vbscript:x",
		"ftp://example.com/",
		"gemini://example.com/",
		"https://example.com/a b",
		"",
	} {
		result := Minimal(`<a href="` + href + `">text</a>`)
		require.Equal(t, "text", CollapseWhitespace(result), href)
	}
}

// TestMinimal_Images confirms that an image whose address is refused loads nothing, and keeps
// only its alt text when it has one
func TestMinimal_Images(t *testing.T) {

	for _, input := range []string{
		`<img src="/local.png">`,
		`<img src="//example.com/p.png">`,
		`<img src="https:/local.png">`,
		`<img src="data:image/png;base64,AAAA">`,
		`<img src="javascript:alert(1)">`,
		`<img src="mailto:someone@example.com" onerror="x()">`,
	} {
		require.Empty(t, CollapseWhitespace(Minimal(input)), input)
	}

	require.Equal(t, `<img alt="A photo">`, Minimal(`<img src="/local.png" alt="A photo">`))
	require.Equal(t, `<img alt="A photo">`, Minimal(`<img alt="A photo">`))
}

// TestMinimal_RemovesElements confirms that elements outside the allow-list are reduced to
// their text, and that the text of scripts, styles, and frames is removed with them
func TestMinimal_RemovesElements(t *testing.T) {

	cases := map[string]struct {
		input  string
		expect string
	}{
		"table":   {"<table><caption>c</caption><tr><th>h</th><td>d</td></tr></table>", "c h d"},
		"details": {"<details open><summary>s</summary>hidden</details>", "s hidden"},
		"image map": {
			input:  `<map name="m"><area href="https://example.com/" coords="0,0,1,1" alt="a"></map>`,
			expect: "",
		},
		"bdo":        {`<bdo dir="rtl">abc</bdo>`, "abc"},
		"bdi":        {`<bdi dir="rtl">abc</bdi>`, "abc"},
		"sections":   {"<article>a</article><aside>b</aside><section>c</section><hgroup>d</hgroup>", "a b c d"},
		"definition": {"<dl><dt>t</dt><dd>d</dd></dl>", "t d"},
		"phrases":    {`<abbr title="x">a</abbr><cite>b</cite><mark>c</mark><q cite="https://example.com/">d</q>`, "a b c d"},
		"more":       {`<small>a</small><ins>b</ins><time datetime="2026-12-07">c</time><meter value="1">d</meter>`, "a b c d"},
		"script":     {"<script>alert(1)</script>after", "after"},
		"style":      {"<style>p{color:red}</style>after", "after"},
		"iframe":     {`<iframe src="https://example.com/"></iframe>after`, "after"},
		"form":       {`<form action="https://example.com/"><input name="x" value="v"><button>b</button></form>`, "b"},
		"svg":        {`<svg onload="x()"><text>t</text></svg>`, "t"},
	}

	for name, c := range cases {
		result := Minimal(c.input)
		require.NotContains(t, result, "<", name)
		require.Equal(t, c.expect, CollapseWhitespace(result), name)
	}
}

// TestMinimal_SpacesWhereTagsAreRemoved confirms that removing a tag never joins the words on either side
func TestMinimal_SpacesWhereTagsAreRemoved(t *testing.T) {
	require.Equal(t, "a b", CollapseWhitespace(Minimal("<table><tr><td>a</td><td>b</td></tr></table>")))
	require.Equal(t, "Intro <h2>Title</h2> More", CollapseWhitespace(Minimal("Intro<section><h2>Title</h2></section>More")))
}
