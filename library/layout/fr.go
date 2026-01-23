package layout

import (
	"fmt"
	"math"
)

type Fr struct {
	Field0 Scalar
}

func (r Fr) Zero() Fr {
	return Fr{Field0: Scalar{Value: 0.0}}
}

func (r Fr) One() Fr {
	return Fr{Field0: Scalar{Value: 1.0}}
}

func (r Fr) New(ratio float64) Fr {
	return Fr{Field0: Scalar{Value: ratio}}
}

func (r Fr) Get() float64 {
	return r.Field0.Value
}

func (r Fr) Abs() Fr {
	return Fr{Field0: Scalar{Value: math.Abs(r.Field0.Value)}}
}

func (r Fr) Share(total Fr, remaining Abs) Abs {
	ratio := r.Field0.Value / total.Field0.Value
	if !math.IsInf(ratio, 0) && !math.IsNaN(ratio) && remaining.IsFinite() {
		result := remaining.Mul(ratio)
		return result.Max(Abs{}.Zero())
	}
	return Abs{}.Zero()
}

func (r Fr) IsFinite() bool {
	return !math.IsInf(r.Field0.Value, 0) && !math.IsNaN(r.Field0.Value)
}

func (r Fr) Repr() string {
	return fmt.Sprintf("%gfr", r.Field0.Value)
}

func (r Fr) Neg() Fr {
	return Fr{Field0: Scalar{Value: -r.Field0.Value}}
}

func (r Fr) Add(other Fr) Fr {
	return Fr{Field0: Scalar{Value: r.Field0.Value + other.Field0.Value}}
}

func (r Fr) Sub(other Fr) Fr {
	return Fr{Field0: Scalar{Value: r.Field0.Value - other.Field0.Value}}
}

func (r Fr) Mul(other float64) Fr {
	return Fr{Field0: Scalar{Value: r.Field0.Value * other}}
}

func (r Fr) Div(other Fr) float64 {
	return r.Field0.Value / other.Field0.Value
}

func (r *Fr) AddAssign(other Fr) {
	r.Field0.Value += other.Field0.Value
}

func (r *Fr) SubAssign(other Fr) {
	r.Field0.Value -= other.Field0.Value
}

func (r *Fr) MulAssign(other float64) {
	r.Field0.Value *= other
}

func (r *Fr) DivAssign(other float64) {
	r.Field0.Value /= other
}

func (r Fr) Sum(iter interface{}) Fr {
	var sum float64
	if frs, ok := iter.([]Fr); ok {
		for _, f := range frs {
			sum += f.Field0.Value
		}
	}
	return Fr{Field0: Scalar{Value: sum}}
}
