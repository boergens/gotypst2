package foundations

type Reflect interface{}

type IntoValue interface{}

type IntoResult interface{}

type FromValue interface{}

type CastInfo int

type Container interface{}

type Never int

type Derived struct {
	Source  interface{}
	Derived interface{}
}

type HintedStrResult struct{}

type SourceResult struct{}

type StrResult struct{}

func (r CastInfo) Error(found Value) HintedString { panic("unimplemented") }

func (r CastInfo) Walk(f interface{}) {}

func (r CastInfo) Add(rhs CastInfo) CastInfo { panic("unimplemented") }

func (r Derived) New(source interface{}, derived interface{}) Derived { panic("unimplemented") }

func (r HintedStrResult) IntoResult(span Span) SourceResult { panic("unimplemented") }

func (r SourceResult) IntoResult(p0 Span) SourceResult { panic("unimplemented") }

func (r StrResult) IntoResult(span Span) SourceResult { panic("unimplemented") }

func (r T) IntoResult(p0 Span) SourceResult { panic("unimplemented") }
