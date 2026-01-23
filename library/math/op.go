package math

type OpElem struct {
	Text   Content
	Limits Settable
}

func (r OpElem) New(text Content) OpElem { panic("unimplemented") }

func (r OpElem) WithLimits(limits bool) OpElem { panic("unimplemented") }
