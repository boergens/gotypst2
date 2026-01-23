package model


type StrongElem struct {
	Delta Settable
	Body Content
}

func (r StrongElem) New(body Content) StrongElem { panic("unimplemented") }

func (r *StrongElem) WithDelta(delta int64) StrongElem { panic("unimplemented") }
