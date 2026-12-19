package dates

import "testing"

func TestParseDurationUS22(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"2h", 120, true},
		{"+2h", 120, true},
		{"in 2 hours", 120, true},
		{"In 1 Hour", 60, true},
		{"3 hrs", 180, true},
		{"1.5h", 90, true},
		{".5h", 30, true},
		{"45m", 45, true},
		{"45 min", 45, true},
		{"in 45 minutes", 45, true},
		{"0.25h", 15, true},
		{"  ", 0, true},
		{"", 0, true},
		{"0h", 0, true},
		{"999h", 59940, true},
		{"1000h", 0, false},
		{"2", 0, false},
		{"two hours", 0, false},
		{"-2h", 0, false},
		{"2d", 0, false},
		{"1h30m", 0, false},
	}
	for _, c := range cases {
		got, err := ParseDuration(c.in)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("ParseDuration(%q) = %d, %v; want %d, ok %v", c.in, got, err, c.want, c.ok)
		}
	}
}

func TestFormatDurationUS22(t *testing.T) {
	for minutes, want := range map[int]string{0: "", -5: "", 45: "45m", 60: "1h", 90: "1.5h", 95: "95m", 150: "2.5h", 600: "10h"} {
		if got := FormatDuration(minutes); got != want {
			t.Errorf("FormatDuration(%d) = %q, want %q", minutes, got, want)
		}
	}
}
