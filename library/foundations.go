package library


type Assert struct{}

type Eval struct{}

type Panic struct{}

func NewPanic(values []Value) (Never, error) { panic("unimplemented") }

func NewAssert(condition bool, message *string) (NoneValue, error) { panic("unimplemented") }

func NewEval(engine Engine, source Spanned, mode SyntaxMode, scope Dict) (Value, error) { panic("unimplemented") }

func (r Assert) Data() NativeFuncData { panic("unimplemented") }

func (r Assert) Eq(left Value, right Value, message *string) (NoneValue, error) { panic("unimplemented") }

func (r Assert) Ne(left Value, right Value, message *string) (NoneValue, error) { panic("unimplemented") }

func (r Assert) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Assert) Scope() Scope { panic("unimplemented") }

func (r Eval) Data() NativeFuncData { panic("unimplemented") }

func (r Panic) Data() NativeFuncData { panic("unimplemented") }
