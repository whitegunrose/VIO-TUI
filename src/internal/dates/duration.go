package dates

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// DurationHint is a short example list for the estimate field.
const DurationHint = "2h, +2h, in 2 hours, 1.5h, 45m"

// MaxDurationMinutes caps a duration at 999 hours.
const MaxDurationMinutes = 999 * 60

// durationRe reads an amount of time typed like the date parser's
// offsets: "2h", "+2h", "in 2 hours", and also half hours and minutes
// ("1.5h", "45m", "in 45 minutes").
var durationRe = regexp.MustCompile(`^(?:\+\s*|in\s+)?(\d+(?:\.\d+)?|\.\d+)\s*(hours?|hrs?|h|minutes?|mins?|m)$`)

// ParseDuration reads a time estimate and returns it in whole minutes,
// rounded to the nearest one. An empty text is 0 (no estimate).
func ParseDuration(text string) (int, error) {
	s := strings.ToLower(strings.TrimSpace(text))
	if s == "" {
		return 0, nil
	}
	m := durationRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("can't read %q; try %s", text, DurationHint)
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, fmt.Errorf("can't read %q; try %s", text, DurationHint)
	}
	if m[2][0] == 'h' {
		n *= 60
	}
	if n > MaxDurationMinutes {
		return 0, fmt.Errorf("%s is too long; the most is 999 hours", strings.TrimSpace(text))
	}
	return int(math.Round(n)), nil
}

// FormatDuration writes minutes the way ParseDuration reads them back:
// "2h", "1.5h" or "45m". Zero or less is "".
func FormatDuration(minutes int) string {
	switch {
	case minutes <= 0:
		return ""
	case minutes%60 == 0:
		return fmt.Sprintf("%dh", minutes/60)
	case minutes%30 == 0:
		return fmt.Sprintf("%d.5h", minutes/60)
	default:
		return fmt.Sprintf("%dm", minutes)
	}
}
