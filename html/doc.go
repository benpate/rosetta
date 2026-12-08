// Package html converts between HTML and plain text, sanitizes untrusted
// markup, and extracts summaries from HTML documents.
//
// FromText escapes plain text into lightly-formatted HTML. ToText and
// ToSearchText strip markup back down to text, and Summary produces a short
// excerpt with no tags, escaped so that it is safe in an element's text.
// RemoveTags, RemoveAnchors, RemoveSpecialCharacters, and CollapseWhitespace
// handle the narrower cleanups, and IsHTML reports whether a string appears to
// contain markup at all.
//
// Minimal is the trust boundary. It is the only function here that sanitizes:
// a bluemonday policy built from its own allow-list of elements, attributes, and
// address schemes, with no id, class, or style attributes, and the one thing to
// run untrusted markup through before rendering it. Summary keeps no markup at
// all. Everything else in this package cleans or escapes without making any
// safety promise about tags that were already present.
package html
