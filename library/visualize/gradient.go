package visualize

import (
	. "gotypst2/library/foundations"
	. "gotypst2/library/layout"
	"math"
	"strings"
)

type Gradient interface{ isGradient() }

type GradientLinear struct{ V LinearGradient }
type GradientRadial struct{ V RadialGradient }
type GradientConic struct{ V ConicGradient }

func (GradientLinear) isGradient() {}
func (GradientRadial) isGradient() {}
func (GradientConic) isGradient() {}

// colorStop represents an internal (Color, Ratio) pair for processed gradient stops.
type colorStop struct {
	Color  Color
	Offset Ratio
}

type LinearGradient struct {
	Stops     []colorStop
	Angle     Angle
	Space     ColorSpace
	Relative  Smart
	AntiAlias bool
}

type RadialGradient struct {
	Stops       []colorStop
	Center      Axes
	Radius      Ratio
	FocalCenter Axes
	FocalRadius Ratio
	Space       ColorSpace
	Relative    Smart
	AntiAlias   bool
}

type ConicGradient struct {
	Stops     []colorStop
	Angle     Angle
	Center    Axes
	Space     ColorSpace
	Relative  Smart
	AntiAlias bool
}

type RelativeTo int

const (
	RelativeToSelf RelativeTo = iota
	RelativeToParent
)

type GradientStop struct {
	Color  Color
	Offset *Ratio
}

type RatioOrAngle interface{ isRatioOrAngle() }

type RatioOrAngleRatio struct{ V Ratio }
type RatioOrAngleAngle struct{ V Angle }

func (RatioOrAngleRatio) isRatioOrAngle() {}
func (RatioOrAngleAngle) isRatioOrAngle() {}

// reprGetter is used to call Repr() on interface values (e.g., Color).
type reprGetter interface {
	Repr() string
}

// remEuclid computes the Euclidean remainder (always non-negative).
func remEuclid(x, y float64) float64 {
	r := math.Mod(x, y)
	if r < 0 {
		r += y
	}
	return r
}

// axisRatio extracts a Ratio from an Axes interface{} field via type assertion.
func axisRatio(v interface{}) Ratio {
	if r, ok := v.(Ratio); ok {
		return r
	}
	return Ratio{}
}

// colorSpaceRepr returns the Typst repr for a ColorSpace value.
func colorSpaceRepr(cs ColorSpace) string {
	switch cs {
	case ColorSpaceOklab:
		return "color.oklab"
	case ColorSpaceOklch:
		return "color.oklch"
	case ColorSpaceSrgb:
		return "color.rgb"
	case ColorSpaceLinearRgb:
		return "color.linear-rgb"
	case ColorSpaceCmyk:
		return "color.cmyk"
	case ColorSpaceD65Gray:
		return "color.luma"
	case ColorSpaceHsl:
		return "color.hsl"
	case ColorSpaceHsv:
		return "color.hsv"
	default:
		return "color.oklab"
	}
}

// relativeRepr returns the Typst repr for a Smart-encoded RelativeTo value.
// Smart(0) = Auto, Smart(1) = Self, Smart(2) = Parent.
func relativeRepr(s Smart) string {
	switch RelativeTo(s - 1) {
	case RelativeToSelf:
		return "\"self\""
	case RelativeToParent:
		return "\"parent\""
	default:
		return "\"self\""
	}
}

func (r ConicGradient) Repr() string {
	var b strings.Builder
	b.WriteString("gradient.conic(")

	tau := 2.0 * math.Pi
	eps := 2.220446049250313e-16
	angle := remEuclid(r.Angle.ToRaw(), tau)

	if math.Abs(angle) > eps {
		b.WriteString("angle: ")
		b.WriteString(r.Angle.Repr())
		b.WriteString(", ")
	}

	centerX := axisRatio(r.Center.X)
	centerY := axisRatio(r.Center.Y)
	if centerX.Get() != 0.5 || centerY.Get() != 0.5 {
		b.WriteString("center: (")
		b.WriteString(centerX.Repr())
		b.WriteString(", ")
		b.WriteString(centerY.Repr())
		b.WriteString("), ")
	}

	if r.Space != ColorSpaceOklab {
		b.WriteString("space: ")
		b.WriteString(colorSpaceRepr(r.Space))
		b.WriteString(", ")
	}

	if r.Relative != 0 {
		b.WriteString("relative: ")
		b.WriteString(relativeRepr(r.Relative))
		b.WriteString(", ")
	}

	for i, stop := range r.Stops {
		b.WriteByte('(')
		if rg, ok := stop.Color.(reprGetter); ok {
			b.WriteString(rg.Repr())
		}
		b.WriteString(", ")
		// Conic gradient stops are represented as angles in degrees
		b.WriteString(Angle{}.Deg(stop.Offset.Get() * 360.0).Repr())
		b.WriteByte(')')
		if i != len(r.Stops)-1 {
			b.WriteString(", ")
		}
	}

	b.WriteByte(')')
	return b.String()
}

