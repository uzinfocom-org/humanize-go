package humanize

import (
	"testing"
)

func TestBytes(t *testing.T) {
	tests := []struct {
		input uint64
		want  string
	}{
		{0, "0 B"},
		{1, "1 B"},
		{1024, "1 KB"},
		{1536, "1.5 KB"},
		{1048576, "1 MB"},
		{83886080, "84 MB"},
		{1073741824, "1.1 GB"},
	}

	for _, tt := range tests {
		got := Bytes(tt.input)
		if got != tt.want {
			t.Errorf("Bytes(%d) = %s, want %s", tt.input, got, tt.want)
		}
	}
}

func TestIBytes(t *testing.T) {
	tests := []struct {
		input uint64
		want  string
	}{
		{0, "0 B"},
		{1, "1 B"},
		{1024, "1 KiB"},
		{1536, "1.5 KiB"},
		{1048576, "1 MiB"},
		{83886080, "80 MiB"},
		{1073741824, "1 GiB"},
	}

	for _, tt := range tests {
		got := IBytes(tt.input)
		if got != tt.want {
			t.Errorf("IBytes(%d) = %s, want %s", tt.input, got, tt.want)
		}
	}
}