package utilities

import (
	"fmt"
	"time"
)

type TimeLabels struct {
	Now      string
	Second   string
	Seconds  string
	Minute   string
	Minutes  string
	Hour     string
	Hours    string
	Day      string
	Days     string
	Month    string
	Months   string
	Year     string
	Years    string
	Ago      string
	FromNow  string
	AMinute  string
	AnHour   string
	ADay     string
	AMonth   string
	AYear    string
}

func FormatRelativeTime(d time.Duration, labels TimeLabels) string {
	if d == 0 {
		return labels.Now
	}
	
	negative := d < 0
	if negative {
		d = -d
	}
	
	seconds := int(d.Seconds())
	var result string
	
	switch {
	case seconds < 2:
		result = labels.Now
	case seconds < 60:
		result = formatTimeValue(seconds, labels.Second, labels.Seconds)
	case seconds < 120:
		result = labels.AMinute
	case seconds < 3600:
		result = formatTimeValue(seconds/60, labels.Minute, labels.Minutes)
	case seconds < 7200:
		result = labels.AnHour
	case seconds < 86400:
		result = formatTimeValue(seconds/3600, labels.Hour, labels.Hours)
	case seconds < 172800:
		result = labels.ADay
	case seconds < 2592000:
		result = formatTimeValue(seconds/86400, labels.Day, labels.Days)
	case seconds < 5184000:
		result = labels.AMonth
	case seconds < 31536000:
		result = formatTimeValue(seconds/2592000, labels.Month, labels.Months)
	case seconds < 63072000:
		result = labels.AYear
	default:
		result = formatTimeValue(seconds/31536000, labels.Year, labels.Years)
	}
	
	if result == labels.Now {
		return result
	}
	
	suffix := labels.Ago
	if negative {
		suffix = labels.FromNow
		// Russian uses "через" before the time unit
		if labels.FromNow == "через" {
			return labels.FromNow + " " + result
		}
	}
	
	return result + " " + suffix
}

func formatTimeValue(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}