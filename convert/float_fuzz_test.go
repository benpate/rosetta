package convert

import (
	"math"
	"math/big"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// wholeNumberText matches text written as a whole number: an optional sign, then digits only.
var wholeNumberText = regexp.MustCompile(`^[+-]?[0-9]+$`)

// FuzzIsWholeNumber checks isWholeNumber against three independent definitions of "no
// fractional part", and pins its answers for NaN and the infinities.
func FuzzIsWholeNumber(f *testing.F) {

	for _, seed := range []float64{
		0, math.Copysign(0, -1), 1, -1, 0.5, -0.5, 1.5, 0x1p52, 0x1p52 + 0.5, 0x1p53, 0x1p53 + 2,
		0x1p63, -0x1p63, math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64,
		math.Nextafter(1, 2), math.Nextafter(1, 0), math.Inf(1), math.Inf(-1), math.NaN(),
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value float64) {

		result := isWholeNumber(value)

		// NaN is never whole. An infinity has no fractional part, so it reports TRUE, which is
		// why the header tells callers to check the range first.
		if math.IsNaN(value) {
			if result {
				t.Fatalf("isWholeNumber(NaN) = true")
			}
			return
		}

		if math.IsInf(value, 0) {
			if !result {
				t.Fatalf("isWholeNumber(%v) = false", value)
			}
			return
		}

		// Oracle 1: exact arithmetic
		if want := big.NewFloat(value).IsInt(); result != want {
			t.Fatalf("isWholeNumber(%v) = %v, but big.Float.IsInt reports %v", value, result, want)
		}

		// Oracle 2: the fractional part that Modf splits off
		if _, fraction := math.Modf(value); result != (fraction == 0) {
			t.Fatalf("isWholeNumber(%v) = %v, but Modf leaves the fraction %v", value, result, fraction)
		}

		// Oracle 3: truncating changes nothing
		if result != (math.Trunc(value) == value) {
			t.Fatalf("isWholeNumber(%v) = %v, but Trunc disagrees", value, result)
		}

		// The sign never matters
		if isWholeNumber(-value) != result {
			t.Fatalf("isWholeNumber(%v) and isWholeNumber(%v) disagree", value, -value)
		}

		// From 2^52 up, a float64 has no bits left for a fraction
		if (math.Abs(value) >= 0x1p52) && !result {
			t.Fatalf("isWholeNumber(%v) = false, at or above 2^52", value)
		}

		// Strictly between two neighboring whole numbers there is no whole number
		if (math.Abs(value) > 0) && (math.Abs(value) < 1) && result {
			t.Fatalf("isWholeNumber(%v) = true, strictly between 0 and 1", value)
		}
	})
}

