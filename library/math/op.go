package math


type OpElem struct {
	Text Content
	Limits Settable
}

func (r OpElem) New(text Content) OpElem {
	return OpElem{Text: text}
}

func (r *OpElem) WithLimits(limits bool) OpElem {
	r.Limits = Settable{Value: limits, IsSet: true}
	return *r
}
