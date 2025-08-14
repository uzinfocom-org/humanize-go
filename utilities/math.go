package utilities

import (
	"math"
)

// CalculateExp finds the appropriate scale exponent for a number
func CalculateExp(s, base float64, maxUnits int) int {
	logn := math.Log(s) / math.Log(base)
	exp := int(math.Floor(logn))
	if exp >= maxUnits {
		exp = maxUnits - 1
	}
	return exp
}

// Abs returns the absolute value of an integer
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}