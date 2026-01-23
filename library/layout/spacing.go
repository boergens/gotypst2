package layout


type HElem struct {
	Amount Spacing
	Weak Settable
}

type VElem struct {
	Amount Spacing
	Weak Settable
	Attach Settable
}

type Spacing interface { isSpacing() }

type SpacingRel struct { V Rel }
type SpacingFr struct { V Fr }

func (SpacingRel) isSpacing() {}
func (SpacingFr) isSpacing() {}

func (r HElem) New(amount Spacing) HElem {
	return HElem{Amount: amount}
}

func (r *HElem) WithWeak(weak bool) HElem {
	r.Weak = Settable{Value: weak, IsSet: true}
	return *r
}

// Hole returns a zero-width horizontal weak spacing that eats surrounding spaces.
func (r HElem) Hole() interface{} {
	elem := HElem{}.New(SpacingRel{V: Rel{}})
	elem.WithWeak(true)
	return elem
}

func (r VElem) New(amount Spacing) VElem {
	return VElem{Amount: amount}
}

func (r *VElem) WithWeak(weak bool) VElem {
	r.Weak = Settable{Value: weak, IsSet: true}
	return *r
}

func (r *VElem) WithAttach(attach bool) VElem {
	r.Attach = Settable{Value: attach, IsSet: true}
	return *r
}
