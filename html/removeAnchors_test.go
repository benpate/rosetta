package html

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/require"
)

// anchorCase is one input to RemoveAnchors, and the output it must give
type anchorCase struct {
	name     string
	input    string
	expected string
}

// anchorCases lists every shape of anchor that RemoveAnchors must handle.  It is also the seed
// corpus for FuzzRemoveAnchors.
var anchorCases = []anchorCase{

	// Inputs that a pattern matching <a>...</a> as one unit got wrong
	{"nested", `<a href="x">outer <a href="y">inner</a> tail</a>`, `outer inner tail`},
	{"nested three deep", `<a>1<a>2<a>3</a>4</a>5</a>`, `12345`},
	{"unclosed", `<a href="javascript:alert(1)" onclick="x">click`, `click`},
	{"unclosed after closed", `<a href="x">one</a><a href="y">two`, `onetwo`},
	{"closing only", `text</a> more`, `text more`},
	{"closing before opening", `</a>text<a>`, `text`},
	{"> in double quotes", `<a href="x>y">t</a>`, `t`},
	{"> in single quotes", `<a href='x>y'>t</a>`, `t`},
	{"slash after name", `<a/href="x">slash</a>`, `slash`},

	// Inputs that a pattern matching each tag, with quotes in pairs, got wrong
	{"stray quote before href", `<a " href="javascript:alert(1)">click</a>`, `click`},
	{"stray single quote before href", `<a ' href="javascript:alert(1)">click</a>`, `click`},
	{"apostrophe in unquoted value", `<a title=it's href="x">y</a>`, `y`},
	{"quote in unquoted value", `<a href=/?q="x>y</a>`, `y`},
	{"quote after slash", `<a/'>y</a>`, `y`},
	{"quote ends a name", `<a href">y</a>`, `y`},
	{"= in unquoted value", `<a href=x="y>z</a>`, `z`},
	{"= with no name", `<a ="x>y</a>`, `y`},
	{"= with no name after slash", `<a/="x>y</a>`, `y`},

	// Inputs that earlier drafts of the scan got wrong
	{"odd tag name", `<a<a>>`, `<a<a>>`},
	{"odd tag name, then anchor", `<b<a><a href="x">y</a>`, `<b<a>y`},
	{"rejoined opening tag", `<<a>a href="javascript:alert(1)">click`, `&lt;a href="javascript:alert(1)">click`},
	{"rejoined closing tag", `</<a>a>`, `&lt;/a>`},
	{"rejoined script", `<<a>script>alert(1)`, `&lt;script>alert(1)`},
	{"rejoined across two tags", `<<a></a>a>`, `&lt;a>`},
	{"rejoined slash", `<<a>/<a>a>`, `&lt;/a>`},
	{"rejoined twice", `<<<a>a>`, `<&lt;a>`},
	{"never ends, no >", `see <a href="x" onclick="y" `, `see &lt;a href="x" onclick="y" `},
	{"never ends, open quote", `<a href="x>text</a>`, `&lt;a href="x>text&lt;/a>`},
	{"never ends, open single quote", `<a href='x>text</a>`, `&lt;a href='x>text&lt;/a>`},
	{"never ends, later anchor", `<a href="x><a href='y'>z</a>`, `&lt;a href="x>&lt;a href='y'>z&lt;/a>`},
	{"never ends, name only", `text <a`, `text &lt;a`},
	{"never ends, closing name only", `text </a`, `text &lt;/a`},
	{"never ends, after =", `<a href=`, `&lt;a href=`},
	{"never ends, after a removed tag", `<a>x</a><a href="y`, `x&lt;a href="y`},
	{"never ends, after <", `<<a `, `&lt;&lt;a `},

	// Attributes
	{"no attributes", `<a>t</a>`, `t`},
	{"no value", `<a download>t</a>`, `t`},
	{"many attributes", `<a href="x" class='y' rel=nofollow download>t</a>`, `t`},
	{"quoted value after unquoted value", `<a class=x title="y>z">t</a>`, `t`},
	{"slash in unquoted value, then a quote", `<a href=x/y="z>t</a>`, `t`},
	{"slash between name and =", `<a href/="x>t</a>`, `t`},
	{"attributes with no space between", `<a href="x"class="y">t</a>`, `t`},
	{"spaces around =", `<a href = "x>y" >t</a>`, `t`},
	{"lines around =", "<a href\n=\n'x>y'>t</a>", `t`},
	{"empty value", `<a href="">t</a>`, `t`},
	{"missing value", `<a href=>t</a>`, `t`},
	{"other quote in value", `<a title="it's > that" name='"'>t</a>`, `t`},
	{"tag in value", `<a title="<b>bold</b>">t</a>`, `t`},
	{"anchor in value", `<a title="<a href='y'>">t</a>`, `t`},
	{"slashes in unquoted value", `<a href=https://example.com/a/>t</a>`, `t`},
	{"self-closing", `<a href="x"/>t`, `t`},
	{"self-closing, no attributes", `<a/>t`, `t`},
	{"closing tag with attributes", `<a>t</a href="x>y">u`, `tu`},
	{"closing tag with slash", `<a>t</a/>u`, `tu`},
	{"entities in value", `<a href="?a=1&amp;b=2">t</a>`, `t`},
	{"multibyte value", `<a title="日本語>é">t</a>`, `t`},
	{"invalid UTF-8 value", "<a title=\"\xff>\xfe\">t</a>", `t`},

	// Letter case, spaces, and lines
	{"upper case", `<A HREF="x">T</A>`, `T`},
	{"tab after name", "<a\thref=x>t</a\t>", `t`},
	{"line after name", "<a\nhref=x\n>t</a\n>", `t`},
	{"carriage return after name", "<a\rhref=x\r>t</a\r>", `t`},
	{"form feed after name", "<a\fhref=x\f>t</a\f>", `t`},

	// Everything that is not an anchor is kept
	{"empty", ``, ``},
	{"plain text", `Regular text`, `Regular text`},
	{"other tags", `<p class="a">b <br/> <i>c</i></p>`, `<p class="a">b <br/> <i>c</i></p>`},
	{"names beginning with a", `<abbr>a</abbr><article>b</article><aside>c</aside><audio></audio><a1>`, `<abbr>a</abbr><article>b</article><aside>c</aside><audio></audio><a1>`},
	{"custom element", `<a-b href="x">t</a-b>`, `<a-b href="x">t</a-b>`},
	{"namespaced element", `<a:b>t</a:b>`, `<a:b>t</a:b>`},
	{"null in name", "<a\x00>t", "<a\x00>t"},
	{"vertical tab is not a space", "<a\v>t", "<a\v>t"},
	{"space before name", `< a href="x">t`, `< a href="x">t`},
	{"space before closing name", `</ a>t`, `</ a>t`},
	{"escaped anchor", `&lt;a href="x"&gt;t&lt;/a&gt;`, `&lt;a href="x"&gt;t&lt;/a&gt;`},
	{"comparison", `1 < 2 > 1 <= 3`, `1 < 2 > 1 <= 3`},
	{"ends with <", `text <`, `text <`},
	{"ends with </", `text </`, `text </`},
	{"empty tags", `<></>`, `<></>`},
	{"other tag never ends", `text <b title="x`, `text <b title="x`},
	{"lone quotes", `"it's" <b>"</b>`, `"it's" <b>"</b>`},

	// The text around an anchor is kept as it is
	{"all other content", ` <b>x</b> <a href="#"> y <i>z</i> </a> é <img src="w">`, ` <b>x</b>  y <i>z</i>  é <img src="w">`},
	{"multibyte text", `日本<a href="x">語</a>é`, `日本語é`},
	{"invalid UTF-8 text", "\xff<a>\xfe</a>\xff", "\xff\xfe\xff"},
	{"image link", `<a href="x"><img src="y>z"></a>`, `<img src="y>z">`},
	{"adjacent", `<a>1</a><a>2</a><a>3</a>`, `123`},
	{"only tags", `<a><a></a></a>`, ``},
	{"after > text", `5 > 4 <a>x</a>`, `5 > 4 x`},
	{"< with a space before the tag", `1 < <a>2</a>`, `1 < 2`},

	// Known limits, listed in README.md: context outside the tag is not read
	{"in a comment", `<!-- <a href="x">c</a> -->`, `<!-- c -->`},
	{"in a script", `<script>s = "<a href='x'>y</a>"</script>`, `<script>s = "y"</script>`},
	{"in another tag's attribute", `<b title="<a href='x'>">t</b>`, `<b title="">t</b>`},
	{"open quote in a comment", `<!-- <a href=" --><a href=x>link</a>`, `<!-- &lt;a href=" -->&lt;a href=x>link&lt;/a>`},
}

