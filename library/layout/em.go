package layout

import (
	"fmt"
	"math"
)

type Em struct {
	Field0 Scalar
}

func (r Em) Zero() Em {
	return Em{Field0: Scalar{Value: 0.0}}
}

func (r Em) One() Em {
	return Em{Field0: Scalar{Value: 1.0}}
}

func (r Em) New(em float64) Em {
	return Em{Field0: Scalar{Value: em}}
}

func (r Em) FromUnits(units ImplInto, unitsPerEm float64) Em {
	var v float64
	if f, ok := units.(float64); ok {
		v = f
	}
	return Em{Field0: Scalar{Value: v / unitsPerEm}}
}

func (r Em) FromAbs(length Abs, fontSize Abs) Em {
	result := length.ToRaw() / fontSize.ToRaw()
	if !math.IsInf(result, 0) && !math.IsNaN(result) {
		return Em{Field0: Scalar{Value: result}}
	}
	return Em{}.Zero()
}

func (r Em) FromLength(length Length, fontSize Abs) Em {
	return Em{Field0: Scalar{Value: length.Em.Field0.Value + Em{}.FromAbs(length.Abs, fontSize).Field0.Value}}
}

func (r Em) Get() float64 {
	return r.Field0.Value
}

func (r Em) Abs() Em {
	return Em{Field0: Scalar{Value: math.Abs(r.Field0.Value)}}
}

func (r Em) At(fontSize Abs) Abs {
	resolved := fontSize.Mul(r.Field0.Value)
	if resolved.IsFinite() {
		return resolved
	}
	return Abs{}.Zero()
}

func (r Em) IsFinite() bool {
	return !math.IsInf(r.Field0.Value, 0) && !math.IsNaN(r.Field0.Value)
}

func (r Em) Repr() string {
	return fmt.Sprintf("%gem", r.Field0.Value)
}

func (r Em) Neg() Em {
	return Em{Field0: Scalar{Value: -r.Field0.Value}}
}

func (r Em) Add(other Em) Em {
	return Em{Field0: Scalar{Value: r.Field0.Value + other.Field0.Value}}
}

func (r Em) Sub(other Em) Em {
	return Em{Field0: Scalar{Value: r.Field0.Value - other.Field0.Value}}
}

func (r Em) Mul(other float64) Em {
	return Em{Field0: Scalar{Value: r.Field0.Value * other}}
}

func (r Em) Div(other float64) Em {
	return Em{Field0: Scalar{Value: r.Field0.Value / other}}
}

func (r *Em) AddAssign(other Em) {
	r.Field0.Value += other.Field0.Value
}

func (r *Em) SubAssign(other Em) {
	r.Field0.Value -= other.Field0.Value
}

func (r *Em) MulAssign(other float64) {
	r.Field0.Value *= other
}

func (r *Em) DivAssign(other float64) {
	r.Field0.Value /= other
}

func (r Em) Sum(iter interface{}) Em {
	var sum float64
	if ems, ok := iter.([]Em); ok {
		for _, e := range ems {
			sum += e.Field0.Value
		}
	}
	return Em{Field0: Scalar{Value: sum}}
}
