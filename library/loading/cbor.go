package loading


type Cbor struct{}

func NewCbor(engine Engine, source Spanned) (Value, error) { panic("unimplemented") }

func (r Cbor) Data() NativeFuncData { panic("unimplemented") }

func (r Cbor) Decode(engine Engine, data Spanned) (Value, error) { panic("unimplemented") }

func (r Cbor) Encode(value Spanned) (Bytes, error) { panic("unimplemented") }

func (r Cbor) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Cbor) Scope() Scope { panic("unimplemented") }
