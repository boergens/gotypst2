package math

type RootElem struct {
	Index    Settable
	Radicand Content
}

type Sqrt struct{}

func NewSqrt(span Span, radicand Content) Content { panic("unimplemented") }

func (r RootElem) New(radicand Content) RootElem { panic("unimplemented") }

func (r RootElem) WithIndex(index *Content) RootElem { panic("unimplemented") }

func (r Sqrt) Data() NativeFuncData { panic("unimplemented") }
