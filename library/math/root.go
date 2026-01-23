package math


type RootElem struct {
	Index Settable
	Radicand Content
}

type Sqrt struct{}

func NewSqrt(span Span, radicand Content) Content {
	_ = span
	_ = (RootElem{}).New(radicand)
	return Content{}
}

func (r RootElem) New(radicand Content) RootElem {
	return RootElem{Radicand: radicand}
}

func (r *RootElem) WithIndex(index *Content) RootElem {
	r.Index = Settable{Value: index, IsSet: true}
	return *r
}

func (r Sqrt) Data() NativeFuncData {
	return NativeFuncData{}
}
