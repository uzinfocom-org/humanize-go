package utilities

import (
	"testing"
)

func TestCalculateExp(t *testing.T) {
	tests := []struct {
		s        float64
		base     float64
		maxUnits int
		want     int
	}{
		{1024, 1000, 7, 1},
		{1048576, 1000, 7, 2},
		{1000000000000000, 1000, 7, 5}, // log₁₀₀₀(10¹⁵) = 5
		{1, 1000, 7, 0},
	}

	for _, tt := range tests {
		got := CalculateExp(tt.s, tt.base, tt.maxUnits)
		if got != tt.want {
			t.Errorf("CalculateExp(%f, %f, %d) = %d, want %d", tt.s, tt.base, tt.maxUnits, got, tt.want)
		}
	}
}

func TestAbs(t *testing.T) {
	tests := []struct {
		input int
		want  int
	}{
		{0, 0},
		{5, 5},
		{-5, 5},
		{123, 123},
		{-123, 123},
	}

	for _, tt := range tests {
		got := Abs(tt.input)
		if got != tt.want {
			t.Errorf("Abs(%d) = %d, want %d", tt.input, got, tt.want)
		}
	}
}