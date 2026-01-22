package syntax

// FileId is a 16-bit interned file identifier.
// Zero is invalid (used for detached spans).
type FileId uint16

// FromRaw creates a FileId from a raw uint16 value.
// The value must be non-zero.
func (FileId) FromRaw(v uint16) FileId {
	return FileId(v)
}

// IntoRaw returns the raw uint16 value.
func (id FileId) IntoRaw() uint16 {
	return uint16(id)
}

// IsValid returns whether this is a valid (non-zero) file ID.
func (id FileId) IsValid() bool {
	return id != 0
}

// Span defines a range in a file.
//
// This is used throughout the compiler to track which source section an
// element stems from or an error applies to.
//
// Spans come in two flavors: Numbered spans and raw range spans.
//
// # Numbered spans
// Typst source files use numbered spans. Rather than using byte ranges,
// which shift a lot as you type, each AST node gets a unique number.
//
// # Raw range spans
// Non Typst-files use raw ranges instead of numbered spans. The maximum
// encodable value for start and end is 2^23.
type Span struct {
	Bits uint64 // The raw span data (exported for portcheck compatibility)
}

// Span constants
const (
	spanDetached      uint64 = 1
	spanNumberBits           = 48
	spanFileIDShift          = spanNumberBits
	spanNumberMask    uint64 = (1 << spanNumberBits) - 1
	spanRangeBase     uint64 = 1 << 47 // FULL.end
	spanRangePartBits        = 23
	spanRangePartMask uint64 = (1 << spanRangePartBits) - 1
)

// Detached creates a span that does not point into any file.
func Detached() Span {
	return Span{Bits: spanDetached}
}

// FromNumber creates a new span from a file id and a number.
// Returns zero Span if number is not in valid range [2, 2^47).
func (Span) FromNumber(id FileId, number uint64) Span {
	if number < 2 || number >= spanRangeBase {
		return Span{}
	}
	return packSpan(id, number)
}

// FromRange creates a new span from a raw byte range instead of a span number.
// If one of the range's parts exceeds the maximum value (2^23), it is saturated.
func (Span) FromRange(id FileId, start, end int) Span {
	const max = 1 << spanRangePartBits
	s := uint64(start)
	e := uint64(end)
	if s > max {
		s = max
	}
	if e > max {
		e = max
	}
	number := (s << spanRangePartBits) | e
	return packSpan(id, spanRangeBase+number)
}

// FromRaw constructs a Span from a raw number.
// Should only be used with numbers retrieved via IntoRaw.
func (Span) FromRaw(v uint64) Span {
	return Span{Bits: v}
}

// packSpan packs a file ID and the low bits into a span.
func packSpan(id FileId, low uint64) Span {
	bits := (uint64(id) << spanFileIDShift) | low
	return Span{Bits: bits}
}

// IsDetached returns whether the span is detached.
func (s Span) IsDetached() bool {
	return s.Bits == spanDetached
}

// Id returns the id of the file the span points into.
// Returns 0 (invalid FileId) if the span is detached.
func (s Span) Id() FileId {
	v := uint16(s.Bits >> spanFileIDShift)
	return FileId(v)
}

// Number returns the unique number of the span within its Source.
func (s Span) Number() uint64 {
	return s.Bits & spanNumberMask
}

// Range extracts a raw byte range from the span, if it is a raw range span.
// Returns (-1, -1) if this is not a raw range span.
func (s Span) Range() (start, end int) {
	number := s.Number()
	if number < spanRangeBase {
		return -1, -1
	}
	number -= spanRangeBase
	start = int(number >> spanRangePartBits)
	end = int(number & spanRangePartMask)
	return start, end
}

// IntoRaw extracts the raw underlying number.
func (s Span) IntoRaw() uint64 {
	return s.Bits
}

// Or returns other if s is detached and s otherwise.
func (s Span) Or(other Span) Span {
	if s.IsDetached() {
		return other
	}
	return s
}

// Find finds the first non-detached span in the slice.
// Returns a detached span if none found.
func Find(spans []Span) Span {
	for _, span := range spans {
		if !span.IsDetached() {
			return span
		}
	}
	return Detached()
}

// Spanned is a value with a span locating it in the source code.
type Spanned[T any] struct {
	V    T
	Span Span
}

// New creates a new Spanned instance from a value and its span.
func (Spanned[T]) New(v T, span Span) Spanned[T] {
	return Spanned[T]{V: v, Span: span}
}

// SpannedDetached creates a new instance with a span that does not point into any file.
func SpannedDetached[T any](v T) Spanned[T] {
	return Spanned[T]{V: v, Span: Detached()}
}

// AsRef converts from Spanned[T] to Spanned[*T].
func (s Spanned[T]) AsRef() Spanned[*T] {
	return Spanned[*T]{V: &s.V, Span: s.Span}
}

// Map maps the value using a function.
func Map[T, U any](s Spanned[T], f func(T) U) Spanned[U] {
	return Spanned[U]{V: f(s.V), Span: s.Span}
}
