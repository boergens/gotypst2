package visualize


type Gradient interface { isGradient() }

type GradientLinear struct { V LinearGradient }
type GradientRadial struct { V RadialGradient }
type GradientConic struct { V ConicGradient }

func (GradientLinear) isGradient() {}
func (GradientRadial) isGradient() {}
func (GradientConic) isGradient() {}

type LinearGradient struct {
	Stops []interface{}
	Angle Angle
	Space ColorSpace
	Relative Smart
	AntiAlias bool
}

type RadialGradient struct {
	Stops []interface{}
	Center Axes
	Radius Ratio
	FocalCenter Axes
	FocalRadius Ratio
	Space ColorSpace
	Relative Smart
	AntiAlias bool
}

type ConicGradient struct {
	Stops []interface{}
	Angle Angle
	Center Axes
	Space ColorSpace
	Relative Smart
	AntiAlias bool
}

type RelativeTo int

const (
	RelativeToSelf RelativeTo = iota
	RelativeToParent
)

type GradientStop struct {
	Color Color
	Offset *Ratio
}

type RatioOrAngle interface { isRatioOrAngle() }

type RatioOrAngleRatio struct { V Ratio }
type RatioOrAngleAngle struct { V Angle }

func (RatioOrAngleRatio) isRatioOrAngle() {}
func (RatioOrAngleAngle) isRatioOrAngle() {}

func (r ConicGradient) Repr() string { panic("unimplemented") }

func (r GradientStop) New(color Color, offset Ratio) GradientStop { panic("unimplemented") }

func (r LinearGradient) Repr() string { panic("unimplemented") }

func (r RadialGradient) Repr() string { panic("unimplemented") }
