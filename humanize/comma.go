package humanize

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/uzinfocom-org/humanize-go/utilities"
)

// Comma formats an integer with commas for thousands separator
func Comma(n int64) string {
	if n == 0 {
		return "0"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	s := strconv.FormatInt(n, 10)
	result := addCommas(s)
	
	if negative {
		result = "-" + result
	}
	
	return result
}

// Commaf formats a float with commas for thousands separator
func Commaf(n float64) string {
	s := fmt.Sprintf("%.2f", n)
	parts := strings.Split(s, ".")
	parts[0] = addCommas(parts[0])
	return strings.Join(parts, ".")
}

func addCommas(s string) string {
	n := len(s)
	if n <= 3 {
		return s
	}

	return utilities.Reverse(insertCommasReversed(utilities.Reverse(s)))
}

func insertCommasReversed(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && i%3 == 0 {
			result.WriteRune(',')
		}
		result.WriteRune(r)
	}
	return result.String()
}