package humanize

import (
	"fmt"
	"math"
)

var siPrefixes = []string{
	"y", // yocto - 10^-24
	"z", // zepto - 10^-21
	"a", // atto - 10^-18
	"f", // femto - 10^-15
	"p", // pico - 10^-12
	"n", // nano - 10^-9
	"μ", // micro - 10^-6
	"m", // milli - 10^-3
	"",  // unit - 10^0
	"K", // kilo - 10^3
	"M", // mega - 10^6
	"G", // giga - 10^9
	"T", // tera - 10^12
	"P", // peta - 10^15
	"E", // exa - 10^18
	"Z", // zetta - 10^21
	"Y", // yotta - 10^24
}

// SI formats a number using SI notation (e.g., 1.23M, 456K)
func SI(n float64, unit string) string {
	if n == 0 {
		return "0" + unit
	}

	negative := n < 0
	if negative {
		n = -n
	}

	exp := int(math.Floor(math.Log10(n) / 3))

	// Clamp to available prefixes
	if exp < -8 {
		exp = -8
	} else if exp > 8 {
		exp = 8
	}

	val := n / math.Pow(1000, float64(exp))
	prefix := siPrefixes[exp+8] // offset by 8 to get correct index

	result := ""
	if val >= 100 {
		result = fmt.Sprintf("%.0f%s%s", val, prefix, unit)
	} else if val >= 10 {
		result = fmt.Sprintf("%.1f%s%s", val, prefix, unit)
	} else {
		result = fmt.Sprintf("%.2f%s%s", val, prefix, unit)
	}

	if negative {
		result = "-" + result
	}

	return result
}

// SIShort formats a number using SI notation without units (for general numbers)
func SIShort(n float64) string {
	return SI(n, "")
}
