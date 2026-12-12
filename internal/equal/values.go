package equal

import (
	"encoding/binary"
	"hash/maphash"
	"math"
	"reflect"
	"unsafe"
)

// maxHashDepth is how deep hashValue reads a value; deeper parts do not change its hash
const maxHashDepth = 32

// visit is one pair of maps or slices that valuesEqual is already comparing
type visit struct {
	first  unsafe.Pointer
	second unsafe.Pointer
	kind   reflect.Type
}

// equalValues returns TRUE if two values are equal under ==, comparing the contents of the
// slices and maps inside them, which == cannot compare
func equalValues(first any, second any) bool {
	return valuesEqual(reflect.ValueOf(first), reflect.ValueOf(second), nil)
}

// valuesEqual compares two reflected values as == would, and slices and maps by their contents
func valuesEqual(first reflect.Value, second reflect.Value, visited map[visit]bool) bool {

	// RULE: Values of different types are never equal, as with ==
	if !first.IsValid() || !second.IsValid() {
		return first.IsValid() == second.IsValid()
	}

	if first.Type() != second.Type() {
		return false
	}

	switch first.Kind() {

	case reflect.Bool:
		return first.Bool() == second.Bool()

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return first.Int() == second.Int()

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return first.Uint() == second.Uint()

	case reflect.Float32, reflect.Float64:
		return first.Float() == second.Float()

	case reflect.Complex64, reflect.Complex128:
		return first.Complex() == second.Complex()

	case reflect.String:
		return first.String() == second.String()

	// Pointers and channels compare by address, as with ==
	case reflect.Pointer, reflect.Chan, reflect.UnsafePointer:
		return first.Pointer() == second.Pointer()

	// A function equals only another nil function, as in reflect.DeepEqual
	case reflect.Func:
		return first.IsNil() && second.IsNil()

	case reflect.Interface:
		return interfacesEqual(first, second, visited)

	case reflect.Struct:
		return structsEqual(first, second, visited)

	case reflect.Array:
		return itemsEqual(first, second, visited)

	case reflect.Slice:
		return slicesEqual(first, second, visited)

	case reflect.Map:
		return mapsEqual(first, second, visited)
	}

	return false
}

// interfacesEqual compares the values that two interfaces hold
func interfacesEqual(first reflect.Value, second reflect.Value, visited map[visit]bool) bool {

	if first.IsNil() || second.IsNil() {
		return first.IsNil() == second.IsNil()
	}

	return valuesEqual(first.Elem(), second.Elem(), visited)
}

// structsEqual compares two structs field by field, skipping blank fields as == does
func structsEqual(first reflect.Value, second reflect.Value, visited map[visit]bool) bool {

	for index := range first.NumField() {

		if first.Type().Field(index).Name == "_" {
			continue
		}

		if !valuesEqual(first.Field(index), second.Field(index), visited) {
			return false
		}
	}

	return true
}

// itemsEqual compares two arrays or slices of one length item by item
func itemsEqual(first reflect.Value, second reflect.Value, visited map[visit]bool) bool {

	for index := range first.Len() {
		if !valuesEqual(first.Index(index), second.Index(index), visited) {
			return false
		}
	}

	return true
}

// slicesEqual compares two slices by their items, with a nil slice equal only to another nil slice
func slicesEqual(first reflect.Value, second reflect.Value, visited map[visit]bool) bool {

	if first.IsNil() || second.IsNil() {
		return first.IsNil() == second.IsNil()
	}

	if first.Len() != second.Len() {
		return false
	}

	// RULE: A slice that contains itself would recurse forever, so a pair already open is assumed equal
	visited, open := markVisited(first, second, visited)

	if open {
		return true
	}

	return itemsEqual(first, second, visited)
}

// mapsEqual compares two maps by their keys and values, with a nil map equal only to another nil map
func mapsEqual(first reflect.Value, second reflect.Value, visited map[visit]bool) bool {

	if first.IsNil() || second.IsNil() {
		return first.IsNil() == second.IsNil()
	}

	if first.Len() != second.Len() {
		return false
	}

	// RULE: A map that contains itself would recurse forever, so a pair already open is assumed equal
	visited, open := markVisited(first, second, visited)

	if open {
		return true
	}

	for iterator := first.MapRange(); iterator.Next(); {

		other := second.MapIndex(iterator.Key())

		if !other.IsValid() {
			return false
		}

		if !valuesEqual(iterator.Value(), other, visited) {
			return false
		}
	}

	return true
}

