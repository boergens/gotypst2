package loading


type XML struct{}

func NewXML(engine Engine, source Spanned) (Value, error) { panic("unimplemented") }

func (r XML) Data() NativeFuncData { panic("unimplemented") }

func (r XML) Decode(engine Engine, data Spanned) (Value, error) { panic("unimplemented") }

func (r XML) Constructor() *NativeFuncData { panic("unimplemented") }

func (r XML) Scope() Scope { panic("unimplemented") }
