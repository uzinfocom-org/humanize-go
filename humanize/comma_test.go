package humanize

import (
	"testing"
)

func TestComma(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{0, "0"},
		{1, "1"},
		{123, "123"},
		{1234, "1,234"},
		{12345, "12,345"},
		{123456, "123,456"},
		{1234567, "1,234,567"},
		{12345678, "12,345,678"},
		{123456789, "123,456,789"},
		{-1234, "-1,234"},
		{-123456789, "-123,456,789"},
	}

	for _, tt := range tests {
		got := Comma(tt.input)
		if got != tt.want {
			t.Errorf("Comma(%d) = %s, want %s", tt.input, got, tt.want)
		}
	}
}

func TestCommaf(t *testing.T) {
	tests := []struct {
		input float64
		want  string
	}{
		{0.0, "0.00"},
		{1234.56, "1,234.56"},
		{123456.78, "123,456.78"},
		{1234567.89, "1,234,567.89"},
	}

	for _, tt := range tests {
		got := Commaf(tt.input)
		if got != tt.want {
			t.Errorf("Commaf(%f) = %s, want %s", tt.input, got, tt.want)
		}
	}
}