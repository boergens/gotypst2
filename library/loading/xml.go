package loading

type XML struct{}

func NewXML(engine Engine, source Spanned) SourceResult { panic("unimplemented") }

func (r XML) Data() NativeFuncData { panic("unimplemented") }

func (r XML) Decode(engine Engine, data Spanned) SourceResult { panic("unimplemented") }

func (r XML) Constructor() *NativeFuncData { panic("unimplemented") }

func (r XML) Scope() Scope { panic("unimplemented") }
