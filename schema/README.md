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

## Conditions between fields

Every element type takes two conditions, written as one `field operator value` predicate and measured from the schema root. `required-if` makes a field required while its condition holds. `valid-if` refuses a field's value unless its condition holds, with `valid-if-message` as the message a form shows.

```json
{
	"type": "object",
	"properties": {
		"startDate": {"type": "string", "required": true, "valid-if": "startDate >= 0002-01-01"},
		"endDate":   {"type": "string", "valid-if": "endDate >= $startDate", "valid-if-message": "End Date cannot be before the Date."}
	}
}
```

Both conditions run through one evaluator, in [condition.go](./condition.go).

- **A value that begins with `$` names another field,** so `endDate >= $startDate` compares two fields. Any other value is a literal.
- **A literal compared with a number is read as a number,** so `count > 40` compares 7 with 40 and not with `"40"`.
- **Strings compare as text.** Dates order correctly only when every one is written the same way, as RFC 3339 UTC with a four-digit year is.
- **The operators are `=`, `!=`, `>`, `>=`, `<`, `<=`, `BEGINS`, `ENDS`, and `CONTAINS`,** with `exp`'s aliases such as `is`, `NE`, and `GTE`. Any other operator stops the schema from loading.
- **A condition about an absent field does not hold,** for every operator. A key that its map does not hold, or holds as nil, is absent, whether it is the field tested or the `$` field it is compared with. So `adapter is S3` requires nothing when there is no adapter, and `endDate >= $startDate` refuses an end date when there is no start date.
- **An empty field is not checked by `valid-if`,** so an optional field needs no condition about itself.
- **A condition that cannot be evaluated is an error, never a pass or a failure.** A field the schema does not declare and two values that cannot be compared answer 500. A condition that does not parse stops the schema from loading, even inside an Object's property; a schema built in Go answers 500 when it is checked.
- **Conditions run after every field is set,** in `SetAll`, `SetURLValues`, `Validate`, and `Normalize`. An Object's properties are checked in name order, so the same field is always the first one refused.
- **`Schema.Match` is the same strict evaluator,** for any caller with an `exp.Expression` of its own.

## What matters here