func (r GradientStop) New(color Color, offset Ratio) GradientStop {
	return GradientStop{Color: color, Offset: &offset}
}

func (r LinearGradient) Repr() string {
	var b strings.Builder
	b.WriteString("gradient.linear(")

	tau := 2.0 * math.Pi
	halfPi := math.Pi / 2.0
	eps := 2.220446049250313e-16
	angle := remEuclid(r.Angle.ToRaw(), tau)

	if math.Abs(angle) < eps {
		// Default value (ltr), do nothing
	} else if math.Abs(angle-halfPi) < eps {
		b.WriteString("dir: rtl, ")
	} else if math.Abs(angle-math.Pi) < eps {
		b.WriteString("dir: ttb, ")
	} else if math.Abs(angle-3.0*halfPi) < eps {
		b.WriteString("dir: btt, ")
	} else {
		b.WriteString("angle: ")
		b.WriteString(r.Angle.Repr())
		b.WriteString(", ")
	}

	if r.Space != ColorSpaceOklab {
		b.WriteString("space: ")
		b.WriteString(colorSpaceRepr(r.Space))
		b.WriteString(", ")
	}

	if r.Relative != 0 {
		b.WriteString("relative: ")
		b.WriteString(relativeRepr(r.Relative))
		b.WriteString(", ")
	}

	for i, stop := range r.Stops {
		b.WriteByte('(')
		if rg, ok := stop.Color.(reprGetter); ok {
			b.WriteString(rg.Repr())
		}
		b.WriteString(", ")
		b.WriteString(stop.Offset.Repr())
		b.WriteByte(')')
		if i != len(r.Stops)-1 {
			b.WriteString(", ")
		}
	}

	b.WriteByte(')')
	return b.String()
}

func (r RadialGradient) Repr() string {
	var b strings.Builder
	b.WriteString("gradient.radial(")

	centerX := axisRatio(r.Center.X)
	centerY := axisRatio(r.Center.Y)
	if centerX.Get() != 0.5 || centerY.Get() != 0.5 {
		b.WriteString("center: (")
		b.WriteString(centerX.Repr())
		b.WriteString(", ")
		b.WriteString(centerY.Repr())
		b.WriteString("), ")
	}

	if r.Radius.Get() != 0.5 {
		b.WriteString("radius: ")
		b.WriteString(r.Radius.Repr())
		b.WriteString(", ")
	}

	focalX := axisRatio(r.FocalCenter.X)
	focalY := axisRatio(r.FocalCenter.Y)
	if focalX.Get() != centerX.Get() || focalY.Get() != centerY.Get() {
		b.WriteString("focal-center: (")
		b.WriteString(focalX.Repr())
		b.WriteString(", ")
		b.WriteString(focalY.Repr())
		b.WriteString("), ")
	}

	if r.FocalRadius.Get() != 0.0 {
		b.WriteString("focal-radius: ")
		b.WriteString(r.FocalRadius.Repr())
		b.WriteString(", ")
	}

	if r.Space != ColorSpaceOklab {
		b.WriteString("space: ")
		b.WriteString(colorSpaceRepr(r.Space))
		b.WriteString(", ")
	}

	if r.Relative != 0 {
		b.WriteString("relative: ")
		b.WriteString(relativeRepr(r.Relative))
		b.WriteString(", ")
	}

	for i, stop := range r.Stops {
		b.WriteByte('(')
		if rg, ok := stop.Color.(reprGetter); ok {
			b.WriteString(rg.Repr())
		}
		b.WriteString(", ")
		b.WriteString(stop.Offset.Repr())
		b.WriteByte(')')
		if i != len(r.Stops)-1 {
			b.WriteString(", ")
		}
	}

	b.WriteByte(')')
	return b.String()
}
