package layout

type AlignElem struct {
	Alignment Settable
	Body      Content
}

type Alignment interface{ isAlignment() }

type AlignmentH struct{ V HAlignment }
type AlignmentV struct{ V VAlignment }
type AlignmentBoth struct {
	V0 HAlignment
	V1 VAlignment
}

func (AlignmentH) isAlignment()    {}
func (AlignmentV) isAlignment()    {}
func (AlignmentBoth) isAlignment() {}

type FixAlignment interface {
	Fix(dir Dir) FixedAlignment
}

type HAlignment int

const (
	HAlignmentStart  HAlignment = iota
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
	VAlignmentTop     VAlignment = iota
	VAlignmentHorizon
	VAlignmentBottom
)

type OuterVAlignment int

const (
	OuterVAlignmentTop    OuterVAlignment = iota
	OuterVAlignmentBottom
)

type SpecificAlignment int

type FixedAlignment int

const (
	FixedAlignmentStart  FixedAlignment = iota
	FixedAlignmentCenter
	FixedAlignmentEnd
)

func (r AlignElem) New(body Content) AlignElem {
	return AlignElem{Body: body}
}

func (r *AlignElem) WithAlignment(alignment Alignment) AlignElem {
	r.Alignment = alignment
	return *r
}

func (r FixedAlignment) Position(extent Abs) Abs {
	switch r {
	case FixedAlignmentStart:
		return Abs{}.Zero()
	case FixedAlignmentCenter:
		return extent.Div(2.0)
	case FixedAlignmentEnd:
		return extent
	}
	return Abs{}.Zero()
}

func (r FixedAlignment) Inv() FixedAlignment {
	switch r {
	case FixedAlignmentStart:
		return FixedAlignmentEnd
	case FixedAlignmentCenter:
		return FixedAlignmentCenter
	case FixedAlignmentEnd:
		return FixedAlignmentStart
	}
	return r
}

func (r HAlignment) Inv() HAlignment {
	switch r {
	case HAlignmentStart:
		return HAlignmentEnd
	case HAlignmentLeft:
		return HAlignmentRight
	case HAlignmentCenter:
		return HAlignmentCenter
	case HAlignmentRight:
		return HAlignmentLeft
	case HAlignmentEnd:
		return HAlignmentStart
	}
	return r
}

func (r HAlignment) Fix(dir Dir) FixedAlignment {
	positive := dir.IsPositive()
	switch r {
	case HAlignmentStart:
		if positive {
			return FixedAlignmentStart
		}
		return FixedAlignmentEnd
	case HAlignmentLeft:
		return FixedAlignmentStart
	case HAlignmentCenter:
		return FixedAlignmentCenter
	case HAlignmentRight:
		return FixedAlignmentEnd
	case HAlignmentEnd:
		if positive {
			return FixedAlignmentEnd
		}
		return FixedAlignmentStart
	}
	return FixedAlignmentStart
}

func (r HAlignment) Repr() string {
	switch r {
	case HAlignmentStart:
		return "start"
	case HAlignmentLeft:
		return "left"
	case HAlignmentCenter:
		return "center"
	case HAlignmentRight:
		return "right"
	case HAlignmentEnd:
		return "end"
	}
	return "start"
}

func (r HAlignment) Add(rhs VAlignment) Output {
	return Output{Value: AlignmentBoth{V0: r, V1: rhs}}
}

func (r OuterHAlignment) Fix(dir Dir) FixedAlignment {
	positive := dir.IsPositive()
	switch r {
	case OuterHAlignmentStart:
		if positive {
			return FixedAlignmentStart
		}
		return FixedAlignmentEnd
	case OuterHAlignmentLeft:
		return FixedAlignmentStart
	case OuterHAlignmentRight:
		return FixedAlignmentEnd
	case OuterHAlignmentEnd:
		if positive {
			return FixedAlignmentEnd
		}
		return FixedAlignmentStart
	}
	return FixedAlignmentStart
}

func (r OuterVAlignment) Fix(p0 Dir) FixedAlignment {
	switch r {
	case OuterVAlignmentTop:
		return FixedAlignmentStart
	case OuterVAlignmentBottom:
		return FixedAlignmentEnd
	}
	return FixedAlignmentStart
}

func (r VAlignment) Inv() VAlignment {
	switch r {
	case VAlignmentTop:
		return VAlignmentBottom
	case VAlignmentHorizon:
		return VAlignmentHorizon
	case VAlignmentBottom:
		return VAlignmentTop
	}
	return r
}

func (r VAlignment) Position(extent Abs) Abs {
	switch r {
	case VAlignmentTop:
		return Abs{}.Zero()
	case VAlignmentHorizon:
		return extent.Div(2.0)
	case VAlignmentBottom:
		return extent
	}
	return Abs{}.Zero()
}

func (r VAlignment) Fix(p0 Dir) FixedAlignment {
	switch r {
	case VAlignmentTop:
		return FixedAlignmentStart
	case VAlignmentHorizon:
		return FixedAlignmentCenter
	case VAlignmentBottom:
		return FixedAlignmentEnd
	}
	return FixedAlignmentStart
}

func (r VAlignment) Repr() string {
	switch r {
	case VAlignmentTop:
		return "top"
	case VAlignmentHorizon:
		return "horizon"
	case VAlignmentBottom:
		return "bottom"
	}
	return "top"
}

func (r VAlignment) Add(rhs HAlignment) Output {
	return Output{Value: AlignmentBoth{V0: rhs, V1: r}}
}
