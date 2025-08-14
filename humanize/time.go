package humanize

import (
	"fmt"
	"time"
)

// Time formats a time.Time as a relative time string (e.g., "2 hours ago", "in 3 days")
func Time(t time.Time) string {
	return RelTime(t, time.Now(), "ago", "from now")
}

type timeUnit struct {
	seconds int
	single  string
	plural  string
	divisor int
}

var timeUnits = []timeUnit{
	{2, "now", "", 1},
	{60, "second", "seconds", 1},
	{120, "a minute", "", 1},
	{3600, "minute", "minutes", 60},
	{7200, "an hour", "", 1},
	{86400, "hour", "hours", 3600},
	{172800, "a day", "", 1},
	{2592000, "day", "days", 86400},
	{5184000, "a month", "", 1},
	{31536000, "month", "months", 2592000},
	{63072000, "a year", "", 1},
	{0, "year", "years", 31536000},
}

// RelTime formats time a relative to time b
func RelTime(a, b time.Time, aBeforeBLabel, aAfterBLabel string) string {
	duration := b.Sub(a)
	
	var label string
	if duration < 0 {
		// a is after b, so from b's perspective a is in the future
		duration = -duration
		label = aAfterBLabel
	} else {
		// a is before b, so from b's perspective a is in the past
		label = aBeforeBLabel
	}

	seconds := int(duration.Seconds())
	unit := findTimeUnit(seconds)

	return formatTimeUnit(seconds, unit, label)
}

func findTimeUnit(seconds int) timeUnit {
	for _, unit := range timeUnits {
		if unit.seconds == 0 || seconds < unit.seconds {
			return unit
		}
	}
	return timeUnits[len(timeUnits)-1]
}

func formatTimeUnit(seconds int, unit timeUnit, label string) string {
	if unit.single == "now" {
		return "now"
	}

	if unit.plural == "" {
		return fmt.Sprintf("%s %s", unit.single, label)
	}

	value := seconds / unit.divisor
	if value == 1 {
		return fmt.Sprintf("%d %s %s", value, unit.single, label)
	}
	return fmt.Sprintf("%d %s %s", value, unit.plural, label)
}
