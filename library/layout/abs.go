package layout

import (
	"fmt"
	"math"
)

type Abs struct {
	Field0 Scalar
}

type AbsUnit int

const (
	AbsUnitPt AbsUnit = iota
	AbsUnitMm
	AbsUnitCm
	AbsUnitIn
)

type F64 struct{}

const absEPS = 1e-4

func absUnitRawScale(unit AbsUnit) float64 {
	switch unit {
	case AbsUnitPt:
		return 127.0
	case AbsUnitMm:
		return 360.0
	case AbsUnitCm:
		return 3600.0
	case AbsUnitIn:
		return 9144.0
	default:
		return 127.0
	}
}

func (r Abs) Zero() Abs {
	return Abs{Field0: Scalar{Value: 0.0}}
}

func (r Abs) Inf() Abs {
	return Abs{Field0: Scalar{Value: math.Inf(1)}}
}

func (r Abs) Raw(raw float64) Abs {
	return Abs{Field0: Scalar{Value: raw}}
}

func (r Abs) WithUnit(val float64, unit AbsUnit) Abs {
	return Abs{Field0: Scalar{Value: val * absUnitRawScale(unit)}}
}

func (r Abs) Pt(pt float64) Abs {
	return r.WithUnit(pt, AbsUnitPt)
}

func (r Abs) Mm(mm float64) Abs {
	return r.WithUnit(mm, AbsUnitMm)
}

func (r Abs) Cm(cm float64) Abs {
	return r.WithUnit(cm, AbsUnitCm)
}

func (r Abs) Inches(inches float64) Abs {
	return r.WithUnit(inches, AbsUnitIn)
}

func (r Abs) ToRaw() float64 {
	return r.Field0.Value
}

func (r Abs) Scalar() Scalar {
	return r.Field0
}

func (r Abs) ToUnit(unit AbsUnit) float64 {
	return r.ToRaw() / absUnitRawScale(unit)
}

func (r Abs) ToPt() float64 {
	return r.ToUnit(AbsUnitPt)
}

func (r Abs) ToMm() float64 {
	return r.ToUnit(AbsUnitMm)
}

func (r Abs) ToCm() float64 {
	return r.ToUnit(AbsUnitCm)
}

func (r Abs) ToInches() float64 {
	return r.ToUnit(AbsUnitIn)
}

func (r Abs) Abs() Abs {
	return Abs{Field0: Scalar{Value: math.Abs(r.Field0.Value)}}
}

func (r Abs) Min(other Abs) Abs {
	if r.Field0.Value < other.Field0.Value {
		return r
	}
	return other
}

func (r *Abs) SetMin(other Abs) {
	if other.Field0.Value < r.Field0.Value {
		r.Field0.Value = other.Field0.Value
	}
}

func (r Abs) Max(other Abs) Abs {
	if r.Field0.Value > other.Field0.Value {
		return r
	}
	return other
}

func (r *Abs) SetMax(other Abs) {
	if other.Field0.Value > r.Field0.Value {
		r.Field0.Value = other.Field0.Value
	}
}

func (r Abs) Fits(other Abs) bool {
	return r.Field0.Value+absEPS >= other.Field0.Value
}

func (r Abs) ApproxEq(other Abs) bool {
	return r == other || math.Abs(r.Field0.Value-other.Field0.Value) < absEPS
}

func (r Abs) ApproxEmpty() bool {
	return r.Field0.Value <= absEPS
}

func (r Abs) Signum() float64 {
	v := r.Field0.Value
	if math.IsNaN(v) {
		return math.NaN()
	}
	return math.Copysign(1, v)
}

func (r Abs) IsFinite() bool {
	return !math.IsInf(r.Field0.Value, 0) && !math.IsNaN(r.Field0.Value)
}

func (r Abs) Repr() string {
	pt := r.ToPt()
	return fmt.Sprintf("%gpt", pt)
}

func (r Abs) Neg() Abs {
	return Abs{Field0: Scalar{Value: -r.Field0.Value}}
}

func (r Abs) Add(other Abs) Abs {
	return Abs{Field0: Scalar{Value: r.Field0.Value + other.Field0.Value}}
}

func (r Abs) Sub(other Abs) Abs {
	return Abs{Field0: Scalar{Value: r.Field0.Value - other.Field0.Value}}
}

func (r Abs) Mul(other float64) Abs {
	return Abs{Field0: Scalar{Value: r.Field0.Value * other}}
}

func (r Abs) Div(other float64) Abs {
	return Abs{Field0: Scalar{Value: r.Field0.Value / other}}
}

func (r *Abs) AddAssign(other Abs) {
	r.Field0.Value += other.Field0.Value
}

func (r *Abs) SubAssign(other Abs) {
	r.Field0.Value -= other.Field0.Value
}

func (r *Abs) MulAssign(other float64) {
	r.Field0.Value *= other
}

func (r *Abs) DivAssign(other float64) {
	r.Field0.Value /= other
}

func (r Abs) Rem(other Abs) Abs {
	return Abs{Field0: Scalar{Value: math.Mod(r.Field0.Value, other.Field0.Value)}}
}

func (r Abs) Sum(iter interface{}) Abs {
	var sum float64
	if lengths, ok := iter.([]Abs); ok {
		for _, a := range lengths {
			sum += a.Field0.Value
		}
	}
	return Abs{Field0: Scalar{Value: sum}}
}

func (r F64) Mul(other Abs) Abs {
	return other
}