// TestRemoveAnchors_Cases checks the output for every case, and that a second pass changes nothing
func TestRemoveAnchors_Cases(t *testing.T) {

	for _, test := range anchorCases {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.expected, RemoveAnchors(test.input))
			requireNoAnchors(t, test.input)
		})
	}
}

// TestRemoveAnchors_InsidePage places each output in a page, where a tag left open would take
// its end from the markup that follows
func TestRemoveAnchors_InsidePage(t *testing.T) {

	for _, test := range anchorCases {
		for _, after := range []string{`</div>`, `"></div>`, `'></div>`} {
			page := `<div>` + RemoveAnchors(test.input) + after
			require.False(t, hasLiveAnchor(page), "%s: %q", test.name, page)
		}
	}
}

// TestRemoveAnchors_Truncated cuts every case at every byte, because an excerpt can end anywhere
func TestRemoveAnchors_Truncated(t *testing.T) {

	for _, test := range anchorCases {
		for length := range len(test.input) {
			requireNoAnchors(t, test.input[:length])
		}
	}
}

// TestRemoveAnchors_KeepsAllOtherContent builds documents from known pieces, so the expected
// output is known without a second parser: every piece that is not an anchor tag, in order
func TestRemoveAnchors_KeepsAllOtherContent(t *testing.T) {

	anchorTags := []string{
		`<a>`, `</a>`, `<A HREF="x">`, `</A >`, `<a href="x>y">`, `<a href='"'>`, `<a/>`,
		`<a " x>`, `<a title=it's>`, "<a\nhref = 'x>'\n>", `<a href=x="y>`, `<a ="x>`, `<a/'>`,
	}

	others := []string{
		`text`, ` `, "\n", `<b>`, `</b>`, `<br/>`, `<abbr title="x>y">`, `&lt;a&gt;`, `"`, `'`,
		`=`, `/`, `>`, `a`, `é日本`, `5 < 6`, `<img src='a>b'>`, "\xff",
	}

	random := rand.New(rand.NewSource(1)) // #nosec G404 -- repeatable test data

	for range 20_000 {

		var input, expected strings.Builder

		for range 1 + random.Intn(12) {

			if random.Intn(2) == 0 {
				input.WriteString(anchorTags[random.Intn(len(anchorTags))])
				continue
			}

			other := others[random.Intn(len(others))]
			input.WriteString(other)
			expected.WriteString(other)
		}

		require.Equal(t, expected.String(), RemoveAnchors(input.String()), "input: %q", input.String())
	}
}

