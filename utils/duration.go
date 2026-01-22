package utils

import (
	"fmt"
	"strings"
	"time"
)

// FormatDuration formats a duration with a precision suitable for human display.
func FormatDuration(d time.Duration) string {
	var parts []string

	secs := int64(d.Seconds())
	mins := secs / 60
	secs = secs % 60
	hours := mins / 60
	mins = mins % 60
	days := hours / 24
	hours = hours % 24

	if days > 0 {
		parts = append(parts, fmt.Sprintf("%d d", days))
	}

	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%d h", hours))
	}

	if mins > 0 {
		parts = append(parts, fmt.Sprintf("%d min", mins))
	}

	// No need to display anything more than minutes at this point.
	if days > 0 || hours > 0 {
		return strings.Join(parts, " ")
	}

	nanos := d.Nanoseconds()
	fract := func(exp int) float64 {
		divisor := pow1000(exp)
		return RoundWithPrecision(float64(nanos)/float64(divisor), 2)
	}

	if nanos == 0 || d > time.Second {
		// For durations > 5 min, we drop the fractional part.
		if d > 5*time.Minute {
			parts = append(parts, fmt.Sprintf("%d s", secs))
		} else {
			parts = append(parts, fmt.Sprintf("%v s", fract(3)))
		}
	} else if d > time.Millisecond {
		parts = append(parts, fmt.Sprintf("%v ms", fract(2)))
	} else if d > time.Microsecond {
		parts = append(parts, fmt.Sprintf("%v µs", fract(1)))
	} else {
		parts = append(parts, fmt.Sprintf("%v ns", fract(0)))
	}

	return strings.Join(parts, " ")
}

// pow1000 returns 1000^exp
func pow1000(exp int) int64 {
	result := int64(1)
	for i := 0; i < exp; i++ {
		result *= 1000
	}
	return result
}
