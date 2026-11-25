package convert

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// nilBooler implements Booler with a value receiver, so calling it through a nil pointer panics.
type nilBooler struct{}

// Bool implements the Booler interface.
func (nilBooler) Bool() bool { return true }

// nilInter implements Inter with a value receiver.
type nilInter struct{}

// Int implements the Inter interface.
func (nilInter) Int() int { return 7 }

// nilInt64er implements Int64er with a value receiver.
type nilInt64er struct{}

// Int64 implements the Int64er interface.
func (nilInt64er) Int64() int64 { return 7 }

// nilFloater implements Floater with a value receiver.
type nilFloater struct{}

// Float implements the Floater interface.
func (nilFloater) Float() float64 { return 7 }

// nilHexer implements Hexer with a value receiver.
type nilHexer struct{}

// Hex implements the Hexer interface.
func (nilHexer) Hex() string { return "07" }

// nilStringer implements Stringer with a value receiver.
type nilStringer struct{}

// String implements the Stringer interface.
func (nilStringer) String() string { return "7" }

// nilTimer implements Timer with a value receiver.
type nilTimer struct{}

// Time implements the Timer interface.
func (nilTimer) Time() time.Time { return time.Unix(7, 0) }

// nilToTimer implements ToTimer with a value receiver.
type nilToTimer struct{}

// ToTime implements the ToTimer interface.
func (nilToTimer) ToTime() time.Time { return time.Unix(7, 0) }

// nilMapOfAnyGetter implements MapOfAnyGetter with a value receiver.
type nilMapOfAnyGetter struct{}

// MapOfAny implements the MapOfAnyGetter interface.
func (nilMapOfAnyGetter) MapOfAny() map[string]any { return map[string]any{"a": 7} }

// nilSliceOfStringer implements SliceOfStringer with a value receiver.
type nilSliceOfStringer struct{}

// SliceOfString implements the SliceOfStringer interface.
func (nilSliceOfStringer) SliceOfString() []string { return []string{"7"} }

// nilArrayGetter implements ArrayGetter with a value receiver.
type nilArrayGetter struct{}

// Length implements the ArrayGetter interface.
func (nilArrayGetter) Length() int { return 1 }

// GetIndex implements the ArrayGetter interface.
func (nilArrayGetter) GetIndex(int) (any, bool) { return 7, true }

// nilReader implements io.Reader with a value receiver.
type nilReader struct{}

// Read implements the io.Reader interface.
func (nilReader) Read([]byte) (int, error) { return 0, nil }

// nilReceiverInputs returns a nil pointer to an implementer of every interface that this
// package dispatches on.
func nilReceiverInputs() map[string]any {

	return map[string]any{
		"nil *Booler":          (*nilBooler)(nil),
		"nil *Inter":           (*nilInter)(nil),
		"nil *Int64er":         (*nilInt64er)(nil),
		"nil *Floater":         (*nilFloater)(nil),
		"nil *Hexer":           (*nilHexer)(nil),
		"nil *Stringer":        (*nilStringer)(nil),
		"nil *Timer":           (*nilTimer)(nil),
		"nil *ToTimer":         (*nilToTimer)(nil),
		"nil *MapOfAnyGetter":  (*nilMapOfAnyGetter)(nil),
		"nil *SliceOfStringer": (*nilSliceOfStringer)(nil),
		"nil *ArrayGetter":     (*nilArrayGetter)(nil),
		"nil *io.Reader":       (*nilReader)(nil),
	}
}