- **`Schema.Set` VALIDATES and may COERCE the value before storing it — it is not a plain assignment.** Every `Set` runs the element's `validate` step, so a value can be clamped (min/max), truncated (maxLength), rewritten by a format, or rejected with an error. Callers that treat `Set` as a dumb setter can be surprised when the stored value differs from the input or when `Set` returns an error. (`SetAll`/`SetURLValues` additionally run `ValidateRequiredIf` and `ValidateValidIf` after all values are set.)
- **`SetAll` and `SetURLValues` check only the paths they are given.** A required field the caller leaves out is not an error, because a partial update leaves fields out on purpose. A caller that must have every required field calls `Validate` afterward, which answers `<name>: Required property is missing`. Both set paths in order segment by segment, comparing list indexes as numbers, so the first error is the same on every run, a parent (`data`) is set before its children (`data.name`), and `tags.2` is set before `tags.10`.
- **Data structures must implement the Getter/Setter interfaces; schema never discovers fields by reflection.** A type missing the interface for a given path fails the get or set with an error rather than panicking. This is the central design constraint — the interfaces in `interfaces.go` are the contract every carrier type must satisfy.
- **String formats are registered with `UseFormat`, and the registry FREEZES on first read.** The first validation that looks up a format locks the registry; any `UseFormat` after that is rejected. Register all custom formats during `init`/startup, before validation runs. See [format/](./format/).
- **The per-element `Validate(any)` methods (`Boolean.Validate`, `Integer.Validate`, `Number.Validate`, `String.Validate`, `Any.Validate`) are intentionally retained.** They look like dead duplicates of the package-level `validate`/`Validate` flow, and they are outside the `Element` interface and only tests call them, but they are kept on purpose — do not prune them as unused.
- **`required-if` is not supported inside an Array's items.** A condition such as `adapter is S3` is a path measured from the schema root, so it can name a field in a fixed place but never "the `adapter` of the item I am in". An Array with no `required-if` of its own therefore does not visit its items, and a condition written on a field inside them is never evaluated. Use `required-if` on root-level fields and on Objects reached by a fixed path, and check list items in code. Decided by Ben on 2026-12-03 (BUG-005929 S2); `TestRequiredIf_Array_ItemConditionsAreNotEvaluated` pins it. The same holds for an Object's `Wildcard`, whose keys have no fixed path; `TestRequiredIf_Wildcard_IsNotEvaluated` pins it.
- **`valid-if` follows the same rule.** A condition on a field inside an Array's items or an Object's `Wildcard` is never evaluated.
- **An Object's own `required-if` refuses only an absent Object**, the same test that `required` applies: a nil value or a nil map fails, and an empty map is present.
- **A required Wildcard refuses a value it cannot read with 422 "Property has the wrong type".** The key goes in the error's details, never its message, because a wildcard key comes from the data and not the schema.
- **A nil object has nothing to read or delete.** `Get` answers an error, `Remove` removes nothing, and `Append` answers an error for a nil object, typed or not, at any depth of the path. `SetProperty` refuses the same long or deep paths that `Set` does.
- **A nil list is a list with no items.** JSON `null`, or a nil `*sliceof.Any`, under an Array validates as an empty list does: an optional Array accepts it, and `required` and `minLength` refuse it with the same 422 an empty list gets. `Get` past its end returns the zero value, `Remove` removes nothing, and `Append` answers 500, because there is nowhere to store the item.
- **A nil element is an undeclared one.** A schema built in Go can contain an `Array{}` with no `Items`, or an `Object` whose `Properties` map stores a nil child. `GetElement` finds nothing at or below a nil element, so `Get`, `Set`, and `Remove` on such a path answer an error. `MarshalMap`, `DefaultValue`, and `AllProperties` leave the nil child out, `Validate` reads nothing at its key, and inheritance takes the parent's definition for it. A list under an `Array` with no `Items` still validates only when it is empty, because nothing describes an item.
- **Elements are values, and a pointer to one is read as the value it points to.** `&String{}` and `String{}` describe the same thing wherever a schema is built in Go, at the root, as a property, as a Wildcard, or as an Array's Items. `Validate`, `Normalize`, `Set`, `Get`, inheritance, and `AllProperties` all unwrap the pointer, and `AllProperties` returns values. A nil pointer is an undeclared element, as a nil interface is.
- **A list index is a plain run of digits.** `tags.1` names the second item. `tags.+1`, `tags.01`, and `tags.-0` name nothing, under an Array as beneath an Any, so `Get` answers an error and `Set` and `Remove` leave the list alone. `Index` applies the rule for any caller that parses a key of its own.
- **A path with an empty segment names nothing.** `name.`, `.name`, and `sub..a` are refused by `Get`, `GetElement`, `Set`, and `Remove` alike. The empty path is different: it names the whole object in `Get`, and the root element in `GetElement`.
- **A required Any needs a present value.** `nil`, `""`, `0`, `false`, and an empty map or list are refused with 422 "Value is required", which is the same test a `required-if` on an Any applies. An optional Any accepts every value, `nil` included.
- **A zero `Schema` round-trips through JSON.** A `Schema` with no `Element` marshals to `null`, and `MarshalMap` gives an empty map, so a record with an unset `Schema` field marshals with `"schema": null`. `UnmarshalJSON` and `UnmarshalMap` read `null` and an empty map back as a zero `Schema`. A map with keys but no `type` is still refused.
- **Every element marshals through `MarshalMap`.** `json.Marshal` of an `Any`, `Array`, `Boolean`, `Integer`, `Number`, `Object`, or `String`, on its own or inside a record, writes the same JSON that `MarshalMap` gives, with a `type` key, so `UnmarshalJSON` reads it back as the element that was written.
- **A list is accepted by value.** `Set`, `SetAll`, `SetURLValues`, `Validate`, and `Normalize` read a plain `[]any`, `[]string`, `[]int`, or `[]float64`, and any `sliceof` type, held by value or behind one pointer. A map stores the list as the type the caller gave, so a form field posted twice is stored as a `[]string`. A value that is not a list answers 422 "Expected a list, found a single value". A list that no `sliceof` type can read, such as a `[]bool` or a list of structs, answers 500. A list held by value shares its items with the caller, as any Go slice does, so a clamped item is clamped in the caller's list too.
- **Pass a value, or ONE pointer to it. A pointer to a pointer is refused.** An Object accepts a map or a struct, held by value or behind a single pointer. A `**mapof.Any` or a `**MyStruct` implements none of the Getter/Setter interfaces, so `Validate` and `Normalize` answer 422 "Expected a map, found a single value", and `Set` and `SetAll` answer 500 "Target Object must be a StringSetter or PointerGetter". The value is left untouched. The usual cause is taking the address of a variable that already holds a pointer: write `Validate(object)`, not `Validate(&object)`. v0.45.0 let a double pointer through without checking it against a Wildcard, and failed with a 500 on any named property.
- **Validation can rewrite values, and `Validate` reports every rewrite as an error.** It writes the rewritten value through a pointer or a map and returns a `derp.Validation` error that names each rewritten path. `Normalize` applies the same rewrites without an error and returns the path of each one.
