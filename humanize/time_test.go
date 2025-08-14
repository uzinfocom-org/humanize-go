package humanize

import (
	"testing"
	"time"
)

func TestTime(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		input time.Time
		want  string
	}{
		{now, "now"},
		{now.Add(-30 * time.Second), "30 seconds ago"},
		{now.Add(-1 * time.Minute), "a minute ago"},
		{now.Add(-30 * time.Minute), "30 minutes ago"},
		{now.Add(-1 * time.Hour), "an hour ago"},
		{now.Add(-5 * time.Hour), "5 hours ago"},
		{now.Add(-24 * time.Hour), "a day ago"},
		{now.Add(-48 * time.Hour), "2 days ago"},
		{now.Add(30 * time.Second), "30 seconds from now"},
		{now.Add(1 * time.Minute), "a minute from now"},
		{now.Add(30 * time.Minute), "30 minutes from now"},
		{now.Add(1 * time.Hour), "an hour from now"},
		{now.Add(5 * time.Hour), "5 hours from now"},
		{now.Add(24 * time.Hour), "a day from now"},
		{now.Add(48 * time.Hour), "2 days from now"},
	}

	for _, tt := range tests {
		got := Time(tt.input)
		if got != tt.want {
			t.Errorf("Time(%v) = %s, want %s", tt.input, got, tt.want)
		}
	}
}