# html

Utilities for manipulating HTML content: `FromText` (plain text → lightly-formatted, escaped HTML), `ToText`/`ToSearchText` (strip markup back to text), `Minimal` (sanitize to a small allow-list of tags), `Summary` (a short plain-text excerpt), `RemoveTags`/`RemoveAnchors`/`RemoveSpecialCharacters`, `CollapseWhitespace`, and `IsHTML`. Part of [rosetta](../README.md).

[![Go Reference](https://pkg.go.dev/badge/github.com/benpate/rosetta/html.svg)](https://pkg.go.dev/github.com/benpate/rosetta/html)

## What matters here

- **`FromText` escapes `&` FIRST, before the other entity replacements.** Order is important: escaping `<`/`>`/`"`/`'` introduces `&…;` entities, so if `&` were escaped after them it would double-escape those entities into `&amp;lt;`. Don't reorder the `ReplaceAll` chain in `fromText.go`.
- **`Minimal` is the only sanitizer, and it is the trust boundary for untrusted markup.** It is built from `bluemonday.NewPolicy()` with the allow-list below, not from bluemonday's `UGCPolicy`, because UGC keeps `id` on every element and bluemonday cannot remove an attribute once a policy allows it. Widen the list with care, and treat anything *not* passed through `Minimal` as unsanitized. `FromText` only escapes; it does not sanitize existing tags.
- **`Summary` truncates by RUNE, not byte (200 runes + ellipsis).** It strips tags and collapses whitespace first, then cuts on a rune boundary, so the cut never lands mid-multibyte-character. The rune-boundary behavior is fuzz-tested — keep `FuzzSummary` green when changing the truncation.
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
