package utilities

import (
	"fmt"
	"math"
)

func FormatBytes(bytes uint64, binary bool, units []string) string {
	if bytes == 0 {
		return "0 " + units[0]
	}
	
	base := 1000.0
	if binary {
		base = 1024.0
	}
	
	exp := CalculateExp(float64(bytes), base, len(units))
	val := float64(bytes) / math.Pow(base, float64(exp))
	
	if val >= 10 || IsWholeNumber(val) {
		return fmt.Sprintf("%.0f %s", val, units[exp])
	}
	return fmt.Sprintf("%.1f %s", val, units[exp])
}