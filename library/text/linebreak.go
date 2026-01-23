package text


type LinebreakElem struct {
	Justify Settable
}

func (r LinebreakElem) New() LinebreakElem {
	return LinebreakElem{}
}

func (r *LinebreakElem) WithJustify(justify bool) LinebreakElem {
	r.Justify = Settable{Value: justify, IsSet: true}
	return *r
}

func (r LinebreakElem) Shared() interface{} {
	return nil
}
