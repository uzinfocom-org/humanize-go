package humanize

import (
	"fmt"

	"github.com/uzinfocom-org/humanize-go/utilities"
)

type scale struct {
	limit   float64
	divisor float64
	suffix  string
}

var shortScales = []scale{
	{1000, 1, ""},
	{1000000, 1000, "K"},
	{1000000000, 1000000, "M"},
	{1000000000000, 1000000000, "B"},
	{0, 1000000000000, "T"},
}

// ShortNumber converts large numbers to short form (e.g., 1.2K, 5.4M, 2.1B)
func ShortNumber(n float64) string {
	if n == 0 {
		return "0"
	}

	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}

	scale := findScale(n)
	val := n / scale.divisor

	return sign + formatShortValue(val, scale.suffix)
}

func findScale(n float64) scale {
	for _, s := range shortScales {
		if s.limit == 0 || n < s.limit {
			return s
		}
	}
	return shortScales[len(shortScales)-1]
}

func formatShortValue(val float64, suffix string) string {
	if suffix == "" {
		if utilities.IsWholeNumber(val) {
			return fmt.Sprintf("%.0f", val)
		}
		return fmt.Sprintf("%.1f", val)
	}

	precision := choosePrecision(val)
	return fmt.Sprintf("%.*f%s", precision, val, suffix)
}

func choosePrecision(val float64) int {
	if val >= 100 {
		return 0
	}
	if val >= 10 {
		return 1
	}
	return 2
}

// ShortInt converts integers to short form
func ShortInt(n int64) string {
	return ShortNumber(float64(n))
}
