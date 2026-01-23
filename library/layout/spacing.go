package layout

type HElem struct {
	Amount Spacing
	Weak   Settable
}

type VElem struct {
	Amount Spacing
	Weak   Settable
	Attach Settable
}

type Spacing int

func (r HElem) New(amount Spacing) HElem { panic("unimplemented") }

func (r HElem) WithWeak(weak bool) HElem { panic("unimplemented") }

func (r HElem) Hole() interface{} { panic("unimplemented") }

func (r Spacing) IsFractional() bool { panic("unimplemented") }

func (r Spacing) IsZero() bool { panic("unimplemented") }

func (r VElem) New(amount Spacing) VElem { panic("unimplemented") }

func (r VElem) WithWeak(weak bool) VElem { panic("unimplemented") }

func (r VElem) WithAttach(attach bool) VElem { panic("unimplemented") }
