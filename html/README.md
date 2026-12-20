# html

Utilities for manipulating HTML content: `FromText` (plain text → lightly-formatted, escaped HTML), `ToText`/`ToSearchText` (strip markup back to text), `Minimal` (sanitize to a small allow-list of tags), `Summary` (a short excerpt with no tags, escaped for HTML), `RemoveTags`/`RemoveAnchors`/`RemoveSpecialCharacters`, `CollapseWhitespace`, and `IsHTML`. Part of [rosetta](../README.md).

[![Go Reference](https://pkg.go.dev/badge/github.com/benpate/rosetta/html.svg)](https://pkg.go.dev/github.com/benpate/rosetta/html)

## What matters here

- **`FromText` escapes `&` FIRST, before the other entity replacements.** Order is important: escaping `<`/`>`/`"`/`'` introduces `&…;` entities, so if `&` were escaped after them it would double-escape those entities into `&amp;lt;`. Don't reorder the `ReplaceAll` chain in `fromText.go`.
- **`Minimal` is the only sanitizer, and it is the trust boundary for untrusted markup.** It is built from `bluemonday.NewPolicy()` with the allow-list below, not from bluemonday's `UGCPolicy`, because UGC keeps `id` on every element and bluemonday cannot remove an attribute once a policy allows it. Widen the list with care, and treat anything *not* passed through `Minimal` as unsanitized. `FromText` only escapes; it does not sanitize existing tags.
- **`Summary` returns HTML, not plain text: an excerpt with no tags, whose `&`, `<`, and `>` are escaped.** Its callers render it as HTML. Emissary's inbox casts the `summary` template helper with `html`, and atlas publishes it as an ActivityPub `summary`, so decoding it to plain text would turn `&lt;script&gt;` into a live tag. The order of its steps matters:
  - It drops the content of `script` and `style` elements, and puts a space where a block tag such as `p`, `br`, or `li` was. Inline tags get no space, because one would split Mastodon's mentions and shortened links.
  - It decodes entities only after the tags are gone, so `&lt;b&gt;` stays text.
  - It cuts the decoded text at 200 runes plus `...` and escapes last, so the limit counts what a reader sees, and the cut never splits an entity or a multi-byte character.

  `TestSummary_*` pins each step, and `FuzzSummary` checks the length and that the result is escaped exactly once.
- **`ToText` and `ToSearchText` return plain text, not HTML.** Both drop the content of `script` and `style` elements, remove the tags, and then decode every entity once with the standard library, so `&lt;b&gt;` comes back as the text `<b>`. A caller that renders the result as HTML must escape it. Typographic characters are kept (`&rsquo;` is `’`, not `'`), and a non-breaking space becomes a plain space, so content made only of `&nbsp;` trims to nothing. `RemoveSpecialCharacters` still decodes only its fixed table and folds to ASCII; neither function calls it.
- **`RemoveTags` removes what a browser reads as markup, and keeps the rest as text.** This changed after v0.58.0, which removed every `<` and `>`, along with everything a bare one appeared to open or close. That also changes the `text` and `no-html` schema formats and the `textOnly` template helper, which are built on it:
  - A tag opens at `<` followed by a letter, `/`, `!`, or `?`, and ends at the first `>` outside a quoted attribute value. A comment ends at `-->`. A tag or comment left open drops the rest of the string.
  - A `<` or `>` that opens nothing is kept, so `"NYT > Top Stories"` and `"5 < 6"` pass through unchanged.
  - A kept `<` is always followed by a printable character, whitespace, or the end of the string. A `<` before a tag that was removed, a control character, or an invalid byte is dropped, so that neither removing a tag nor a later step that deletes such characters can join a `<` to what follows it. `<<x>script>` becomes `script>`.
  - `ToText` and `ToSearchText` strip tags through `RemoveTags`, so all three agree about what is markup.
- **The text-stripping functions are fuzzed against malformed input** (`FuzzFromText`, `FuzzRemoveTags`, `FuzzCollapseWhitespace`, `FuzzHTMLDecoders`). When changing any parsing/stripping path, run the fuzzers — they guard against panics and decode mismatches on garbage HTML.

## What `Minimal` keeps

The list is close to the one Mastodon applies to remote posts (`MASTODON_STRICT`), plus a few elements that blog posts use. Emissary renders federated posts through it, by way of rosetta's `htmlMinimal` template function.

- **Elements:** `p br hr div span pre blockquote`, `h1` to `h6`, `b strong i em u s del code sub sup`, `ruby rt rp`, `ul ol li`, `figure figcaption`, `a`, and `img`. Any other element is removed and its text is kept, except elements such as `script`, `style`, and `iframe`, whose content is removed with them.
- **Attributes:** `lang` on any element, `href` on `a`, `src alt width height` on `img`, `start` on `ol`, and `value` on `li`. There is no `id`, `class`, `style`, `title`, or `dir`. An `id` could capture one of the page's own htmx targets, and `class` and `style` would let a post restyle the page.
- **Addresses:** a link must be an absolute `http`, `https`, or `mailto` address, and an image an absolute `http` or `https` one. A web address must name a host, which also refuses `https:/path`. A relative link in a remote post resolves against the reader's server, never the author's, so the `<a>` is removed and its text stays. An image whose address is refused loads nothing and keeps only its `alt` text.
- **Links get `rel="nofollow noreferrer"` and never a `target`.** A template that opens links in a new tab adds the `target` itself.
- **Headings are kept,** where Mastodon turns them into bold paragraphs, because bluemonday cannot rename an element.
- **A space is added wherever a tag is removed,** so table cells and other removed blocks do not run together. An inline element removed mid-word, such as `<mark>`, leaves a space in that word.

`TestMinimal_*` in `minimal_test.go` pins each rule. `FuzzMinimal_KeepsOnlyTheAllowList` checks every tag in the output against a separate copy of this list, so a change to the policy must change both.
