package math


type CancelElem struct {
	Body Content
	Length Settable
	Inverted Settable
	Cross Settable
	Angle Settable
	Stroke Settable
}

type CancelAngle interface { isCancelAngle() }

type CancelAngleAngle struct { V Angle }
type CancelAngleFunc struct { V Func }

func (CancelAngleAngle) isCancelAngle() {}
func (CancelAngleFunc) isCancelAngle() {}

func (r CancelElem) New(body Content) CancelElem {
	return CancelElem{Body: body}
}

func (r *CancelElem) WithLength(length Rel) CancelElem {
	r.Length = Settable{Value: length, IsSet: true}
	return *r
}

func (r *CancelElem) WithInverted(inverted bool) CancelElem {
	r.Inverted = Settable{Value: inverted, IsSet: true}
	return *r
}

func (r *CancelElem) WithCross(cross bool) CancelElem {
	r.Cross = Settable{Value: cross, IsSet: true}
	return *r
}

func (r *CancelElem) WithAngle(angle Smart) CancelElem {
	r.Angle = Settable{Value: angle, IsSet: true}
	return *r
}

func (r *CancelElem) WithStroke(stroke Stroke) CancelElem {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}
