package html

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestToText_DecodesEveryEntity confirms that ToText and ToSearchText decode named and numeric
// entities, and do not fold typographic characters to ASCII.
func TestToText_DecodesEveryEntity(t *testing.T) {

	input := "It&#8217;s caf&eacute; &copy; &#x2014; &rsquo;"
	expected := "It\u2019s caf\u00e9 \u00a9 \u2014 \u2019"

	require.Equal(t, expected, ToText(input))
	require.Equal(t, expected, ToSearchText(input))

	// An entity that is not recognized is left as written
	require.Equal(t, "&bogus; & more", ToText("&bogus; &amp; more"))
}

// TestToText_DecodesOnce confirms that text an entity decodes to is not decoded again, and
// that an escaped tag stays text.
func TestToText_DecodesOnce(t *testing.T) {

	require.Equal(t, "&lt;b&gt;", ToText("&amp;lt;b&amp;gt;"))
	require.Equal(t, "&lt;b&gt;", ToSearchText("&amp;lt;b&amp;gt;"))

	require.Equal(t, "<b>bold</b>", ToText("&lt;b&gt;bold&lt;/b&gt;"))
	require.Equal(t, "<b>bold</b>", ToSearchText("&lt;b&gt;bold&lt;/b&gt;"))
}

// TestToText_DropsHiddenContent confirms that ToText and ToSearchText drop the content of script
// and style elements, closed or not.
func TestToText_DropsHiddenContent(t *testing.T) {

	inputs := map[string]string{
		"script":          "Hello<script>var a=1;</script>",
		"script attrs":    `Hello<SCRIPT type="text/javascript">var a=1;</SCRIPT >`,
		"style":           "Hello<style>p{color:red}</style>",
		"unclosed script": "Hello<script>var a=1;",
		"unclosed style":  "Hello<style>p{color:red}",
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, "Hello", ToText(input))
			require.Equal(t, "Hello", ToSearchText(input))
		})
	}

	// An element whose name only begins with "script" is not hidden
	require.Equal(t, "Hello World", ToText("Hello <scripted>World</scripted>"))
}

// TestToText_NonBreakingSpace confirms that a non-breaking space, written as an entity or as
// the character, becomes a plain space, so content made only of them trims to nothing.
func TestToText_NonBreakingSpace(t *testing.T) {

	require.Equal(t, "\n\n", ToText("<p>&nbsp;&#160;\u00a0</p>"))
	require.Equal(t, "a b", ToText("a&nbsp;b"))
	require.Equal(t, "a b", ToSearchText("a\u00a0b"))
}
