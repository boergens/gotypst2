package foundations

import (
	"fmt"
	"strings"
)

// Duration represents a positive or negative span of time.
// Internally stores nanoseconds as int64 (mirrors Go's time.Duration).
type Duration struct {
	// Nanoseconds. Corresponds to Rust's time::Duration internal representation.
	Field0 int64
}

const (
	nanosPerSecond = 1_000_000_000
	nanosPerMinute = 60 * nanosPerSecond
	nanosPerHour   = 60 * nanosPerMinute
	nanosPerDay    = 24 * nanosPerHour
	nanosPerWeek   = 7 * nanosPerDay
)

func (r Duration) IsZero() bool {
	return r.Field0 == 0
}

func (r Duration) Decompose() [5]int64 {
	tmp := r.Field0
	weeks := tmp / nanosPerWeek
	tmp -= weeks * nanosPerWeek
	days := tmp / nanosPerDay
	tmp -= days * nanosPerDay
	hours := tmp / nanosPerHour
	tmp -= hours * nanosPerHour
	minutes := tmp / nanosPerMinute
	tmp -= minutes * nanosPerMinute
	seconds := tmp / nanosPerSecond
	return [5]int64{weeks, days, hours, minutes, seconds}
}

func (r Duration) Construct(seconds int64, minutes int64, hours int64, days int64, weeks int64) Duration {
	nanos := seconds*nanosPerSecond +
		minutes*nanosPerMinute +
		hours*nanosPerHour +
		days*nanosPerDay +
		weeks*nanosPerWeek
	return Duration{Field0: nanos}
}

func (r Duration) Seconds() float64 {
	return float64(r.Field0) / float64(nanosPerSecond)
}

func (r Duration) Minutes() float64 {
	return r.Seconds() / 60.0
}

func (r Duration) Hours() float64 {
	return r.Seconds() / 3600.0
}

func (r Duration) Days() float64 {
	return r.Seconds() / 86400.0
}

func (r Duration) Weeks() float64 {
	return r.Seconds() / 604800.0
}

func (r Duration) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r Duration) Scope() Scope {
	return Scope{}
}

func (r Duration) Repr() string {
	parts := r.Decompose()
	weeks, days, hours, minutes, seconds := parts[0], parts[1], parts[2], parts[3], parts[4]
	var pieces []string
	if weeks != 0 {
		pieces = append(pieces, fmt.Sprintf("weeks: %d", weeks))
	}
	if days != 0 {
		pieces = append(pieces, fmt.Sprintf("days: %d", days))
	}
	if hours != 0 {
		pieces = append(pieces, fmt.Sprintf("hours: %d", hours))
	}
	if minutes != 0 {
		pieces = append(pieces, fmt.Sprintf("minutes: %d", minutes))
	}
	if seconds != 0 {
		pieces = append(pieces, fmt.Sprintf("seconds: %d", seconds))
	}
	if len(pieces) == 0 {
		return "duration()"
	}
	return "duration(" + strings.Join(pieces, ", ") + ")"
}

func (r Duration) Add(rhs Duration) Output {
	return Duration{Field0: r.Field0 + rhs.Field0}
}

func (r Duration) Sub(rhs Duration) Output {
	return Duration{Field0: r.Field0 - rhs.Field0}
}

func (r Duration) Neg() Output {
	return Duration{Field0: -r.Field0}
}

func (r Duration) Mul(rhs float64) Output {
	return Duration{Field0: int64(float64(r.Field0) * rhs)}
}

func (r Duration) Div(rhs float64) Output {
	return Duration{Field0: int64(float64(r.Field0) / rhs)}
}
