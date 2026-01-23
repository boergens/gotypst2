package layout

import (
	"fmt"
	"math"
)

type Ratio struct {
	Field0 Scalar
}

func (r F64) Div(other Ratio) F64 {
	return F64(float64(r) / other.Field0.Value)
}

func (r Ratio) Zero() Ratio {
	return Ratio{Field0: Scalar{Value: 0.0}}
}

func (r Ratio) One() Ratio {
	return Ratio{Field0: Scalar{Value: 1.0}}
}

func (r Ratio) New(ratio float64) Ratio {
	return Ratio{Field0: Scalar{Value: ratio}}
}

func (r Ratio) Get() float64 {
	return r.Field0.Value
}

func (r Ratio) Scalar() Scalar {
	return r.Field0
}

func (r Ratio) IsZero() bool {
	return r.Field0.Value == 0.0
}

func (r Ratio) IsOne() bool {
	return r.Field0.Value == 1.0
}

func (r Ratio) Abs() Ratio {
	return Ratio{Field0: Scalar{Value: math.Abs(r.Field0.Value)}}
}

func (r Ratio) Of(whole interface{}) interface{} {
	switch w := whole.(type) {
	case Abs:
		result := w.Mul(r.Field0.Value)
		if result.IsFinite() {
			return result
		}
		return Abs{}.Zero()
	case float64:
		result := w * r.Field0.Value
		if !math.IsInf(result, 0) && !math.IsNaN(result) {
			return result
		}
		return 0.0
	}
	return whole
}

func (r Ratio) Repr() string {
	return fmt.Sprintf("%g%%", r.Field0.Value*100.0)
}

func (r Ratio) Neg() Ratio {
	return Ratio{Field0: Scalar{Value: -r.Field0.Value}}
}

func (r Ratio) Add(other Ratio) Ratio {
	return Ratio{Field0: Scalar{Value: r.Field0.Value + other.Field0.Value}}
}

func (r Ratio) Sub(other Ratio) Ratio {
	return Ratio{Field0: Scalar{Value: r.Field0.Value - other.Field0.Value}}
}

func (r Ratio) Mul(other Ratio) Ratio {
	return Ratio{Field0: Scalar{Value: r.Field0.Value * other.Field0.Value}}
}

func (r Ratio) Div(other Ratio) float64 {
	return r.Field0.Value / other.Field0.Value
}

func (r *Ratio) AddAssign(other Ratio) {
	r.Field0.Value += other.Field0.Value
}

func (r *Ratio) SubAssign(other Ratio) {
	r.Field0.Value -= other.Field0.Value
}

func (r *Ratio) MulAssign(other Ratio) {
	r.Field0.Value *= other.Field0.Value
}

func (r *Ratio) DivAssign(other float64) {
	r.Field0.Value /= other
}
