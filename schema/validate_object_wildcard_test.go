package schema

import (
	"fmt"
	"strings"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// TestValidateObject_Wildcard_Normalize confirms that Normalize sanitizes a wildcard value
func TestValidateObject_Wildcard_Normalize(t *testing.T) {

	s := New(Object{Wildcard: String{Format: "html"}})
	value := mapof.Any{"bio": "<script>alert(1)</script><b>hello</b>"}

	rewrites, err := s.Normalize(&value)
	require.Nil(t, err)
	require.Equal(t, []string{"bio"}, rewrites)
	require.NotContains(t, value["bio"], "<script>")
	require.Contains(t, value["bio"], "hello")
}

// TestValidateObject_Wildcard_Validate confirms that Validate rejects a bad wildcard value
func TestValidateObject_Wildcard_Validate(t *testing.T) {

	s := New(Object{Wildcard: String{MaxLength: 5}})

	err := s.Validate(mapof.Any{"short": "abc"})
	require.Nil(t, err)

	err = s.Validate(mapof.Any{"long": "abcdefgh"})
	require.NotNil(t, err)
}

// TestValidateObject_Wildcard_DeclaredPropertyWins confirms that named properties skip the wildcard
func TestValidateObject_Wildcard_DeclaredPropertyWins(t *testing.T) {

	s := New(Object{
		Properties: ElementMap{"name": String{MaxLength: 100}},
		Wildcard:   String{MaxLength: 3},
	})

	value := mapof.Any{"name": "a longer name", "tag": "abc"}

	err := s.Validate(value)
	require.Nil(t, err)
}

// TestValidateObject_Wildcard_Nested confirms that nested wildcards reach the innermost value
func TestValidateObject_Wildcard_Nested(t *testing.T) {

	// The shape of a translation map: language, then field
	s := New(Object{Wildcard: Object{Wildcard: String{Format: "html"}}})
	value := mapof.Any{"pt-BR": mapof.Any{"summary": "<script>x</script>ok"}}

	rewrites, err := s.Normalize(&value)
	require.Nil(t, err)
	require.Equal(t, []string{"pt-BR.summary"}, rewrites)

	inner, ok := value["pt-BR"].(mapof.Any)
	require.True(t, ok)
	require.False(t, strings.Contains(inner["summary"].(string), "<script>"))
}

// TestValidateObject_Wildcard_IgnoresNonMaps confirms that the wildcard skips non-listable maps
func TestValidateObject_Wildcard_IgnoresNonMaps(t *testing.T) {

	s := New(Object{Wildcard: String{MaxLength: 3}})

	// declaredMap declares IsMap but has no Keys, so its keys cannot be listed
	err := s.Validate(declaredMap{"anything": "longer than three"})
	require.Nil(t, err)
}

// translationEntry is the shape of one language's translation: values a form may write, beside
// status that no schema lists.  It is held by value in a typed map, as Emissary will store it.
type translationEntry struct {
	Values mapof.Any
	Origin string
}

// GetPointer exposes only the values, so the status can never be reached through a schema
func (entry *translationEntry) GetPointer(name string) (any, bool) {
	if name == "values" {
		return &entry.Values, true
	}
	return nil, false
}

// translationSchema describes a translation map: language, then the translatable values,
// with content carrying its raw source and its rendered HTML
func translationSchema() Schema {
	return New(Object{Wildcard: Object{Properties: ElementMap{
		"values": Object{Properties: ElementMap{
			"summary": String{Format: "html"},
			"content": Object{Properties: ElementMap{
				"raw":  String{Format: "unsafe-any"},
				"html": String{Format: "html"},
			}},
		}},
	}}})
}

// TestValidateObject_Wildcard_StructEntry confirms that Normalize sanitizes values nested inside
// a struct held by value in a typed map, and leaves the struct's other fields alone
func TestValidateObject_Wildcard_StructEntry(t *testing.T) {

	value := mapof.Object[translationEntry]{
		"pt-BR": {Values: mapof.Any{"summary": "<script>x</script>resumo"}, Origin: "HUMAN"},
	}

	rewrites, err := translationSchema().Normalize(&value)
	require.Nil(t, err)
	require.Equal(t, []string{"pt-BR.values.summary"}, rewrites)

	entry := value["pt-BR"]
	require.Equal(t, "HUMAN", entry.Origin, "fields outside the schema are kept")
	require.NotContains(t, entry.Values["summary"], "<script>")
	require.Contains(t, entry.Values["summary"], "resumo")
}

// TestValidateObject_Wildcard_StructEntry_Content confirms that Normalize sanitizes rendered
// content HTML inside a translation, and keeps its raw source verbatim
func TestValidateObject_Wildcard_StructEntry_Content(t *testing.T) {

	value := mapof.Object[translationEntry]{
		"pt-BR": {Values: mapof.Any{
			"content": mapof.Any{"raw": "# <script>raw</script>", "html": "<script>y</script><p>corpo</p>"},
		}},
	}

	rewrites, err := translationSchema().Normalize(&value)
	require.Nil(t, err)
	require.Equal(t, []string{"pt-BR.values.content.html"}, rewrites)

	content, ok := value["pt-BR"].Values["content"].(mapof.Any)
	require.True(t, ok)
	require.Equal(t, "# <script>raw</script>", content["raw"], "unsafe-any keeps the raw source verbatim")
	require.NotContains(t, content["html"], "<script>")
	require.Contains(t, content["html"], "corpo")
}

// TestValidateObject_NamedNestedMap_Normalize confirms that Normalize can write a rewrite back
// into a map held by value beneath a named property
func TestValidateObject_NamedNestedMap_Normalize(t *testing.T) {

	s := New(Object{Properties: ElementMap{"content": Object{Properties: ElementMap{"html": String{Format: "html"}}}}})
	value := mapof.Any{"content": mapof.Any{"html": "<script>y</script><p>ok</p>"}}

	rewrites, err := s.Normalize(&value)
	require.Nil(t, err)
	require.Equal(t, []string{"content.html"}, rewrites)

	inner, ok := value["content"].(mapof.Any)
	require.True(t, ok)
	require.Equal(t, "<p>ok</p>", inner["html"])
}

// TestValidateObject_Wildcard_StructEntry_Validate confirms that Validate rejects unsafe values
// nested inside a struct held by value in a typed map
func TestValidateObject_Wildcard_StructEntry_Validate(t *testing.T) {

	value := mapof.Object[translationEntry]{
		"pt-BR": {Values: mapof.Any{"summary": "<script>x</script>resumo"}},
	}

	err := translationSchema().Validate(&value)
	require.NotNil(t, err)
}

// TestValidateObject_Wildcard_UnlistedKeysAreSkipped confirms that a key the schema does not
// list is neither checked nor removed, so a caller that stores one must sanitize it itself
func TestValidateObject_Wildcard_UnlistedKeysAreSkipped(t *testing.T) {

	s := New(Object{Wildcard: Object{Properties: ElementMap{"raw": String{Format: "unsafe-any"}}}})
	value := mapof.Any{"pt-BR": mapof.Any{"raw": "texto", "html": "<script>z</script>"}}

	rewrites, err := s.Normalize(&value)
	require.Nil(t, err)
	require.Empty(t, rewrites)

	inner, ok := value["pt-BR"].(mapof.Any)
	require.True(t, ok)
	require.Equal(t, "<script>z</script>", inner["html"])
}

// TestValidateObject_Wildcard_EmptyKey confirms that an empty key is validated as one key, and
// never replaces the whole document
func TestValidateObject_Wildcard_EmptyKey(t *testing.T) {

	s := New(Object{
		Properties: ElementMap{"name": String{}},
		Wildcard:   Object{Wildcard: String{MaxLength: 3}},
	})
	value := mapof.Any{"name": "Ben", "": mapof.Any{"k": "toolong"}}

	_, err := s.Normalize(&value)
	require.Nil(t, err)
	require.Equal(t, "Ben", value["name"])
	require.Equal(t, mapof.Any{"k": "too"}, value[""])
}

// TestValidateObject_Wildcard_DottedKey confirms that a key containing dots is one key, not a path
func TestValidateObject_Wildcard_DottedKey(t *testing.T) {

	s := New(Object{Wildcard: String{MaxLength: 10}})
	value := mapof.String{"mastodon.social": "123"}

	err := s.Validate(&value)
	require.Nil(t, err)
	require.Equal(t, mapof.String{"mastodon.social": "123"}, value)
}

// TestValidateObject_Wildcard_DottedKeyIsSanitized confirms that a dotted key is checked by the
// Wildcard, even when its first segment names a property, and is written back under its own key
func TestValidateObject_Wildcard_DottedKeyIsSanitized(t *testing.T) {

	s := New(Object{
		Properties: ElementMap{"a": Any{}},
		Wildcard:   String{Format: "html"},
	})
	value := mapof.Any{"a.b": "<script>alert(1)</script>ok"}

	rewrites, err := s.Normalize(&value)
	require.Nil(t, err)
	require.Equal(t, []string{"a.b"}, rewrites)
	require.NotContains(t, value["a.b"], "<script>")
	require.NotContains(t, value, "a", "the dotted key must not create a nested property")
}

// TestValidateObject_Wildcard_UnreadableValues confirms that a value the Wildcard cannot read is
// left alone, exactly as an unreadable named property of a map is
func TestValidateObject_Wildcard_UnreadableValues(t *testing.T) {

	s := New(Object{Wildcard: String{MaxLength: 4096}})

	newValue := func() mapof.Any {
		return mapof.Any{
			"null":  nil,
			"map":   map[string]any{"x": "y"},
			"list":  []any{"a", "b"},
			"lossy": 1.0 / 3.0,
			"int":   7,
		}
	}

	value := newValue()
	err := s.Validate(&value)
	require.Nil(t, err)
	require.Equal(t, newValue(), value)

	rewrites, err := s.Normalize(&value)
	require.Nil(t, err)
	require.Empty(t, rewrites)
	require.Equal(t, newValue(), value)
}

// TestValidateObject_Wildcard_RequiredUnreadableValue confirms that a required Wildcard still
// rejects a value it cannot read, as a required named property does
func TestValidateObject_Wildcard_RequiredUnreadableValue(t *testing.T) {

	s := New(Object{Wildcard: String{Required: true}})

	err := s.Validate(&mapof.Any{"list": []any{"a", "b"}})
	require.NotNil(t, err)
	require.Equal(t, "Property has the wrong type", derp.RootMessage(err))
}

// TestValidateObject_Wildcard_KeyStaysOutOfMessage confirms that a wildcard key, which comes
// from the data, is never built into the message, and is bounded in the details
func TestValidateObject_Wildcard_KeyStaysOutOfMessage(t *testing.T) {

	s := New(Object{Wildcard: String{Required: true}})
	longKey := strings.Repeat("k", maxPathLength+1)

	err := s.Validate(&mapof.Any{longKey: []any{"a", "b"}})
	require.NotNil(t, err)
	require.NotContains(t, derp.RootMessage(err), "k")
	require.NotContains(t, fmt.Sprintf("%+v", err), longKey)
}

// TestValidateObject_Wildcard_TypedMaps confirms that typed maps whose getters a scalar Wildcard
// cannot use are left alone, as they were before wildcard validation existed
func TestValidateObject_Wildcard_TypedMaps(t *testing.T) {

	err := New(Object{Wildcard: String{}}).Validate(&mapof.Object[string]{"a": "hello"})
	require.Nil(t, err)

	err = New(Object{Wildcard: Integer{}}).Validate(&mapof.Object[int]{"a": 1})
	require.Nil(t, err)

	err = New(Object{Wildcard: String{}}).Validate(&mapof.Template{"a": "hello"})
	require.Nil(t, err)
}

// keysAliasMap is a map whose Keys returns its own slice, as a caching map type might
type keysAliasMap struct {
	mapof.String
	keys []string
}

// Keys returns the map's own slice of keys, not a copy
func (m keysAliasMap) Keys() []string {
	return m.keys
}

// TestValidateObject_Wildcard_KeysNotModified confirms that listing wildcard keys does not
// reorder or overwrite the slice that Keys returns
func TestValidateObject_Wildcard_KeysNotModified(t *testing.T) {

	// The keys are out of order, so a sort in place would show
	value := keysAliasMap{String: mapof.String{"a": "1", "b": "2", "c": "3"}, keys: []string{"c", "b", "a"}}
	s := New(Object{Properties: ElementMap{"a": String{}}, Wildcard: String{}})

	err := s.Validate(&value)
	require.NoError(t, err)
	require.Equal(t, []string{"c", "b", "a"}, value.keys)
}
