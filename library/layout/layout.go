package layout


type LayoutElem struct {
	Func Func
}

type Layout struct{}

func NewLayout(span Span, funcVal Func) Content {
	return LayoutElem{}.New(funcVal).Pack().Spanned(span)
}

func (r Layout) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r LayoutElem) New(funcVal Func) LayoutElem {
	return LayoutElem{Func: funcVal}
}
