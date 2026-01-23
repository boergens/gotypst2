package foundations

import "fmt"

// datetimeKind distinguishes the three variants of Datetime.
type datetimeKind int

const (
	datetimeKindDate     datetimeKind = iota + 1
	datetimeKindTime
	datetimeKindDatetime
)

// Datetime represents a date, a time, or a combination of both.
type Datetime struct {
	kind   datetimeKind
	year   int32
	month  uint8
	day    uint8
	hour   uint8
	minute uint8
	second uint8
}

type DisplayPattern struct {
	Field0 Str
	Field1 OwnedFormatItem
}

// isValidDate checks whether the given year/month/day combination is valid.
func isValidDate(year int32, month, day uint8) bool {
	if month < 1 || month > 12 || day < 1 {
		return false
	}
	maxDay := daysInMonth(year, month)
	return day <= maxDay
}

// daysInMonth returns the number of days in the given month/year.
func daysInMonth(year int32, month uint8) uint8 {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isLeapYear(year) {
			return 29
		}
		return 28
	default:
		return 0
	}
}

// isLeapYear returns whether the given year is a leap year.
func isLeapYear(year int32) bool {
	return (year%4 == 0 && year%100 != 0) || (year%400 == 0)
}

// isValidTime checks whether the given hour/minute/second combination is valid.
func isValidTime(hour, minute, second uint8) bool {
	return hour < 24 && minute < 60 && second < 60
}

func (r Datetime) FromYmd(year int32, month uint8, day uint8) *Datetime {
	if !isValidDate(year, month, day) {
		return nil
	}
	dt := Datetime{
		kind:  datetimeKindDate,
		year:  year,
		month: month,
		day:   day,
	}
	return &dt
}

func (r Datetime) FromHms(hour uint8, minute uint8, second uint8) *Datetime {
	if !isValidTime(hour, minute, second) {
		return nil
	}
	dt := Datetime{
		kind:   datetimeKindTime,
		hour:   hour,
		minute: minute,
		second: second,
	}
	return &dt
}

func (r Datetime) FromYmdHms(year int32, month uint8, day uint8, hour uint8, minute uint8, second uint8) *Datetime {
	if !isValidDate(year, month, day) || !isValidTime(hour, minute, second) {
		return nil
	}
	dt := Datetime{
		kind:   datetimeKindDatetime,
		year:   year,
		month:  month,
		day:    day,
		hour:   hour,
		minute: minute,
		second: second,
	}
	return &dt
}

// Blocked: Dict.Get returns StrResult (empty struct), can't extract string values.
func (r Datetime) FromTomlDict(dict Dict) *Datetime { panic("unimplemented") }

func (r Datetime) Kind() interface{} {
	switch r.kind {
	case datetimeKindDate:
		return "date"
	case datetimeKindTime:
		return "time"
	case datetimeKindDatetime:
		return "datetime"
	default:
		return "unknown"
	}
}

// Blocked: HintedStrResult is an empty placeholder struct, can't return meaningful data.
func (r Datetime) Construct(year *int32, month *Month, day *uint8, hour *uint8, minute *uint8, second *uint8) HintedStrResult {
	panic("unimplemented")
}

// Blocked: depends on Engine type from library package (circular import).
func (r Datetime) Today(engine Engine, offset Smart) StrResult { panic("unimplemented") }

// Blocked: StrResult is an empty placeholder struct, can't return formatted string.
func (r Datetime) Display(pattern Smart) StrResult { panic("unimplemented") }

func (r Datetime) Year() *int32 {
	switch r.kind {
	case datetimeKindDate, datetimeKindDatetime:
		y := r.year
		return &y
	default:
		return nil
	}
}

func (r Datetime) Month() *uint8 {
	switch r.kind {
	case datetimeKindDate, datetimeKindDatetime:
		m := r.month
		return &m
	default:
		return nil
	}
}