// TestRemoveAnchors_Fragments joins the pieces of broken tags in random order, and requires that
// no anchor survives
func TestRemoveAnchors_Fragments(t *testing.T) {

	fragments := []string{
		`<a`, `</a`, `<b`, `<`, `>`, `"`, `'`, `=`, ` `, `/`, `a`, `A`, `x`, `href`, "\n",
		`<a>`, `</a>`, `&lt;`, `<!--`, `-->`, `<!`, `<?`, `<script>`, `</script>`, `<textarea>`,
		`</textarea>`, `<title>`, `</title>`, `<style>`, `</style>`, `é`, "\x00", "\xff",
	}

	random := rand.New(rand.NewSource(1)) // #nosec G404 -- repeatable test data

	for range 40_000 {

		var input strings.Builder

		for range 2 + random.Intn(16) {
			input.WriteString(fragments[random.Intn(len(fragments))])
		}

		requireNoAnchors(t, input.String())
	}
}

// TestRemoveAnchors_LinearTime runs large hostile inputs, any of which would take minutes if the
// scan ever returned to text that it had already read
func TestRemoveAnchors_LinearTime(t *testing.T) {

	const repeats = 100_000

	units := []string{
		`<`, `</`, `<a`, `<a `, `<a b="`, `<a b="x>`, `<a b='"`, `<a><`, `<a>`, `<<a>`, `<a/`, `<b `, `<a b=`,
	}

	for _, unit := range units {
		for _, ending := range []string{``, `>`, `">`, `<a href="`} {

			input := strings.Repeat(unit, repeats) + ending
			start := time.Now()
			RemoveAnchors(input)
			require.Less(t, time.Since(start), 5*time.Second, "unit %q, ending %q", unit, ending)
		}
	}
}

