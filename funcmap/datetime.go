package funcmap

import (
	"time"

	"github.com/benpate/rosetta/convert"
)

// addDateFuncs registers the date and time helpers in the template funcmap.
func addDateFuncs(target map[string]any) {

	target["now"] = time.Now

	target["today"] = func() time.Time {
		return time.Now().Truncate(24 * time.Hour)
	}

	target["dateTime"] = func(value any) string {
		valueTime := convert.Time(value)
		if valueTime.IsZero() {
			return ""
		}
		return valueTime.Format("January 2, 2006 3:04 PM")
	}

	target["day"] = func(value any) string {
		valueTime := convert.Time(value)
		if valueTime.IsZero() {
			return ""
		}

		return valueTime.Format("2")
	}

	// epochDate returns a Unix timestamp in seconds, and zero for a value that holds no date
	target["epochDate"] = func(value any) int64 {
		valueTime := convert.Time(value)
		if valueTime.IsZero() {
			return 0
		}
		return valueTime.Unix()
	}

	target["isoDate"] = func(value any) string {
		valueTime := convert.Time(value)
		if valueTime.IsZero() {
			return ""
		}
		return valueTime.Format(time.RFC3339)
	}

	target["longDate"] = func(value any) string {
		valueTime := convert.Time(value)
		if valueTime.IsZero() {
			return ""
		}
		return valueTime.Format("Monday, January 2, 2006")
	}

	target["longMonth"] = func(value any) string {
		valueTime := convert.Time(value)
		if valueTime.IsZero() {
			return ""
		}
		return valueTime.Format("January")
	}

	target["shortDate"] = func(value any) string {
		valueTime := convert.Time(value)
		if valueTime.IsZero() {
			return ""
		}
		return valueTime.Format("Jan 2, 2006")
	}

	target["shortMonth"] = func(value any) string {
		valueTime := convert.Time(value)
		if valueTime.IsZero() {
			return ""
		}

		return valueTime.Format("Jan")
	}

	target["shortTime"] = func(value any) string {
		valueTime := convert.Time(value)

		if valueTime.IsZero() {
			return ""
		}
		return valueTime.Format("3:04 PM")
	}

	target["year"] = func(value any) string {

		if value == "" {
			return ""
		}

		valueTime := convert.Time(value)
		if valueTime.IsZero() {
			return ""
		}
		return valueTime.Format("2006")
	}

	target["yesterday"] = func() time.Time {
		return time.Now().Truncate(24*time.Hour).AddDate(0, 0, -1)
	}

}
