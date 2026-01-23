package model


type StrongElem struct {
	Delta Settable
	Body  Content
}

func (r StrongElem) New(body Content) StrongElem {
	return StrongElem{Body: body}
}

func (r *StrongElem) WithDelta(delta int64) StrongElem {
	r.Delta = Settable{Value: delta, IsSet: true}
	return *r
}
