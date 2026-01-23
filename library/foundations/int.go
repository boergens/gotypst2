package foundations

import (
	"encoding/binary"
	"fmt"
)

// Endianness represents the byte order for int/float byte conversions.
type Endianness int

const (
	EndiannessBig    Endianness = iota
	EndiannessLittle
)

type ToInt int

// I64 is a type marker for int64 scope methods.
// In Rust, these are scope methods on the built-in i64 type.
type I64 struct {
	value int64
}

// Blocked: StrResult is an empty placeholder struct, can't return meaningful data.
func ConvertFloatToInt(f float64) StrResult { panic("unimplemented") }

// Blocked: depends on Spanned and SourceResult types.
func (r I64) Construct(value Spanned, base Spanned) SourceResult { panic("unimplemented") }

func (r I64) Signum() int64 {
	if r.value > 0 {
		return 1
	}
	if r.value < 0 {
		return -1
	}
	return 0
}

func (r I64) BitNot() int64 {
	return ^r.value
}

func (r I64) BitAnd(rhs int64) int64 {
	return r.value & rhs
}

func (r I64) BitOr(rhs int64) int64 {
	return r.value | rhs
}

func (r I64) BitXor(rhs int64) int64 {
	return r.value ^ rhs
}

// Blocked: StrResult is an empty placeholder struct, can't return (int64, error).
func (r I64) BitLshift(shift uint32) StrResult { panic("unimplemented") }

func (r I64) BitRshift(shift uint32, logical bool) int64 {
	if logical {
		if shift >= 64 {
			return 0
		}
		return int64(uint64(r.value) >> shift)
	}
	// Arithmetic right shift: saturate shift at 63
	if shift > 63 {
		shift = 63
	}
	return r.value >> shift
}

// Blocked: StrResult is an empty placeholder struct, can't return (int64, error).
func (r I64) FromBytes(bytes Bytes, endian Endianness, signed bool) StrResult {
	panic("unimplemented")
}

func (r I64) ToBytes(endian Endianness, size uint) Bytes {
	var array [8]byte
	switch endian {
	case EndiannessBig:
		binary.BigEndian.PutUint64(array[:], uint64(r.value))
	default: // Little endian
		binary.LittleEndian.PutUint64(array[:], uint64(r.value))
	}

	buf := make([]byte, size)
	switch endian {
	case EndiannessBig:
		// Copy from end of array to end of buf
		bufStart := int(size) - 8
		if bufStart < 0 {
			bufStart = 0
		}
		arrayStart := 8 - int(size)
		if arrayStart < 0 {
			arrayStart = 0
		}
		copy(buf[bufStart:], array[arrayStart:])
	default: // Little endian
		// Copy from start of array to start of buf
		end := size
		if end > 8 {
			end = 8
		}
		copy(buf[:end], array[:end])
	}

	return Bytes{data: buf}
}

// Blocked: NativeFuncData constructor requires macro-generated function registration.
func (r I64) Constructor() *NativeFuncData { panic("unimplemented") }

// Blocked: Scope requires macro-generated scope registration.
func (r I64) Scope() Scope { panic("unimplemented") }

func (r I64) Repr() string {
	return fmt.Sprintf("%d", r.value)
}