// TestRemoveAnchors_Allocations requires no allocation for text without an anchor, and one for
// text with any number of them
func TestRemoveAnchors_Allocations(t *testing.T) {

	plain := strings.Repeat(`<p>Some <b>bold</b> text.</p>`, 100)
	require.Zero(t, testing.AllocsPerRun(100, func() { RemoveAnchors(plain) }))

	linked := strings.Repeat(`<p>Some <a href="x">linked</a> text.</p>`, 100)
	require.LessOrEqual(t, testing.AllocsPerRun(100, func() { RemoveAnchors(linked) }), 1.0)
}

// FuzzRemoveAnchors requires that no anchor survives in any input, that a second pass changes
// nothing, and that text with no anchor in it is returned as it was
func FuzzRemoveAnchors(f *testing.F) {

	for _, test := range anchorCases {
		f.Add(test.input)
	}

	f.Fuzz(func(t *testing.T, input string) {

		requireNoAnchors(t, input)

		if lower := strings.ToLower(input); !strings.Contains(lower, "<a") && !strings.Contains(lower, "</a") {
			require.Equal(t, input, RemoveAnchors(input))
		}
	})
}

// BenchmarkRemoveAnchors measures a post with links, and one without
func BenchmarkRemoveAnchors(b *testing.B) {

	inputs := map[string]string{
		"links":   strings.Repeat(`<p>Some <a href="https://example.com/a?b=c" rel="nofollow">linked</a> text.</p>`, 25),
		"nolinks": strings.Repeat(`<p>Some <b class="c">bold</b> and ordinary text.</p>`, 40),
	}

	for name, input := range inputs {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				RemoveAnchors(input)
			}
		})
	}
}

// requireNoAnchors requires that an HTML parser finds no anchor in the output of RemoveAnchors,
// and that a second pass has nothing left to remove
func requireNoAnchors(t *testing.T, input string) {
	t.Helper()

	result := RemoveAnchors(input)

	if hasLiveAnchor(result) {
		t.Fatalf("RemoveAnchors(%q) = %q, which still contains an anchor", input, result)
	}

	if again := RemoveAnchors(result); again != result {
		t.Fatalf("RemoveAnchors(%q) = %q, and a second pass gives %q", input, result, again)
	}
}

// anchorsOnly is a sanitizer that keeps anchor tags and removes every other tag
var anchorsOnly = newAnchorsOnly()

// newAnchorsOnly builds the anchorsOnly sanitizer
func newAnchorsOnly() *bluemonday.Policy {
	policy := bluemonday.NewPolicy()
	policy.AllowElements("a")
	policy.AllowNoAttrs().OnElements("a")
	return policy
}

// hasLiveAnchor returns TRUE if an HTML parser finds an anchor tag in the value.  It shares no
// code with RemoveAnchors, so the two cannot make the same mistake.
func hasLiveAnchor(value string) bool {
	return strings.Contains(anchorsOnly.Sanitize(value), "<a")
}

// TestHasLiveAnchor confirms that the check above sees the anchors it is there to find
func TestHasLiveAnchor(t *testing.T) {

	for _, live := range []string{
		`<a>`, `<a href="x">y</a>`, `<A HREF=x>`, `<a " href="x">`, `<a title=it's href="x">`, `<a/'>`,
	} {
		require.True(t, hasLiveAnchor(live), live)
	}

	for _, inert := range []string{
		``, `text`, `<b>x</b>`, `&lt;a&gt;`, `<!-- <a> -->`, `<a<a>`, `<abbr>`, `<a href="x>`,
	} {
		require.False(t, hasLiveAnchor(inert), inert)
	}
}
