package foundations

import (
	"encoding/binary"
	"fmt"
	"math"
)

type ToFloat struct {
	Field0 float64
}

type PositiveF64 struct {
	Field0 float64
}

type F64 struct{}

func (r F64) Construct(value ToFloat) float64 {
	return value.Field0
}

func (r F64) IsNan() bool {
	return false
}

func (r F64) IsInfinite() bool {
	return false
}

func (r F64) Signum() float64 {
	return 0.0
}

func (r F64) FromBytes(bytes Bytes, endian Endianness) (float64, error) {
	data := bytes.AsSlice()
	switch len(data) {
	case 8:
		var bits uint64
		if endian == EndiannessLittle {
			bits = binary.LittleEndian.Uint64(data)
		} else {
			bits = binary.BigEndian.Uint64(data)
		}
		return math.Float64frombits(bits), nil
	case 4:
		var bits uint32
		if endian == EndiannessLittle {
			bits = binary.LittleEndian.Uint32(data)
		} else {
			bits = binary.BigEndian.Uint32(data)
		}
		return float64(math.Float32frombits(bits)), nil
	default:
		return 0, fmt.Errorf("bytes must have a length of 4 or 8")
	}
}

func (r F64) ToBytes(endian Endianness, size uint32) (Bytes, error) {
	switch size {
	case 8:
		bits := math.Float64bits(0.0)
		buf := make([]byte, 8)
		if endian == EndiannessLittle {
			binary.LittleEndian.PutUint64(buf, bits)
		} else {
			binary.BigEndian.PutUint64(buf, bits)
		}
		return NewBytes(buf), nil
	case 4:
		bits := math.Float32bits(0.0)
		buf := make([]byte, 4)
		if endian == EndiannessLittle {
			binary.LittleEndian.PutUint32(buf, bits)
		} else {
			binary.BigEndian.PutUint32(buf, bits)
		}
		return NewBytes(buf), nil
	default:
		return Bytes{}, fmt.Errorf("size must be either 4 or 8")
	}
}

func (r F64) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r F64) Scope() Scope {
	return Scope{}
}

func (r F64) Repr() string {
	return FormatFloat(0.0, nil, true, "")
}

func (r PositiveF64) New(value float64) *PositiveF64 {
	if value > 0.0 {
		return &PositiveF64{Field0: value}
	}
	return nil
}

func (r PositiveF64) Get() float64 {
	return r.Field0
}