// markVisited records a pair of maps or slices, and returns TRUE as its second result if the
// pair was already recorded
func markVisited(first reflect.Value, second reflect.Value, visited map[visit]bool) (map[visit]bool, bool) {

	if visited == nil {
		visited = make(map[visit]bool)
	}

	key := visit{
		first:  first.UnsafePointer(),
		second: second.UnsafePointer(),
		kind:   first.Type(),
	}

	if visited[key] {
		return visited, true
	}

	visited[key] = true
	return visited, false
}

// hashValue returns a hash of the value that agrees with equalValues: two equal values have the
// same hash
func hashValue(seed maphash.Seed, value any) uint64 {

	var hash maphash.Hash
	hash.SetSeed(seed)
	writeValue(&hash, reflect.ValueOf(value), 0)

	return hash.Sum64()
}

// writeValue writes the parts of a reflected value that equalValues compares into the hash
func writeValue(hash *maphash.Hash, value reflect.Value, depth int) {

	// RULE: The walk stops at maxHashDepth, which bounds its cost and stops a value that contains itself
	if depth > maxHashDepth {
		return
	}

	if !value.IsValid() {
		_ = hash.WriteByte(0)
		return
	}

	// The type name separates values of different types, which are never equal
	_, _ = hash.WriteString(value.Type().String())

	switch value.Kind() {

	case reflect.Bool:
		_ = hash.WriteByte(boolToByte(value.Bool()))

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		// #nosec G115 -- the bits are hashed, never used as a number
		writeUint(hash, uint64(value.Int()))

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		writeUint(hash, value.Uint())

	case reflect.Float32, reflect.Float64:
		writeFloat(hash, value.Float())

	case reflect.Complex64, reflect.Complex128:
		writeFloat(hash, real(value.Complex()))
		writeFloat(hash, imag(value.Complex()))

	case reflect.String:
		_, _ = hash.WriteString(value.String())

	case reflect.Pointer, reflect.Chan, reflect.UnsafePointer:
		writeUint(hash, uint64(value.Pointer()))

	case reflect.Interface:
		if !value.IsNil() {
			writeValue(hash, value.Elem(), depth+1)
		}

	case reflect.Struct:
		for index := range value.NumField() {
			if value.Type().Field(index).Name != "_" {
				writeValue(hash, value.Field(index), depth+1)
			}
		}

	case reflect.Array, reflect.Slice:
		writeUint(hash, uint64(value.Len())) // #nosec G115 -- a length is never negative
		for index := range value.Len() {
			writeValue(hash, value.Index(index), depth+1)
		}

	case reflect.Map:
		writeUint(hash, uint64(value.Len())) // #nosec G115 -- a length is never negative
		writeUint(hash, hashMapEntries(hash.Seed(), value, depth))
	}

	// Functions add nothing more: a non-nil function equals nothing, so any hash agrees
}

// hashMapEntries returns a hash of a map's entries that does not depend on their order
func hashMapEntries(seed maphash.Seed, value reflect.Value, depth int) uint64 {

	var result uint64

	for iterator := value.MapRange(); iterator.Next(); {

		var entry maphash.Hash
		entry.SetSeed(seed)
		writeValue(&entry, iterator.Key(), depth+1)
		writeValue(&entry, iterator.Value(), depth+1)

		// Addition is the same in any order, as map iteration is
		result += entry.Sum64()
	}

	return result
}

// writeFloat writes a float so that the values == calls equal write the same bits
func writeFloat(hash *maphash.Hash, value float64) {

	// RULE: -0 equals 0 under ==, so both write the bits of 0
	if value == 0 {
		value = 0
	}

	writeUint(hash, math.Float64bits(value))
}

// writeUint writes the eight bytes of an unsigned integer
func writeUint(hash *maphash.Hash, value uint64) {

	var buffer [8]byte
	binary.LittleEndian.PutUint64(buffer[:], value)

	_, _ = hash.Write(buffer[:])
}

// boolToByte returns 1 for TRUE and 0 for FALSE
func boolToByte(value bool) byte {

	if value {
		return 1
	}

	return 0
}
