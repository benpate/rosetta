# schema

A fast, minimal subset of [JSON-Schema](http://json-schema.org). It unmarshals a schema from JSON, validates values against Array/Boolean/Integer/Number/Object/String element types (with custom string [formats](./format/)), and reads/writes data through a schema by dotted path (such as `child.name` or `tags.0`). This is the heart of [rosetta](../README.md) — the engine that lets dynamic data (form inputs, CMS records) be typed and validated at runtime. If you need a complete, rigorous JSON-Schema implementation, use another tool.

[![Go Reference](https://pkg.go.dev/badge/github.com/benpate/rosetta/schema.svg)](https://pkg.go.dev/github.com/benpate/rosetta/schema)

**Included:** unmarshal-from-JSON, the six element-type validators, custom `Format` rules, and a happy API for walking the schema tree and getting/setting data by path. **Left out:** `$ref` references and loading remote schemas by URI.

## How data access works

Schema does not reflect over your structs. Instead, the data structure must implement Getter/Setter interfaces so schema has a type-safe path to its values. [mapof](../mapof/) and [sliceof](../sliceof/) implement them, so a `mapof.Any` is the easiest carrier for dynamic data; structs can implement them by hand:

```go
type MyStruct struct {
	Name  string
	Email string
}

func (m MyStruct) GetStringOK(path string) (string, bool) {
	switch path {
	case "name":
		return m.Name, true
	case "email":
		return m.Email, true
	}
	return "", false
}

func (m *MyStruct) SetString(path string, value string) bool {
	switch path {
	case "name":
		m.Name = value
		return true
	case "email":
		m.Email = value
		return true
	}
	return false
}
```

Additional interfaces (`GetPointer`, `SetKey`, `IsMap`, `Keys`, array `Length`/`GetIndex`/`SetIndex`, …) let schema traverse nested objects and arrays.

## What matters here

- **`Schema.Set` VALIDATES and may COERCE the value before storing it — it is not a plain assignment.** Every `Set` runs the element's `validate` step, so a value can be clamped (min/max), truncated (maxLength), rewritten by a format, or rejected with an error. Callers that treat `Set` as a dumb setter can be surprised when the stored value differs from the input or when `Set` returns an error. (`SetAll`/`SetURLValues` additionally run `ValidateRequiredIf` after all values are set.)
- **Data structures must implement the Getter/Setter interfaces; schema never discovers fields by reflection.** A type missing the interface for a given path fails the get or set with an error rather than panicking. This is the central design constraint — the interfaces in `interfaces.go` are the contract every carrier type must satisfy.
- **String formats are registered with `UseFormat`, and the registry FREEZES on first read.** The first validation that looks up a format locks the registry; any `UseFormat` after that is rejected. Register all custom formats during `init`/startup, before validation runs. See [format/](./format/).
- **The per-element `Validate(any)` methods (`Boolean.Validate`, `Integer.Validate`, `Number.Validate`, `String.Validate`, `Any.Validate`) are intentionally retained.** They look like dead duplicates of the package-level `validate`/`Validate` flow, and they are outside the `Element` interface and only tests call them, but they are kept on purpose — do not prune them as unused.
- **`required-if` is not supported inside an Array's items.** A condition such as `adapter is S3` is a path measured from the schema root, so it can name a field in a fixed place but never "the `adapter` of the item I am in". An Array with no `required-if` of its own therefore does not visit its items, and a condition written on a field inside them is never evaluated. Use `required-if` on root-level fields and on Objects reached by a fixed path, and check list items in code. Decided by Ben on 2026-12-03 (BUG-005929 S2); `TestRequiredIf_Array_ItemConditionsAreNotEvaluated` pins it. The same holds for an Object's `Wildcard`, whose keys have no fixed path; `TestRequiredIf_Wildcard_IsNotEvaluated` pins it.
- **An Object's own `required-if` refuses only an absent Object**, the same test that `required` applies: a nil value or a nil map fails, and an empty map is present.
- **A nil list is a list with no items.** JSON `null`, or a nil `*sliceof.Any`, under an Array validates as an empty list does: an optional Array accepts it, and `required` and `minLength` refuse it with the same 422 an empty list gets. `Get` past its end returns the zero value, `Remove` removes nothing, and `Append` answers 500, because there is nowhere to store the item.
- **A nil element is an undeclared one.** A schema built in Go can contain an `Array{}` with no `Items`, or an `Object` whose `Properties` map stores a nil child. `GetElement` finds nothing at or below a nil element, so `Get`, `Set`, and `Remove` on such a path answer an error. `MarshalMap`, `DefaultValue`, and `AllProperties` leave the nil child out, `Validate` reads nothing at its key, and inheritance takes the parent's definition for it. A list under an `Array` with no `Items` still validates only when it is empty, because nothing describes an item.
- **Elements are values, and a pointer to one is read as the value it points to.** `&String{}` and `String{}` describe the same thing wherever a schema is built in Go, at the root, as a property, as a Wildcard, or as an Array's Items. `Validate`, `Normalize`, `Set`, `Get`, inheritance, and `AllProperties` all unwrap the pointer, and `AllProperties` returns values. A nil pointer is an undeclared element, as a nil interface is.
- **A list index is a plain run of digits.** `tags.1` names the second item. `tags.+1`, `tags.01`, and `tags.-0` name nothing, under an Array as beneath an Any, so `Get` answers an error and `Set` and `Remove` leave the list alone. `Index` applies the rule for any caller that parses a key of its own.
- **A path with an empty segment names nothing.** `name.`, `.name`, and `sub..a` are refused by `Get`, `GetElement`, `Set`, and `Remove` alike. The empty path is different: it names the whole object in `Get`, and the root element in `GetElement`.
- **A required Any needs a present value.** `nil`, `""`, `0`, `false`, and an empty map or list are refused with 422 "Value is required", which is the same test a `required-if` on an Any applies. An optional Any accepts every value, `nil` included.
- **A zero `Schema` round-trips through JSON.** A `Schema` with no `Element` marshals to `null`, and `MarshalMap` gives an empty map, so a record with an unset `Schema` field marshals with `"schema": null`. `UnmarshalJSON` and `UnmarshalMap` read `null` and an empty map back as a zero `Schema`. A map with keys but no `type` is still refused.
- **Every element marshals through `MarshalMap`.** `json.Marshal` of an `Any`, `Array`, `Boolean`, `Integer`, `Number`, `Object`, or `String`, on its own or inside a record, writes the same JSON that `MarshalMap` gives, with a `type` key, so `UnmarshalJSON` reads it back as the element that was written.
- **Pass a value, or ONE pointer to it. A pointer to a pointer is refused.** An Object accepts a map or a struct, held by value or behind a single pointer. A `**mapof.Any` or a `**MyStruct` implements none of the Getter/Setter interfaces, so `Validate` and `Normalize` answer 422 "Expected a map, found a single value", and `Set` and `SetAll` answer 500 "Target Object must be a StringSetter or PointerGetter". The value is left untouched. The usual cause is taking the address of a variable that already holds a pointer: write `Validate(object)`, not `Validate(&object)`. v0.45.0 let a double pointer through without checking it against a Wildcard, and failed with a 500 on any named property.
- **Validation can rewrite values, and `Validate` reports every rewrite as an error.** It writes the rewritten value through a pointer or a map and returns a `derp.Validation` error that names each rewritten path. `Normalize` applies the same rewrites without an error and returns the path of each one.
