package layout


type AlignElem struct {
	Alignment Settable
	Body Content
}

type Alignment interface { isAlignment() }

type AlignmentH struct { V HAlignment }
type AlignmentV struct { V VAlignment }
type AlignmentBoth struct {
	V0 HAlignment
	V1 VAlignment
}

func (AlignmentH) isAlignment() {}
func (AlignmentV) isAlignment() {}
func (AlignmentBoth) isAlignment() {}

type FixAlignment interface {
	Fix(dir Dir) FixedAlignment
}

type HAlignment int

const (
	HAlignmentStart HAlignment = iota
	HAlignmentLeft
	HAlignmentCenter
	HAlignmentRight
	HAlignmentEnd
)

type OuterHAlignment int

const (
	OuterHAlignmentStart OuterHAlignment = iota
	OuterHAlignmentLeft
	OuterHAlignmentRight
	OuterHAlignmentEnd
)

type VAlignment int

const (
	VAlignmentTop VAlignment = iota
	VAlignmentHorizon
	VAlignmentBottom
)

type OuterVAlignment int

const (
	OuterVAlignmentTop OuterVAlignment = iota
	OuterVAlignmentBottom
)

type SpecificAlignment int

type FixedAlignment int

const (
	FixedAlignmentStart FixedAlignment = iota
	FixedAlignmentCenter
	FixedAlignmentEnd
)

func (r AlignElem) New(body Content) AlignElem { panic("unimplemented") }

func (r *AlignElem) WithAlignment(alignment Alignment) AlignElem { panic("unimplemented") }

func (r FixedAlignment) Position(extent Abs) Abs { panic("unimplemented") }

func (r FixedAlignment) Inv() FixedAlignment { panic("unimplemented") }

func (r HAlignment) Inv() HAlignment { panic("unimplemented") }

func (r HAlignment) Fix(dir Dir) FixedAlignment { panic("unimplemented") }

func (r HAlignment) Repr() string { panic("unimplemented") }

func (r HAlignment) Add(rhs VAlignment) Output { panic("unimplemented") }

func (r OuterHAlignment) Fix(dir Dir) FixedAlignment { panic("unimplemented") }

func (r OuterVAlignment) Fix(p0 Dir) FixedAlignment { panic("unimplemented") }

func (r VAlignment) Inv() VAlignment { panic("unimplemented") }

func (r VAlignment) Position(extent Abs) Abs { panic("unimplemented") }

func (r VAlignment) Fix(p0 Dir) FixedAlignment { panic("unimplemented") }

func (r VAlignment) Repr() string { panic("unimplemented") }

func (r VAlignment) Add(rhs HAlignment) Output { panic("unimplemented") }
