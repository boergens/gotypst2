package foundations


type ToFloat struct {
	Field0 float64
}

type PositiveF64 struct {
	Field0 float64
}

type F64 struct{}

func (r F64) Construct(value ToFloat) float64 { panic("unimplemented") }

func (r F64) IsNan() bool { panic("unimplemented") }

func (r F64) IsInfinite() bool { panic("unimplemented") }

func (r F64) Signum() float64 { panic("unimplemented") }

func (r F64) FromBytes(bytes Bytes, endian Endianness) (float64, error) { panic("unimplemented") }

func (r F64) ToBytes(endian Endianness, size uint32) (Bytes, error) { panic("unimplemented") }

func (r F64) Constructor() *NativeFuncData { panic("unimplemented") }

func (r F64) Scope() Scope { panic("unimplemented") }

func (r F64) Repr() string { panic("unimplemented") }

func (r PositiveF64) New(value float64) *PositiveF64 { panic("unimplemented") }

func (r PositiveF64) Get() float64 { panic("unimplemented") }
