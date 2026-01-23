package visualize

type LineElem struct {
	Start  Settable
	End    Settable
	Length Settable
	Angle  Settable
	Stroke Settable
}

// New creates a new LineElem with default values.
// Default length is 30pt (Abs::pt(30.0).into() in Rust).
func (r LineElem) New() LineElem {
	elem := LineElem{}
	elem.Length = Settable{Value: AbsPt(30.0).Into(), IsSet: true}
	return elem
}

func (r *LineElem) WithStart(start Axes) LineElem {
	r.Start = Settable{Value: start, IsSet: true}
	return *r
}

func (r *LineElem) WithEnd(end *Axes) LineElem {
	r.End = Settable{Value: end, IsSet: true}
	return *r
}

func (r *LineElem) WithLength(length Rel) LineElem {
	r.Length = Settable{Value: length, IsSet: true}
	return *r
}

func (r *LineElem) WithAngle(angle Angle) LineElem {
	r.Angle = Settable{Value: angle, IsSet: true}
	return *r
}

func (r *LineElem) WithStroke(stroke Stroke) LineElem {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}
