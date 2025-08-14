package languages

import (
	"testing"
)

func TestEng(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "zero"},
		{1, "one"},
		{2, "two"},
		{10, "ten"},
		{11, "ten one"},
		{19, "ten nine"},
		{42, "forty two"},
		{100, "hundred"},
		{101, "one hundred one"},
		{111, "one hundred ten one"},
		{1000, "one thousand"},
		{1001, "one thousand one"},
		{1010, "one thousand ten"},
		{1100, "one thousand one hundred"},
		{1000000, "one million"},
		{1000001, "one million one"},
		{1000010, "one million ten"},
		{1000011, "one million ten one"},
		{1111111, "one million one hundred ten one thousand one hundred ten one"},
		{-123, "minus one hundred twenty three"},
	}

	for _, tt := range tests {
		value := Eng.IntToWords(tt.n)
		if value != tt.want {
			t.Errorf("Eng.IntToWords(%v) = %s, want %s", tt.n, value, tt.want)
		}
	}
}