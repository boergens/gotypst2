package layout


type LayoutElem struct {
	Func Func
}

type Layout struct{}

func NewLayout(span Span, funcVal Func) Content { panic("unimplemented") }

func (r Layout) Data() NativeFuncData { panic("unimplemented") }

func (r LayoutElem) New(funcVal Func) LayoutElem { panic("unimplemented") }
