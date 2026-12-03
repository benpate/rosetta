package funcmap

import (
	"math"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
)

// addMathFuncs registers the arithmetic helpers in the template funcmap.
func addMathFuncs(target map[string]any) {

	target["add"] = func(a any, b any) int {
		return convert.Int(a) + convert.Int(b)
	}

	target["subtract"] = func(a any, b any) int {
		return convert.Int(a) - convert.Int(b)
	}

	target["multiply"] = func(a any, b any) int64 {
		return convert.Int64(a) * convert.Int64(b)
	}

	// divide returns a / b as a whole number, and zero when b is zero
	target["divide"] = func(a any, b any) int64 {

		divisor := convert.Int64(b)

		if divisor == 0 {
			derp.Report(derp.Internal("funcmap.divide", "Cannot divide by zero"))
			return 0
		}

		return convert.Int64(a) / divisor
	}

	target["inc"] = func(a any) int {
		return convert.Int(a) + 1
	}

	target["min"] = func(values ...any) int {
		var result = math.MaxInt
		for _, value := range values {
			if value32 := convert.Int(value); value32 < result {
				result = value32
			}
		}
		return result
	}

	target["max"] = func(values ...any) int {
		var result = math.MinInt
		for _, value := range values {
			if value32 := convert.Int(value); value32 > result {
				result = value32
			}
		}
		return result
	}

	target["int"] = func(value any) int {
		return convert.Int(value)
	}

	target["int64"] = func(value any) int64 {
		return convert.Int64(value)
	}

	target["float"] = func(value any) float64 {
		return convert.Float(value)
	}
}
