package foundations


type Bytes struct {
	Field0 DynBytelike
}

type IntoStringError struct {
	Bytes Bytes
	Error Utf8Error
}

type ToBytes struct {
	Field0 Bytes
}

type StrWrapper struct{}

type T struct{}

func (r Bytes) New(data interface{}) Bytes { panic("unimplemented") }

func (r Bytes) FromString(data interface{}) Bytes { panic("unimplemented") }

func (r Bytes) IsEmpty() bool { panic("unimplemented") }

func (r Bytes) AsSlice() []uint8 { panic("unimplemented") }

func (r Bytes) AsStr() (string, error) { panic("unimplemented") }

func (r *Bytes) IntoVec() []uint8 { panic("unimplemented") }

func (r *Bytes) IntoString() (string, error) { panic("unimplemented") }

func (r Bytes) ToStr() (Str, error) { panic("unimplemented") }

func (r Bytes) Lines() (Lines, error) { panic("unimplemented") }

func (r Bytes) Construct(value ToBytes) Bytes { panic("unimplemented") }

func (r Bytes) Len() uint { panic("unimplemented") }

func (r Bytes) At(index int64, defaultVal *Value) (Value, error) { panic("unimplemented") }

func (r Bytes) Slice(start int64, end *int64, count *int64) (Bytes, error) { panic("unimplemented") }

func (r Bytes) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Bytes) Scope() Scope { panic("unimplemented") }

func (r Bytes) Repr() string { panic("unimplemented") }

func (r *Bytes) Add(rhs Bytes) Output { panic("unimplemented") }

func (r *Bytes) AddAssign(rhs Bytes) {}

func (r StrWrapper) AsBytes() []uint8 { panic("unimplemented") }

func (r StrWrapper) AsStr() (string, error) { panic("unimplemented") }

func (r T) AsBytes() []uint8 { panic("unimplemented") }

func (r T) AsStr() (string, error) { panic("unimplemented") }
