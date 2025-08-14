package humanize

import (
	"testing"
)

func TestShortNumber(t *testing.T) {
	tests := []struct {
		input float64
		want  string
	}{
		{0, "0"},
		{1, "1"},
		{123, "123"},
		{999, "999"},
		{1000, "1.00K"},
		{1234, "1.23K"},
		{12345, "12.3K"},
		{123456, "123K"},
		{1000000, "1.00M"},
		{1234567, "1.23M"},
		{12345678, "12.3M"},
		{123456789, "123M"},
		{1000000000, "1.00B"},
		{1234567890, "1.23B"},
		{12345678901, "12.3B"},
		{123456789012, "123B"},
		{1000000000000, "1.00T"},
		{-1234, "-1.23K"},
		{-1234567, "-1.23M"},
	}

	for _, tt := range tests {
		got := ShortNumber(tt.input)
		if got != tt.want {
			t.Errorf("ShortNumber(%f) = %s, want %s", tt.input, got, tt.want)
		}
	}
}

func TestShortInt(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{0, "0"},
		{123, "123"},
		{1234, "1.23K"},
		{1234567, "1.23M"},
		{1234567890, "1.23B"},
		{-1234567, "-1.23M"},
	}

	for _, tt := range tests {
		got := ShortInt(tt.input)
		if got != tt.want {
			t.Errorf("ShortInt(%d) = %s, want %s", tt.input, got, tt.want)
		}
	}
}