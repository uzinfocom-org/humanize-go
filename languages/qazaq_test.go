package languages

import (
	"testing"
)

func TestQazaq(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "nól"},
		{1, "bir"},
		{2, "eki"},
		{10, "on"},
		{11, "on bir"},
		{19, "on toǵız"},
		{42, "qırq eki"},
		{50, "elúw"},
		{100, "júz"},
		{101, "bir júz bir"},
		{111, "bir júz on bir"},
		{1000, "bir mıń"},
		{1001, "bir mıń bir"},
		{1010, "bir mıń on"},
		{1100, "bir mıń bir júz"},
		{1000000, "bir million"},
		{1000001, "bir million bir"},
		{1000010, "bir million on"},
		{1000011, "bir million on bir"},
		{1111111, "bir million bir júz on bir mıń bir júz on bir"},
		{-123, "minus bir júz jigirma úsh"},
	}

	for _, tt := range tests {
		value := Qazaq.IntToWords(tt.n)
		if value != tt.want {
			t.Errorf("Qazaq.IntToWords(%v) = %s, want %s", tt.n, value, tt.want)
		}
	}
}