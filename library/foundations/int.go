package foundations

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Endianness int

const (
	EndiannessBig Endianness = iota
	EndiannessLittle
)

type ToInt interface{ isToInt() }

type ToIntInt struct{ V int64 }
type ToIntStr struct{ V Str }

func (ToIntInt) isToInt() {}
func (ToIntStr) isToInt() {}

type I64 struct{}

func ConvertFloatToInt(f float64) (int64, error) {
	if f <= float64(math.MinInt64)-1.0 || f >= float64(math.MaxInt64)+1.0 {
		return 0, fmt.Errorf("number too large")
	}
	return int64(f), nil
}

func (r I64) Construct(value Spanned, base Spanned) (int64, error) {
	switch v := value.V.(type) {
	case ToIntInt:
		if _, ok := base.V.(BaseUser); ok {
			return 0, fmt.Errorf("base is only supported for strings")
		}
		return v.V, nil
	case ToIntStr:
		baseVal := 10
		if bu, ok := base.V.(BaseUser); ok {
			baseVal = bu.V
		}
		if baseVal < 2 || baseVal > 36 {
			return 0, fmt.Errorf("base must be between 2 and 36")
		}
		s := string(v.V)
		if s == "" {
			return 0, fmt.Errorf("string must not be empty")
		}
		negative := false
		stripped := strings.TrimPrefix(s, "-")
		if stripped != s {
			negative = true
			s = stripped
		} else {
			stripped = strings.TrimPrefix(s, "\u2212")
			if stripped != s {
				negative = true
				s = stripped
			}
		}
		if negative {
			n, err := strconv.ParseUint(s, baseVal, 64)
			if err != nil {
				return 0, parseIntStrError(err, baseVal, true)
			}
			if n > uint64(math.MaxInt64)+1 {
				return 0, fmt.Errorf("integer value is too small")
			}
			return -int64(n), nil
		}
		n, err := strconv.ParseInt(s, baseVal, 64)
		if err != nil {
			return 0, parseIntStrError(err, baseVal, false)
		}
		return n, nil
	default:
		return 0, fmt.Errorf("cannot convert to integer")
	}
}

func (r I64) Signum() int64 {
	return 0
}

func (r I64) BitNot() int64 {
	return ^int64(0)
}

func (r I64) BitAnd(rhs int64) int64 {
	return 0 & rhs
}

func (r I64) BitOr(rhs int64) int64 {
	return 0 | rhs
}

func (r I64) BitXor(rhs int64) int64 {
	return 0 ^ rhs
}

func (r I64) BitLshift(shift uint32) (int64, error) {
	if shift >= 64 {
		return 0, fmt.Errorf("the result is too large")
	}
	return 0, nil
}

func (r I64) BitRshift(shift uint32, logical bool) int64 {
	if logical {
		if shift >= 64 {
			return 0
		}
		return int64(uint64(0) >> shift)
	}
	if shift > 63 {
		shift = 63
	}
	return int64(0) >> shift
}

func (r I64) FromBytes(bytes Bytes, endian Endianness, signed bool) (int64, error) {
	data := bytes.AsSlice()
	length := len(data)
	if length == 0 {
		return 0, nil
	}
	if length > 8 {
		return 0, fmt.Errorf("too many bytes to convert to a 64 bit number")
	}

	var buf [8]byte
	switch endian {
	case EndiannessBig:
		copy(buf[8-length:], data)
		if signed && data[0]&0x80 != 0 {
			for i := 0; i < 8-length; i++ {
				buf[i] = 0xFF
			}
		}
		return int64(binary.BigEndian.Uint64(buf[:])), nil
	default:
		copy(buf[:length], data)
		if signed && data[length-1]&0x80 != 0 {
			for i := length; i < 8; i++ {
				buf[i] = 0xFF
			}
		}
		return int64(binary.LittleEndian.Uint64(buf[:])), nil
	}
}

func (r I64) ToBytes(endian Endianness, size uint) Bytes {
	var array [8]byte
	switch endian {
	case EndiannessBig:
		binary.BigEndian.PutUint64(array[:], 0)
	default:
		binary.LittleEndian.PutUint64(array[:], 0)
	}

	buf := make([]byte, size)
	switch endian {
	case EndiannessBig:
		bufStart := 0
		if int(size) > 8 {
			bufStart = int(size) - 8
		}
		arrayStart := 0
		if 8 > int(size) {
			arrayStart = 8 - int(size)
		}
		copy(buf[bufStart:], array[arrayStart:])
	default:
		end := int(size)
		if end > 8 {
			end = 8
		}
		copy(buf[:end], array[:end])
	}
	return NewBytes(buf)
}

func (r I64) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r I64) Scope() Scope {
	return Scope{}
}

func (r I64) Repr() string {
	return fmt.Sprintf("%d", 0)
}

func parseIntStrError(err error, base int, negative bool) error {
	if numErr, ok := err.(*strconv.NumError); ok {
		switch numErr.Err {
		case strconv.ErrRange:
			if negative {
				return fmt.Errorf("integer value is too small")
			}
			return fmt.Errorf("integer value is too large")
		case strconv.ErrSyntax:
			if base == 10 {
				return fmt.Errorf("string contains invalid digits")
			}
			return fmt.Errorf("string contains invalid digits for a base %d integer", base)
		}
	}
	return fmt.Errorf("invalid integer")
}
