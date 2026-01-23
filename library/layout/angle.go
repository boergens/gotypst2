package layout

import (
	"fmt"
	"math"
)

type Angle struct {
	Field0 Scalar
}

type AngleUnit int

const (
	AngleUnitRad AngleUnit = iota
	AngleUnitDeg
)

type Quadrant int

const (
	QuadrantFirst Quadrant = iota
	QuadrantSecond
	QuadrantThird
	QuadrantFourth
)

func (r Angle) Zero() Angle {
	return Angle{Field0: Scalar{Value: 0.0}}
}

func (r Angle) Raw(raw float64) Angle {
	return Angle{Field0: Scalar{Value: raw}}
}

func (r Angle) WithUnit(val float64, unit AngleUnit) Angle {
	switch unit {
	case AngleUnitRad:
		return Angle{Field0: Scalar{Value: val}}
	case AngleUnitDeg:
		return Angle{Field0: Scalar{Value: val * math.Pi / 180.0}}
	default:
		return Angle{Field0: Scalar{Value: val}}
	}
}

func (r Angle) Rad(rad float64) Angle {
	return Angle{Field0: Scalar{Value: rad}}
}

func (r Angle) Deg(deg float64) Angle {
	return Angle{Field0: Scalar{Value: deg * math.Pi / 180.0}}
}

func (r Angle) FromRatio(ratio Ratio) Angle {
	return Angle{Field0: Scalar{Value: ratio.Field0.Value * 2.0 * math.Pi}}
}

func (r Angle) ToRaw() float64 {
	return r.Field0.Value
}

func (r Angle) ToUnit(unit AngleUnit) float64 {
	switch unit {
	case AngleUnitRad:
		return r.Field0.Value
	case AngleUnitDeg:
		return r.Field0.Value * 180.0 / math.Pi
	default:
		return r.Field0.Value
	}
}

func (r Angle) Normalized() Angle {
	twoPi := 2.0 * math.Pi
	val := math.Mod(r.Field0.Value, twoPi)
	if val < 0 {
		val += twoPi
	}
	return Angle{Field0: Scalar{Value: val}}
}

func (r Angle) Abs() Angle {
	return Angle{Field0: Scalar{Value: math.Abs(r.Field0.Value)}}
}

func (r Angle) Sin() float64 {
	return math.Sin(r.Field0.Value)
}

func (r Angle) Cos() float64 {
	return math.Cos(r.Field0.Value)
}

func (r Angle) Tan() float64 {
	return math.Tan(r.Field0.Value)
}

func (r Angle) Asin(x float64) Angle {
	return Angle{Field0: Scalar{Value: math.Asin(x)}}
}

func (r Angle) Acos(x float64) Angle {
	return Angle{Field0: Scalar{Value: math.Acos(x)}}
}

func (r Angle) Atan(x float64) Angle {
	return Angle{Field0: Scalar{Value: math.Atan(x)}}
}

func (r Angle) Atan2(y float64, x float64) Angle {
	return Angle{Field0: Scalar{Value: math.Atan2(y, x)}}
}

func (r Angle) Quadrant() Quadrant {
	norm := r.Normalized()
	val := norm.Field0.Value
	halfPi := math.Pi / 2.0
	switch {
	case val < halfPi:
		return QuadrantFirst
	case val < math.Pi:
		return QuadrantSecond
	case val < 3.0*halfPi:
		return QuadrantThird
	default:
		return QuadrantFourth
	}
}

func (r Angle) ToRad() float64 {
	return r.Field0.Value
}

func (r Angle) ToDeg() float64 {
	return r.Field0.Value * 180.0 / math.Pi
}

func (r Angle) Constructor() *NativeFuncData {
	return nil
}

func (r Angle) Scope() Scope {
	return Scope{}
}

func (r Angle) IsFinite() bool {
	return !math.IsInf(r.Field0.Value, 0) && !math.IsNaN(r.Field0.Value)
}

func (r Angle) Repr() string {
	deg := r.Field0.Value * 180.0 / math.Pi
	if deg == math.Trunc(deg) {
		return fmt.Sprintf("%gdeg", deg)
	}
	return fmt.Sprintf("%gdeg", deg)
}

func (r Angle) Neg() Angle {
	return Angle{Field0: Scalar{Value: -r.Field0.Value}}
}

func (r Angle) Add(other Angle) Angle {
	return Angle{Field0: Scalar{Value: r.Field0.Value + other.Field0.Value}}
}

func (r Angle) Sub(other Angle) Angle {
	return Angle{Field0: Scalar{Value: r.Field0.Value - other.Field0.Value}}
}

func (r Angle) Mul(other float64) Angle {
	return Angle{Field0: Scalar{Value: r.Field0.Value * other}}
}

func (r Angle) Div(other Angle) float64 {
	return r.Field0.Value / other.Field0.Value
}

func (r *Angle) AddAssign(other Angle) {
	r.Field0.Value += other.Field0.Value
}

func (r *Angle) SubAssign(other Angle) {
	r.Field0.Value -= other.Field0.Value
}

func (r *Angle) MulAssign(other float64) {
	r.Field0.Value *= other
}

func (r *Angle) DivAssign(other float64) {
	r.Field0.Value /= other
}

func (r Angle) Sum(iter interface{}) Angle {
	var sum float64
	if angles, ok := iter.([]Angle); ok {
		for _, a := range angles {
			sum += a.Field0.Value
		}
	}
	return Angle{Field0: Scalar{Value: sum}}
}
