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

func (r CancelElem) New(body Content) CancelElem { panic("unimplemented") }

func (r *CancelElem) WithLength(length Rel) CancelElem { panic("unimplemented") }

func (r *CancelElem) WithInverted(inverted bool) CancelElem { panic("unimplemented") }

func (r *CancelElem) WithCross(cross bool) CancelElem { panic("unimplemented") }

func (r *CancelElem) WithAngle(angle Smart) CancelElem { panic("unimplemented") }

func (r *CancelElem) WithStroke(stroke Stroke) CancelElem { panic("unimplemented") }
