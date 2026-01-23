package layout

type PadElem struct {
	Left   Settable
	Top    Settable
	Right  Settable
	Bottom Settable
	Body   Content
}

func (r PadElem) New(body Content) PadElem { panic("unimplemented") }

func (r PadElem) WithLeft(left Rel) PadElem { panic("unimplemented") }

func (r PadElem) WithTop(top Rel) PadElem { panic("unimplemented") }

func (r PadElem) WithRight(right Rel) PadElem { panic("unimplemented") }

func (r PadElem) WithBottom(bottom Rel) PadElem { panic("unimplemented") }