func (r Datetime) Weekday() *uint8 {
	switch r.kind {
	case datetimeKindDate, datetimeKindDatetime:
		wd := calcWeekday(r.year, r.month, r.day)
		return &wd
	default:
		return nil
	}
}

// calcWeekday returns the day of the week (Monday=1 through Sunday=7)
// using Tomohiko Sakamoto's algorithm.
func calcWeekday(year int32, month, day uint8) uint8 {
	// Sakamoto's algorithm gives 0=Sunday, 1=Monday, ..., 6=Saturday.
	t := [12]int{0, 3, 2, 5, 0, 3, 5, 1, 4, 6, 2, 4}
	y := year
	if month < 3 {
		y--
	}
	m := int(month)
	d := int(day)
	w := (int(y) + int(y)/4 - int(y)/100 + int(y)/400 + t[m-1] + d) % 7
	// Convert from 0=Sunday to Monday=1..Sunday=7
	if w == 0 {
		return 7
	}
	return uint8(w)
}

func (r Datetime) Day() *uint8 {
	switch r.kind {
	case datetimeKindDate, datetimeKindDatetime:
		d := r.day
		return &d
	default:
		return nil
	}
}

func (r Datetime) Hour() *uint8 {
	switch r.kind {
	case datetimeKindTime, datetimeKindDatetime:
		h := r.hour
		return &h
	default:
		return nil
	}
}

func (r Datetime) Minute() *uint8 {
	switch r.kind {
	case datetimeKindTime, datetimeKindDatetime:
		m := r.minute
		return &m
	default:
		return nil
	}
}

func (r Datetime) Second() *uint8 {
	switch r.kind {
	case datetimeKindTime, datetimeKindDatetime:
		s := r.second
		return &s
	default:
		return nil
	}
}

func (r Datetime) Ordinal() *uint16 {
	switch r.kind {
	case datetimeKindDate, datetimeKindDatetime:
		ord := calcOrdinal(r.year, r.month, r.day)
		return &ord
	default:
		return nil
	}
}

// calcOrdinal returns the day-of-year (1-based) for the given date.
func calcOrdinal(year int32, month, day uint8) uint16 {
	var total uint16
	for m := uint8(1); m < month; m++ {
		total += uint16(daysInMonth(year, m))
	}
	total += uint16(day)
	return total
}

// Blocked: NativeFuncData constructor requires macro-generated function registration.
func (r Datetime) Constructor() *NativeFuncData { panic("unimplemented") }

// Blocked: Scope requires macro-generated scope registration.
func (r Datetime) Scope() Scope { panic("unimplemented") }

func (r Datetime) Repr() string {
	var parts []string
	if y := r.Year(); y != nil {
		parts = append(parts, fmt.Sprintf("year: %d", *y))
	}
	if m := r.Month(); m != nil {
		parts = append(parts, fmt.Sprintf("month: %d", *m))
	}
	if d := r.Day(); d != nil {
		parts = append(parts, fmt.Sprintf("day: %d", *d))
	}
	if h := r.Hour(); h != nil {
		parts = append(parts, fmt.Sprintf("hour: %d", *h))
	}
	if mi := r.Minute(); mi != nil {
		parts = append(parts, fmt.Sprintf("minute: %d", *mi))
	}
	if s := r.Second(); s != nil {
		parts = append(parts, fmt.Sprintf("second: %d", *s))
	}
	result := "datetime("
	for i, p := range parts {
		if i > 0 {
			result += ", "
		}
		result += p
	}
	result += ")"
	return result
}

// Blocked: Output is typed as Bytes, but Rust's Add output is Self (Datetime).
func (r Datetime) Add(rhs Duration) Output { panic("unimplemented") }

// Blocked: Output is typed as Bytes, but Rust's Sub output is Self (Datetime) or Duration.
func (r Datetime) Sub(rhs Duration) Output { panic("unimplemented") }
