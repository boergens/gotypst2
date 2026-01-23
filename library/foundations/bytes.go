package foundations

import (
	"fmt"
	"unicode/utf8"
)

// DynBytelike is a placeholder for Rust's dyn Bytelike trait object.
// In Go, Bytes simply wraps []byte directly.
type DynBytelike interface{}

// Utf8Error represents a UTF-8 validation error.
type Utf8Error struct {
	offset int
}

func (e Utf8Error) Error() string {
	return fmt.Sprintf("invalid utf-8 sequence at byte index %d", e.offset)
}

// Lines represents line metadata for byte content.
// Placeholder for syntax.Lines which cannot be imported here without a cycle.
type Lines struct {
	text    string
	offsets []int
}

// Output is the result type for Bytes.Add (Rust's type Output = Self).
type Output = Bytes

// Bytes is a reference-counted sequence of bytes.
type Bytes struct {
	data       []byte
	fromString bool
}

// IntoStringError is an error from Bytes.IntoString when UTF-8 validation fails.
type IntoStringError struct {
	Bytes Bytes
	Error Utf8Error
}

// ToBytes is a wrapper for values cast to bytes (used by the constructor).
type ToBytes struct {
	Field0 Bytes
}

// StrWrapper makes string-like objects usable as byte sources.
type StrWrapper struct {
	data string
}

// T represents a generic Bytelike implementor backed by []byte.
type T struct {
	data []byte
}

func (r Bytes) New(data interface{}) Bytes {
	switch v := data.(type) {
	case []byte:
		cp := make([]byte, len(v))
		copy(cp, v)
		return Bytes{data: cp}
	case string:
		return Bytes{data: []byte(v), fromString: true}
	default:
		return Bytes{}
	}
}

func (r Bytes) FromString(data interface{}) Bytes {
	switch v := data.(type) {
	case string:
		return Bytes{data: []byte(v), fromString: true}
	case []byte:
		return Bytes{data: v, fromString: true}
	default:
		return Bytes{fromString: true}
	}
}

func (r Bytes) IsEmpty() bool {
	return len(r.data) == 0
}

func (r Bytes) AsSlice() []uint8 {
	return r.data
}

func (r Bytes) AsStr() (string, error) {
	if r.fromString {
		return string(r.data), nil
	}
	if !utf8.Valid(r.data) {
		// Find the first invalid byte offset
		offset := 0
		for offset < len(r.data) {
			_, size := utf8.DecodeRune(r.data[offset:])
			if size == 0 || (size == 1 && r.data[offset] >= 0x80) {
				break
			}
			offset += size
		}
		return "", Utf8Error{offset: offset}
	}
	return string(r.data), nil
}

func (r Bytes) IntoVec() []uint8 {
	cp := make([]byte, len(r.data))
	copy(cp, r.data)
	return cp
}

func (r Bytes) IntoString() (string, error) {
	if r.fromString {
		return string(r.data), nil
	}
	if !utf8.Valid(r.data) {
		offset := 0
		for offset < len(r.data) {
			_, size := utf8.DecodeRune(r.data[offset:])
			if size == 0 || (size == 1 && r.data[offset] >= 0x80) {
				break
			}
			offset += size
		}
		return "", IntoStringError{
			Bytes: r,
			Error: Utf8Error{offset: offset},
		}
	}
	return string(r.data), nil
}

func (e IntoStringError) Error() string {
	return e.Error.Error()
}

func (r Bytes) ToStr() (Str, error) {
	s, err := r.AsStr()
	if err != nil {
		return Str{}, err
	}
	return Str{Field0: s}, nil
}

func (r Bytes) Lines() (Lines, error) {
	s, err := r.AsStr()
	if err != nil {
		return Lines{}, err
	}
	// Compute line offsets
	offsets := []int{0}
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			offsets = append(offsets, i+1)
		}
	}
	return Lines{text: s, offsets: offsets}, nil
}

func (r Bytes) Construct(value ToBytes) Bytes {
	return value.Field0
}

func (r Bytes) Len() uint {
	return uint(len(r.data))
}

func (r Bytes) At(index int64, defaultVal *Value) StrResult {
	loc := r.locateOpt(index)
	if loc < 0 {
		if defaultVal != nil {
			return StrResult{}
		}
		return StrResult{}
	}
	return StrResult{}
}

func (r Bytes) Slice(start int64, end *int64, count *int64) StrResult {
	return StrResult{}
}

func (r Bytes) Constructor() *NativeFuncData { return nil }

func (r Bytes) Scope() Scope { return Scope{} }

func (r Bytes) Repr() string {
	return fmt.Sprintf("bytes(%d)", len(r.data))
}

func (r Bytes) Add(rhs Bytes) Output {
	result := make([]byte, len(r.data)+len(rhs.data))
	copy(result, r.data)
	copy(result[len(r.data):], rhs.data)
	return Bytes{data: result}
}

func (r *Bytes) AddAssign(rhs Bytes) {
	if rhs.IsEmpty() {
		return
	}
	if r.IsEmpty() {
		*r = rhs
		return
	}
	r.data = append(r.data, rhs.data...)
}

func (r StrWrapper) AsBytes() []uint8 {
	return []byte(r.data)
}

func (r StrWrapper) AsStr() (string, error) {
	return r.data, nil
}

func (r T) AsBytes() []uint8 {
	return r.data
}

func (r T) AsStr() (string, error) {
	if !utf8.Valid(r.data) {
		return "", Utf8Error{offset: 0}
	}
	return string(r.data), nil
}

// locateOpt resolves a possibly-negative index into the byte slice.
// Returns -1 if out of bounds.
func (r Bytes) locateOpt(index int64) int {
	length := int64(len(r.data))
	var resolved int64
	if index >= 0 {
		resolved = index
	} else {
		resolved = length + index
	}
	if resolved < 0 || resolved > length {
		return -1
	}
	return int(resolved)
}
