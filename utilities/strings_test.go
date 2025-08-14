package utilities

import (
	"testing"
)

func TestReverse(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"a", "a"},
		{"ab", "ba"},
		{"hello", "olleh"},
		{"12345", "54321"},
		{"🌍🚀", "🚀🌍"},
	}

	for _, tt := range tests {
		got := Reverse(tt.input)
		if got != tt.want {
			t.Errorf("Reverse(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestIsWholeNumber(t *testing.T) {
	tests := []struct {
		input float64
		want  bool
	}{
		{0.0, true},
		{1.0, true},
		{1.5, false},
		{123.0, true},
		{123.1, false},
		{-5.0, true},
		{-5.5, false},
	}

	for _, tt := range tests {
		got := IsWholeNumber(tt.input)
		if got != tt.want {
			t.Errorf("IsWholeNumber(%f) = %t, want %t", tt.input, got, tt.want)
		}
	}
}