package foundations


type Endianness int

const (
	EndiannessBig Endianness = iota
	EndiannessLittle
)

type ToInt interface { isToInt() }

type ToIntInt struct { V int64 }
type ToIntStr struct { V Str }

func (ToIntInt) isToInt() {}
func (ToIntStr) isToInt() {}

type I64 struct{}

func ConvertFloatToInt(f float64) (int64, error) { panic("unimplemented") }

func (r I64) Construct(value Spanned, base Spanned) (int64, error) { panic("unimplemented") }

func (r I64) Signum() int64 { panic("unimplemented") }

func (r I64) BitNot() int64 { panic("unimplemented") }

func (r I64) BitAnd(rhs int64) int64 { panic("unimplemented") }

func (r I64) BitOr(rhs int64) int64 { panic("unimplemented") }

func (r I64) BitXor(rhs int64) int64 { panic("unimplemented") }

func (r I64) BitLshift(shift uint32) (int64, error) { panic("unimplemented") }

func (r I64) BitRshift(shift uint32, logical bool) int64 { panic("unimplemented") }

func (r I64) FromBytes(bytes Bytes, endian Endianness, signed bool) (int64, error) { panic("unimplemented") }

func (r I64) ToBytes(endian Endianness, size uint) Bytes { panic("unimplemented") }

func (r I64) Constructor() *NativeFuncData { panic("unimplemented") }

func (r I64) Scope() Scope { panic("unimplemented") }

func (r I64) Repr() string { panic("unimplemented") }