// FuzzInt64IsExactFloat64 checks int64IsExactFloat64 against exact arithmetic and against the
// bit-width rule: a float64 holds an integer exactly when its significant bits span 53 or fewer.
func FuzzInt64IsExactFloat64(f *testing.F) {

	for _, seed := range []int64{
		0, 1, -1, 1 << 52, 1<<53 - 1, 1 << 53, 1<<53 + 1, 1<<53 + 2, -(1 << 53), -(1<<53 + 1),
		1 << 60, 1<<60 + 1, 1<<60 + 128, 1<<62 + 512, 1<<62 + 511,
		math.MaxInt64, math.MaxInt64 - 1, math.MaxInt64 - 511, math.MaxInt64 - 1023,
		math.MinInt64, math.MinInt64 + 1, math.MinInt64 + 1024,
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value int64) {

		result := int64IsExactFloat64(value)

		// Oracle 1: exact arithmetic. A big.Float built from an int64 keeps all 64 bits.
		exact := new(big.Float).SetInt64(value)
		rounded := big.NewFloat(float64(value))

		if want := exact.Cmp(rounded) == 0; result != want {
			t.Fatalf("int64IsExactFloat64(%d) = %v, but exact arithmetic reports %v", value, result, want)
		}

		// Oracle 2: the bits between the highest and lowest set bit must fit in 53
		magnitude := uint64(value) // #nosec G115 -- the bit pattern is wanted, and negated below
		if value < 0 {
			magnitude = -magnitude
		}

		span := 0
		if magnitude != 0 {
			span = bits.Len64(magnitude) - bits.TrailingZeros64(magnitude)
		}

		if want := span <= 53; result != want {
			t.Fatalf("int64IsExactFloat64(%d) = %v, but its bits span %d", value, result, span)
		}

		// Oracle 3: when TRUE, the float64 converts back to the same integer in exact arithmetic
		if result {
			if back, accuracy := rounded.Int64(); (accuracy != big.Exact) || (back != value) {
				t.Fatalf("int64IsExactFloat64(%d) = true, but the float64 reads back as %d (%v)", value, back, accuracy)
			}
		}

		// Every integer with a magnitude up to 2^53 is exact
		if (magnitude <= 1<<53) && !result {
			t.Fatalf("int64IsExactFloat64(%d) = false, within 2^53", value)
		}

		// The sign never matters. MinInt64 has no negation, so it is left out.
		if (value != math.MinInt64) && (int64IsExactFloat64(-value) != result) {
			t.Fatalf("int64IsExactFloat64(%d) and int64IsExactFloat64(%d) disagree", value, -value)
		}

		// FloatOk reports the same answer for the int64 and for its decimal text
		if _, ok := FloatOk(value, -1); ok != result {
			t.Fatalf("FloatOk(%d) reports %v, but int64IsExactFloat64 reports %v", value, ok, result)
		}

		if _, ok := FloatOk(strconv.FormatInt(value, 10), -1); ok != result {
			t.Fatalf("FloatOk(%q) reports %v, but int64IsExactFloat64 reports %v", strconv.FormatInt(value, 10), ok, result)
		}
	})
}

// FuzzStringIsExactFloat64 feeds arbitrary text that the float parser accepts, and checks the
// answer against exact arithmetic. Text not written as a whole number must always report TRUE.
func FuzzStringIsExactFloat64(f *testing.F) {

	for _, seed := range []string{
		"0", "-0", "+0", "000", "1", "-1", "+1", "0001",
		"9007199254740991", "9007199254740992", "9007199254740993", "9007199254740994",
		"-9007199254740993", "+9007199254740993", "0009007199254740993",
		"9223372036854775807", "9223372036854775808", "-9223372036854775808", "-9223372036854775809",
		"18446744073709551615", "18446744073709551616", "18446744073709551617",
		"100000000000000000000", "100000000000000000001",
		"179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368",
		"179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858369",
		"0.1", "0.5", "1.0", "9007199254740993.0", "9007199254740993.", ".5", "5.", "1e3", "1E300", "9007199254740993e0",
		"1e-400", "4e-324", "0x1p-2", "0x1p60", "1_0", "9_007_199_254_740_993",
		"NaN", "nan", "Inf", "-Inf", "+Infinity", "", "+", "-", "+-1", "--1", " 1", "1 ", "abc",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, original string) {

		// The helper is only ever given a value that the float parser produced from the text
		parsed, err := strconv.ParseFloat(original, 64)

		if err != nil {
			return
		}

		result := stringIsExactFloat64(original, parsed)

		// RULE: Text not written as a whole number keeps the "clean parse" rule
		if !wholeNumberText.MatchString(original) {
			if !result {
				t.Fatalf("stringIsExactFloat64(%q, %v) = false, for text that is not a whole number", original, parsed)
			}
			return
		}

		// A whole number that parses without error is finite
		if math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			t.Fatalf("the whole number %q parsed as %v", original, parsed)
		}

		// Oracle: read the text and the float64 as exact integers, and compare them
		given, ok := new(big.Int).SetString(strings.TrimPrefix(original, "+"), 10)

		if !ok {
			t.Fatalf("big.Int could not read the whole number %q", original)
		}

		held, accuracy := big.NewFloat(parsed).Int(nil)
		want := (accuracy == big.Exact) && (held.Cmp(given) == 0)

		if result != want {
			t.Fatalf("stringIsExactFloat64(%q, %v) = %v, but exact arithmetic reports %v", original, parsed, result, want)
		}

		// FloatOk reports the same value and the same answer
		if value, lossless := FloatOk(original, -1); (value != parsed) || (lossless != want) {
			t.Fatalf("FloatOk(%q) = (%v, %v); want (%v, %v)", original, value, lossless, parsed, want)
		}

		// Text that fits an int64 gets the answer the int64 gets
		if asInt, err := strconv.ParseInt(original, 10, 64); err == nil {
			if want := int64IsExactFloat64(asInt); result != want {
				t.Fatalf("stringIsExactFloat64(%q) = %v, but the int64 %d reports %v", original, result, asInt, want)
			}
		}

		// Leading zeros and an explicit sign change the spelling, and never the answer
		unsigned := strings.TrimLeft(original, "+-")

		for _, respelled := range []string{"000" + unsigned, "+" + unsigned, "-" + unsigned, "-000" + unsigned} {

			reparsed, err := strconv.ParseFloat(respelled, 64)

			if err != nil {
				t.Fatalf("%q parsed, but its respelling %q did not", original, respelled)
			}

			if stringIsExactFloat64(respelled, reparsed) != result {
				t.Fatalf("stringIsExactFloat64 disagrees between %q and %q", original, respelled)
			}
		}
	})
}

