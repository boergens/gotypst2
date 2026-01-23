package loading

type Cbor struct{}

func NewCbor(engine Engine, source Spanned) SourceResult { panic("unimplemented") }

func (r Cbor) Data() NativeFuncData { panic("unimplemented") }

func (r Cbor) Decode(engine Engine, data Spanned) SourceResult { panic("unimplemented") }

func (r Cbor) Encode(value Spanned) SourceResult { panic("unimplemented") }

func (r Cbor) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Cbor) Scope() Scope { panic("unimplemented") }
