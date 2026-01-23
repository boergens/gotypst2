package loading

type JSON struct{}

func NewJSON(engine Engine, source Spanned) SourceResult { panic("unimplemented") }

func (r JSON) Data() NativeFuncData { panic("unimplemented") }

func (r JSON) Decode(engine Engine, data Spanned) SourceResult { panic("unimplemented") }

func (r JSON) Encode(value Spanned, pretty bool) SourceResult { panic("unimplemented") }

func (r JSON) Constructor() *NativeFuncData { panic("unimplemented") }

func (r JSON) Scope() Scope { panic("unimplemented") }
