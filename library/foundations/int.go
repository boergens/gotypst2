package foundations

type Endianness int

type ToInt int

type I64 struct{}

func ConvertFloatToInt(f float64) StrResult { panic("unimplemented") }

func (r I64) Construct(value Spanned, base Spanned) SourceResult { panic("unimplemented") }

func (r I64) Signum() int64 { panic("unimplemented") }

func (r I64) BitNot() int64 { panic("unimplemented") }

func (r I64) BitAnd(rhs int64) int64 { panic("unimplemented") }

func (r I64) BitOr(rhs int64) int64 { panic("unimplemented") }

func (r I64) BitXor(rhs int64) int64 { panic("unimplemented") }

func (r I64) BitLshift(shift uint32) StrResult { panic("unimplemented") }

func (r I64) BitRshift(shift uint32, logical bool) int64 { panic("unimplemented") }

func (r I64) FromBytes(bytes Bytes, endian Endianness, signed bool) StrResult { panic("unimplemented") }

func (r I64) ToBytes(endian Endianness, size uint) Bytes { panic("unimplemented") }

func (r I64) Constructor() *NativeFuncData { panic("unimplemented") }

func (r I64) Scope() Scope { panic("unimplemented") }

func (r I64) Repr() string { panic("unimplemented") }
