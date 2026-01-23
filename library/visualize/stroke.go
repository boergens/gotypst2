package visualize

type Stroke struct {
	Paint      Smart
	Thickness  Smart
	Cap        Smart
	Join       Smart
	Dash       Smart
	MiterLimit Smart
}

type LineCap int

type LineJoin int

type DashPattern struct {
	Array []DT
	Phase interface{}
}

type DashLength int

type FixedStroke struct {
	Paint      Paint
	Thickness  Abs
	Cap        LineCap
	Join       LineJoin
	Dash       *DashPattern
	MiterLimit Ratio
}

type StrokeAbs struct{}

func (r DashLength) Repr() string { panic("unimplemented") }

func (r DashPattern) Repr() string { panic("unimplemented") }

func (r FixedStroke) FromPair(paint ImplInto, thickness Abs) FixedStroke { panic("unimplemented") }

func (r LineCap) Repr() string { panic("unimplemented") }

func (r LineJoin) Repr() string { panic("unimplemented") }

func (r Stroke) FromPair(paint ImplInto, thickness Length) Stroke { panic("unimplemented") }

func (r Stroke) Construct(args Args) SourceResult { panic("unimplemented") }

func (r Stroke) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Stroke) Scope() Scope { panic("unimplemented") }

func (r Stroke) Map(f interface{}) Stroke { panic("unimplemented") }

func (r Stroke) Repr() string { panic("unimplemented") }

func (r StrokeAbs) UnwrapOr(defaultVal FixedStroke) FixedStroke { panic("unimplemented") }

func (r StrokeAbs) UnwrapOrDefault() FixedStroke { panic("unimplemented") }