// nilReceiverConversions returns every exported conversion that accepts an arbitrary value.
func nilReceiverConversions() map[string]func(any) {

	return map[string]func(any){
		"BaseTypeOK":         func(v any) { BaseTypeOK(v) },
		"Bool":               func(v any) { Bool(v) },
		"Bytes":              func(v any) { Bytes(v) },
		"Element":            func(v any) { Element(v) },
		"Float":              func(v any) { Float(v) },
		"HTTPHeader":         func(v any) { HTTPHeader(v) },
		"Int":                func(v any) { Int(v) },
		"Int32":              func(v any) { Int32(v) },
		"Int64":              func(v any) { Int64(v) },
		"IntBitsizeOk":       func(v any) { IntBitsizeOk(v, 0, 16) },
		"Interface":          func(v any) { Interface(v) },
		"IsMap":              func(v any) { IsMap(v) },
		"IsSlice":            func(v any) { IsSlice(v) },
		"JoinString":         func(v any) { JoinString(v, ",") },
		"MapOfAny":           func(v any) { MapOfAny(v) },
		"MapOfInt":           func(v any) { MapOfInt(v) },
		"MapOfInt32":         func(v any) { MapOfInt32(v) },
		"MapOfSliceOfString": func(v any) { MapOfSliceOfString(v) },
		"MapOfString":        func(v any) { MapOfString(v) },
		"NullBool":           func(v any) { NullBool(v) },
		"NullFloat":          func(v any) { NullFloat(v) },
		"NullInt":            func(v any) { NullInt(v) },
		"NullInt64":          func(v any) { NullInt64(v) },
		"SliceLength":        func(v any) { SliceLength(v) },
		"SliceOf[any]":       func(v any) { SliceOf[any](v) },
		"SliceOf[float64]":   func(v any) { SliceOf[float64](v) },
		"SliceOf[int64]":     func(v any) { SliceOf[int64](v) },
		"SliceOf[int]":       func(v any) { SliceOf[int](v) },
		"SliceOf[map]":       func(v any) { SliceOf[map[string]any](v) },
		"SliceOf[string]":    func(v any) { SliceOf[string](v) },
		"SliceOf[bool]":      func(v any) { SliceOf[bool](v) },
		"SliceOfAny":         func(v any) { SliceOfAny(v) },
		"SliceOfFloat":       func(v any) { SliceOfFloat(v) },
		"SliceOfInt":         func(v any) { SliceOfInt(v) },
		"SliceOfInt64":       func(v any) { SliceOfInt64(v) },
		"SliceOfMap":         func(v any) { SliceOfMap(v) },
		"SliceOfString":      func(v any) { SliceOfString(v) },
		"String":             func(v any) { String(v) },
		"Time":               func(v any) { Time(v) },
		"URLValues":          func(v any) { URLValues(v) },
	}
}

// TestNilReceiver_NoPanics runs every conversion against a nil pointer to every getter interface,
// bare and inside each container that a converter walks.
func TestNilReceiver_NoPanics(t *testing.T) {

	for conversionName, conversion := range nilReceiverConversions() {
		for inputName, input := range nilReceiverInputs() {

			wrapped := map[string]any{
				"bare":       input,
				"in []any":   []any{input},
				"in map":     map[string]any{"key": input},
				"in pointer": &input,
			}

			for wrapName, value := range wrapped {
				label := conversionName + "(" + inputName + ", " + wrapName + ")"
				require.NotPanics(t, func() { conversion(value) }, label)
			}
		}
	}
}

// TestNilReceiver_Scalars pins that a nil pointer returns the default value, and reports a
// lossy conversion, exactly as an untyped nil does.
func TestNilReceiver_Scalars(t *testing.T) {

	defaultTime := time.Unix(42, 0)

	for inputName, input := range nilReceiverInputs() {
		{
			boolResult, boolOk := BoolOk(input, true)
			require.True(t, boolResult, inputName)
			require.False(t, boolOk, inputName)

			intResult, intOk := IntOk(input, 42)
			require.Equal(t, 42, intResult, inputName)
			require.False(t, intOk, inputName)

			int32Result, int32Ok := Int32Ok(input, 42)
			require.Equal(t, int32(42), int32Result, inputName)
			require.False(t, int32Ok, inputName)

			int64Result, int64Ok := Int64Ok(input, 42)
			require.Equal(t, int64(42), int64Result, inputName)
			require.False(t, int64Ok, inputName)

			floatResult, floatOk := FloatOk(input, 4.2)
			require.Equal(t, 4.2, floatResult, inputName)
			require.False(t, floatOk, inputName)

			stringResult, stringOk := StringOk(input, "default")
			require.Equal(t, "default", stringResult, inputName)
			require.False(t, stringOk, inputName)

			timeResult, timeOk := TimeOk(input, defaultTime)
			require.Equal(t, defaultTime, timeResult, inputName)
			require.False(t, timeOk, inputName)

			require.Equal(t, []byte{}, Bytes(input), inputName)
			require.Empty(t, JoinString(input, ","), inputName)
		}
	}
}

