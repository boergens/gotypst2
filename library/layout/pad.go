package layout

type PadElem struct {
	Left   Settable
	Top    Settable
	Right  Settable
	Bottom Settable
	Body   Content
}

func (r PadElem) New(body Content) PadElem {
	return PadElem{Body: body}
}

func (r *PadElem) WithLeft(left Rel) PadElem {
	r.Left = Settable{Value: left}
	return *r
}

func (r *PadElem) WithTop(top Rel) PadElem {
	r.Top = Settable{Value: top}
	return *r
}

func (r *PadElem) WithRight(right Rel) PadElem {
	r.Right = Settable{Value: right}
	return *r
}

func (r *PadElem) WithBottom(bottom Rel) PadElem {
	r.Bottom = Settable{Value: bottom}
	return *r
}
