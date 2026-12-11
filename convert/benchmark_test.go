package convert

import "testing"

// benchmarkString keeps String results alive, so the compiler cannot remove the work
var benchmarkString string

// benchmarkInt keeps Int results alive, so the compiler cannot remove the work
var benchmarkInt int

// TestAllocs_SimpleInputs confirms that the depth guard adds no allocation to the common path
func TestAllocs_SimpleInputs(t *testing.T) {

	for _, input := range []any{"hello", 42, []any{"hello"}} {
		if allocs := testing.AllocsPerRun(100, func() { benchmarkString = String(input) }); allocs > 0 {
			t.Errorf("String(%T) allocates %.0f times per call, want 0", input, allocs)
		}
	}

	for _, input := range []any{42, "42", 42.0, []any{42}} {
		if allocs := testing.AllocsPerRun(100, func() { benchmarkInt = Int(input) }); allocs > 0 {
			t.Errorf("Int(%T) allocates %.0f times per call, want 0", input, allocs)
		}
	}
}

// BenchmarkString_String measures a string passed straight through
func BenchmarkString_String(b *testing.B) {
	value := any("hello") // nolint:scopeguard
	for b.Loop() {
		benchmarkString = String(value)
	}
}

// BenchmarkString_Int measures an int formatted as a string
func BenchmarkString_Int(b *testing.B) {
	value := any(42) // nolint:scopeguard
	for b.Loop() {
		benchmarkString = String(value)
	}
}

// BenchmarkString_SliceOfOne measures a one-item slice, which recurses one level
func BenchmarkString_SliceOfOne(b *testing.B) {
	value := any([]any{"hello"}) // nolint:scopeguard
	for b.Loop() {
		benchmarkString = String(value)
	}
}

// BenchmarkInt_Int measures an int passed straight through
func BenchmarkInt_Int(b *testing.B) {
	value := any(42) // nolint:scopeguard
	for b.Loop() {
		benchmarkInt = Int(value)
	}
}

// BenchmarkInt_String measures a string parsed as an int
func BenchmarkInt_String(b *testing.B) {
	value := any("42") // nolint:scopeguard
	for b.Loop() {
		benchmarkInt = Int(value)
	}
}

// BenchmarkInt_Float measures a whole float64 converted to an int
func BenchmarkInt_Float(b *testing.B) {
	value := any(42.0) // nolint:scopeguard
	for b.Loop() {
		benchmarkInt = Int(value)
	}
}