// TestNilReceiver_Collections pins that a nil pointer converts to an empty (never nil)
// collection, and reports failure.
func TestNilReceiver_Collections(t *testing.T) {

	for inputName, input := range nilReceiverInputs() {

		{ // Slices
			anyResult, anyOk := SliceOfAnyOk(input)
			require.Equal(t, []any{}, anyResult, inputName)
			require.False(t, anyOk, inputName)

			stringResult, stringOk := SliceOfStringOk(input)
			require.Equal(t, []string{}, stringResult, inputName)
			require.False(t, stringOk, inputName)

			intResult, intOk := SliceOfIntOk(input)
			require.Equal(t, []int{}, intResult, inputName)
			require.False(t, intOk, inputName)

			int64Result, int64Ok := SliceOfInt64Ok(input)
			require.Equal(t, []int64{}, int64Result, inputName)
			require.False(t, int64Ok, inputName)

			floatResult, floatOk := SliceOfFloatOk(input)
			require.Equal(t, []float64{}, floatResult, inputName)
			require.False(t, floatOk, inputName)

			mapResult, mapOk := SliceOfMapOk(input)
			require.Equal(t, []map[string]any{}, mapResult, inputName)
			require.False(t, mapOk, inputName)
		}

		{ // Maps
			anyResult, anyOk := MapOfAnyOk(input)
			require.Equal(t, map[string]any{}, anyResult, inputName)
			require.False(t, anyOk, inputName)

			stringResult, stringOk := MapOfStringOk(input)
			require.Equal(t, map[string]string{}, stringResult, inputName)
			require.False(t, stringOk, inputName)

			intResult, intOk := MapOfIntOk(input)
			require.Equal(t, map[string]int{}, intResult, inputName)
			require.False(t, intOk, inputName)

			int32Result, int32Ok := MapOfInt32Ok(input)
			require.Equal(t, map[string]int32{}, int32Result, inputName)
			require.False(t, int32Ok, inputName)

			sliceResult, sliceOk := MapOfSliceOfStringOk(input)
			require.Equal(t, map[string][]string{}, sliceResult, inputName)
			require.False(t, sliceOk, inputName)
		}

		{ // A nil pointer is not a collection, and has no length
			require.False(t, IsMap(input), inputName)
			require.False(t, IsSlice(input), inputName)
			require.Zero(t, SliceLength(input), inputName)
		}
	}
}

// TestNilReceiver_InsideSlice pins that a nil pointer inside a slice converts as a nil item does.
func TestNilReceiver_InsideSlice(t *testing.T) {

	value := []any{"a", (*nilStringer)(nil), "b"}

	result, ok := SliceOfStringOk(value)
	require.Equal(t, []string{"a", "", "b"}, result)
	require.False(t, ok)

	// A slice of interfaces holding a nil pointer takes the same path
	stringers := []Stringer{nilStringer{}, (*nilStringer)(nil)}
	result, ok = SliceOfStringOk(stringers)
	require.Equal(t, []string{"7", ""}, result)
	require.False(t, ok)
}

// TestNilReceiver_ValidPointer pins that a NON-nil pointer still converts through its interface.
func TestNilReceiver_ValidPointer(t *testing.T) {

	result, ok := StringOk(&nilStringer{}, "default")
	require.Equal(t, "7", result)
	require.True(t, ok)

	require.Equal(t, 7, Int(&nilInter{}))
	require.True(t, Bool(&nilBooler{}))
	require.Equal(t, time.Unix(7, 0), Time(&nilTimer{}))
	require.Equal(t, map[string]any{"a": 7}, MapOfAny(&nilMapOfAnyGetter{}))
	require.Equal(t, []string{"7"}, SliceOfString(&nilSliceOfStringer{}))
	require.True(t, IsMap(&nilMapOfAnyGetter{}))
	require.True(t, IsSlice(&nilSliceOfStringer{}))
}

// nilTolerant is a Stringer whose pointer receiver handles a nil pointer on its own.
type nilTolerant struct{}

// String implements the Stringer interface.
func (value *nilTolerant) String() string {

	if value == nil {
		return "tolerant"
	}

	return "present"
}

// TestNilReceiver_NilTolerantMethod pins that a nil pointer is never called, even when its
// method would have handled it.
func TestNilReceiver_NilTolerantMethod(t *testing.T) {

	result, ok := StringOk((*nilTolerant)(nil), "default")
	require.Equal(t, "default", result)
	require.False(t, ok)

	result, ok = StringOk(&nilTolerant{}, "default")
	require.Equal(t, "present", result)
	require.True(t, ok)
}

// TestIsNil covers the helper directly, including the nil-able kinds that are NOT pointers.
func TestIsNil(t *testing.T) {

	var nilPointer *int
	number := 7

	require.True(t, isNil(nil))
	require.True(t, isNil(nilPointer))
	require.True(t, isNil((*nilStringer)(nil)))

	require.False(t, isNil(&number))
	require.False(t, isNil(&nilPointer))
	require.False(t, isNil(0))
	require.False(t, isNil(""))

	// A nil map or slice is an empty collection, and its methods are safe to call
	require.False(t, isNil(map[string]any(nil)))
	require.False(t, isNil([]string(nil)))
	require.False(t, isNil(testStringer(nil)))
}
