package library

type Assert struct{}

type Eval struct{}

type Panic struct{}

func NewPanic(values []Value) StrResult { panic("unimplemented") }

func NewAssert(condition bool, message *string) StrResult { panic("unimplemented") }

func NewEval(engine Engine, source Spanned, mode SyntaxMode, scope Dict) SourceResult {
	panic("unimplemented")
}

func (r Assert) Data() NativeFuncData { panic("unimplemented") }

func (r Assert) Eq(left Value, right Value, message *string) StrResult { panic("unimplemented") }

func (r Assert) Ne(left Value, right Value, message *string) StrResult { panic("unimplemented") }

func (r Assert) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Assert) Scope() Scope { panic("unimplemented") }

func (r Eval) Data() NativeFuncData { panic("unimplemented") }

func (r Panic) Data() NativeFuncData { panic("unimplemented") }
