package layout


type ColumnsElem struct {
	Count Settable
	Gutter Settable
	Body Content
}

type ColbreakElem struct {
	Weak Settable
}

func (r ColbreakElem) New() ColbreakElem {
	return ColbreakElem{}
}

func (r *ColbreakElem) WithWeak(weak bool) ColbreakElem {
	r.Weak = Settable{Value: weak, IsSet: true}
	return *r
}

func (r ColumnsElem) New(body Content) ColumnsElem {
	return ColumnsElem{Body: body}
}

func (r *ColumnsElem) WithCount(count NonZeroUsize) ColumnsElem {
	r.Count = Settable{Value: count, IsSet: true}
	return *r
}

func (r *ColumnsElem) WithGutter(gutter Rel) ColumnsElem {
	r.Gutter = Settable{Value: gutter, IsSet: true}
	return *r
}