// FuzzStringIsExactFloat64_LargeWholeNumbers builds whole numbers from three parts, so that the
// fuzzer reaches the range above 2^53 that arbitrary text almost never spells.
func FuzzStringIsExactFloat64_LargeWholeNumbers(f *testing.F) {

	f.Add(uint64(1), uint16(53), uint64(0))
	f.Add(uint64(1), uint16(53), uint64(1))
	f.Add(uint64(1), uint16(64), uint64(1))
	f.Add(uint64(1<<53-1), uint16(11), uint64(0))
	f.Add(uint64(1<<53-1), uint16(11), uint64(1))
	f.Add(uint64(1<<53+1), uint16(0), uint64(0))
	f.Add(uint64(math.MaxUint64), uint16(0), uint64(0))
	f.Add(uint64(math.MaxUint64), uint16(959), uint64(0))
	f.Add(uint64(3), uint16(1022), uint64(0))
	f.Add(uint64(3), uint16(1023), uint64(0))

	f.Fuzz(func(t *testing.T, high uint64, shift uint16, low uint64) {

		// The number is (high << shift) + low, with the shift kept inside what a float64 can hold
		number := new(big.Int).SetUint64(high)
		number.Lsh(number, uint(shift%1024))
		number.Add(number, new(big.Int).SetUint64(low))

		for _, original := range []string{number.String(), "-" + number.String(), "+00" + number.String()} {

			parsed, err := strconv.ParseFloat(original, 64)

			// A number past the largest float64 is a range error, which FloatOk never passes on
			if err != nil {
				if _, lossless := FloatOk(original, -1); lossless {
					t.Fatalf("FloatOk(%q) reports lossless for text that does not parse", original)
				}
				continue
			}

			result := stringIsExactFloat64(original, parsed)

			// Oracle 1: the float64, read as an exact integer, is the number that was written
			held, accuracy := big.NewFloat(math.Abs(parsed)).Int(nil)
			want := (accuracy == big.Exact) && (held.Cmp(number) == 0)

			if result != want {
				t.Fatalf("stringIsExactFloat64(%q, %v) = %v, but exact arithmetic reports %v", original, parsed, result, want)
			}

			// Oracle 2: a float64 holds an integer exactly when its set bits span 53 or fewer
			span := 0
			if number.Sign() != 0 {
				span = number.BitLen() - int(number.TrailingZeroBits()) // #nosec G115 -- at most 1088
			}

			if want := span <= 53; result != want {
				t.Fatalf("stringIsExactFloat64(%q) = %v, but its bits span %d", original, result, span)
			}

			// FloatOk reports the same answer
			if _, lossless := FloatOk(original, -1); lossless != result {
				t.Fatalf("FloatOk(%q) reports %v, but stringIsExactFloat64 reports %v", original, lossless, result)
			}
		}
	})
}
