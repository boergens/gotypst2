package foundations

type Value int

type Dynamic struct {
	Field0 DynBounds
}

func (r Dynamic) New(any interface{}) Dynamic { panic("unimplemented") }

func (r Dynamic) Is() bool { panic("unimplemented") }

func (r Dynamic) Downcast() interface{} { panic("unimplemented") }

func (r Dynamic) Ty() Type { panic("unimplemented") }

func (r Dynamic) Repr() string { panic("unimplemented") }

func (r T) DynEq(other Dynamic) bool { panic("unimplemented") }

func (r T) DynTy() Type { panic("unimplemented") }

func (r Value) Dynamic(any interface{}) Value { panic("unimplemented") }

func (r Value) Numeric(pair interface{}) Value { panic("unimplemented") }

func (r Value) Ty() Type { panic("unimplemented") }

func (r Value) Cast() HintedStrResult { panic("unimplemented") }

func (r Value) Field(field string, sink ImplDeprecationSink) StrResult { panic("unimplemented") }

func (r Value) Scope() *Scope { panic("unimplemented") }

func (r Value) Docs() interface{} { panic("unimplemented") }

func (r Value) Display() Content { panic("unimplemented") }

func (r Value) Spanned(span Span) Value { panic("unimplemented") }

func (r Value) Repr() string { panic("unimplemented") }
