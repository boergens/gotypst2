package layout

type RepeatElem struct {
	Body    Content
	Gap     Settable
	Justify Settable
}

func (r RepeatElem) New(body Content) RepeatElem {
	return RepeatElem{Body: body}
}

func (r *RepeatElem) WithGap(gap Length) RepeatElem {
	r.Gap = Settable{Value: gap}
	return *r
}

func (r *RepeatElem) WithJustify(justify bool) RepeatElem {
	r.Justify = Settable{Value: justify}
	return *r
}
