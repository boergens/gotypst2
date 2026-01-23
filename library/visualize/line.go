package visualize


type LineElem struct {
	Start Settable
	End Settable
	Length Settable
	Angle Settable
	Stroke Settable
}

func (r LineElem) New() LineElem { panic("unimplemented") }

func (r *LineElem) WithStart(start Axes) LineElem { panic("unimplemented") }

func (r *LineElem) WithEnd(end *Axes) LineElem { panic("unimplemented") }

func (r *LineElem) WithLength(length Rel) LineElem { panic("unimplemented") }

func (r *LineElem) WithAngle(angle Angle) LineElem { panic("unimplemented") }

func (r *LineElem) WithStroke(stroke Stroke) LineElem { panic("unimplemented") }
