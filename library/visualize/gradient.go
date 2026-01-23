package visualize

type Gradient int

type LinearGradient struct {
	Stops     []interface{}
	Angle     Angle
	Space     ColorSpace
	Relative  Smart
	AntiAlias bool
}

type RadialGradient struct {
	Stops       []interface{}
	Center      Axes
	Radius      Ratio
	FocalCenter Axes
	FocalRadius Ratio
	Space       ColorSpace
	Relative    Smart
	AntiAlias   bool
}

type ConicGradient struct {
	Stops     []interface{}
	Angle     Angle
	Center    Axes
	Space     ColorSpace
	Relative  Smart
	AntiAlias bool
}

type RelativeTo int

type GradientStop struct {
	Color  Color
	Offset *Ratio
}

type RatioOrAngle int

func (r ConicGradient) Repr() string { panic("unimplemented") }

func (r Gradient) Linear(args Args, span Span, stops []Spanned, space ColorSpace, relative Smart) SourceResult {
	panic("unimplemented")
}

func (r Gradient) Conic(span Span, stops []Spanned, angle Angle, space ColorSpace, relative Smart, center Axes) SourceResult {
	panic("unimplemented")
}

func (r Gradient) Sharp(steps Spanned, smoothness Spanned) SourceResult { panic("unimplemented") }

func (r Gradient) Repeat(repetitions Spanned, mirror bool) SourceResult { panic("unimplemented") }

func (r Gradient) Kind() Func { panic("unimplemented") }

func (r Gradient) Stops() []GradientStop { panic("unimplemented") }

func (r Gradient) Space() ColorSpace { panic("unimplemented") }

func (r Gradient) Relative() Smart { panic("unimplemented") }

func (r Gradient) Angle() *Angle { panic("unimplemented") }

func (r Gradient) Center() *Axes { panic("unimplemented") }

func (r Gradient) Radius() *Ratio { panic("unimplemented") }

func (r Gradient) FocalCenter() *Axes { panic("unimplemented") }

func (r Gradient) FocalRadius() *Ratio { panic("unimplemented") }

func (r Gradient) Sample(t RatioOrAngle) Color { panic("unimplemented") }

func (r Gradient) Samples(ts []RatioOrAngle) Array { panic("unimplemented") }

func (r Gradient) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Gradient) Scope() Scope { panic("unimplemented") }

func (r Gradient) WithRelative(relative RelativeTo) Gradient { panic("unimplemented") }

func (r Gradient) StopsRef() []interface{} { panic("unimplemented") }

func (r Gradient) SampleAt(p0 interface{}, p1 interface{}) Color { panic("unimplemented") }

func (r Gradient) AntiAlias() bool { panic("unimplemented") }

func (r Gradient) UnwrapRelative(onText bool) RelativeTo { panic("unimplemented") }

func (r Gradient) CorrectAspectRatio(angle Angle, aspectRatio Ratio) Angle { panic("unimplemented") }

func (r Gradient) Repr() string { panic("unimplemented") }

func (r GradientStop) New(color Color, offset Ratio) GradientStop { panic("unimplemented") }

func (r LinearGradient) Repr() string { panic("unimplemented") }

func (r RadialGradient) Repr() string { panic("unimplemented") }

func (r RatioOrAngle) ToRatio() Ratio { panic("unimplemented") }
