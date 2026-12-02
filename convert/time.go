package convert

import (
	"time"
)

// secondsThreshold separates seconds-based from milliseconds-based Unix
// timestamps. It is ~2065-01-24 in seconds, but only ~1970-02-04 in
// milliseconds, so any int64 above it is far more likely a millisecond value.
// Genuine seconds-based timestamps after that date are misread as milliseconds.
const secondsThreshold = 3000000000

// Time converts the value into a time.Time.
// It works with time.Time, Timer, ToTimer, string, int, int64, and whole float64 values.
// If the passed value cannot be converted, then the zero time is returned.
func Time(value any) time.Time {
	result, _ := TimeOk(value, time.Time{})
	return result
}

// TimeDefault converts the value into a time.Time.
// It works with time.Time, Timer, ToTimer, string, int, int64, and whole float64 values.
// If the passed value cannot be converted, then the defaultValue is returned.
func TimeDefault(value any, defaultValue time.Time) time.Time {
	result, _ := TimeOk(value, defaultValue)
	return result
}

// TimeOk converts the value into a time.Time.
// It works with time.Time, Timer, ToTimer, string, int, int64, and whole float64 values.
// It returns TRUE if the conversion was successful, and FALSE otherwise.
func TimeOk(value any, defaultValue time.Time) (time.Time, bool) {

	// NILCHECK: a nil value, or a nil pointer, holds nothing to convert
	if isNil(value) {
		return defaultValue, false
	}

	switch typed := value.(type) {

	case time.Time:
		return typed, true

	case Timer:
		return typed.Time(), true

	case ToTimer:
		return typed.ToTime(), true

	case string:

		if result, ok := TimeWithLocale(typed); ok {
			return result, true
		}

	case int:
		return TimeOk(int64(typed), defaultValue)

	case int64:

		// A value past the secondsThreshold is too large to be a seconds-based
		// timestamp, so treat it as milliseconds and divide down to seconds.
		if typed > secondsThreshold {
			return TimeOk(typed/1000, defaultValue)
		}

		// Otherwise the value is small enough to be seconds since the Unix epoch.
		return time.Unix(typed, 0).In(time.UTC), true

	case float64:

		// JSON decodes every number as a float64, so a whole one is read as an integer
		// timestamp. A fraction, NaN, or a value outside the int64 range is refused.
		if seconds, ok := Int64Ok(typed, 0); ok {
			return TimeOk(seconds, defaultValue)
		}
	}

	return defaultValue, false
}

// TimeWithLocale parses a string into a time.Time using the provided layout(s).
// If no layout is provided, it will use a list of common layouts, including RFC3339, RFC3339 (nano), HTTP timestamps, and others.
func TimeWithLocale(value string, layouts ...string) (time.Time, bool) {

	if len(layouts) == 0 {
		layouts = []string{time.RFC3339, time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02", time.RFC1123, time.RFC1123Z, time.RubyDate, time.UnixDate, time.RFC822, time.RFC822Z}
	}

	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, true
		}
	}

	return time.Time{}, false
}
