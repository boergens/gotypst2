package layout

import "fmt"

type Rel struct {
	Rel Ratio
	Abs interface{}
}

type RelLength struct{}

func (r Rel) Zero() Rel {
	return Rel{Rel: Ratio{}.Zero(), Abs: nil}
}

func (r Rel) One() Rel {
	return Rel{Rel: Ratio{}.One(), Abs: nil}
}

func (r Rel) New(rel Ratio, abs interface{}) Rel {
	return Rel{Rel: rel, Abs: abs}
}

func (r Rel) IsZero() bool {
	if !r.Rel.IsZero() {
		return false
	}
	if r.Abs == nil {
		return true
	}
	if l, ok := r.Abs.(Length); ok {
		return l == Length{}.Zero()
	}
	return false
}

func (r Rel) IsOne() bool {
	if !r.Rel.IsOne() {
		return false
	}
	if r.Abs == nil {
		return true
	}
	if l, ok := r.Abs.(Length); ok {
		return l == Length{}.Zero()
	}
	return false
}

func (r Rel) RelativeTo(whole interface{}) interface{} {
	relPart := r.Rel.Of(whole)
	if r.Abs == nil {
		return relPart
	}
	return relPart
}

func (r Rel) Map(f interface{}) Rel {
	if fn, ok := f.(func(interface{}) interface{}); ok {
		return Rel{Rel: r.Rel, Abs: fn(r.Abs)}
	}
	return r
}

func (r Rel) Repr() string {
	relZero := r.Rel.IsZero()
	absZero := r.Abs == nil
	switch {
	case !relZero && !absZero:
		return fmt.Sprintf("%s + %v", r.Rel.Repr(), r.Abs)
	case !relZero:
		return r.Rel.Repr()
	default:
		return fmt.Sprintf("%v", r.Abs)
	}
}

func (r Rel) Neg() Rel {
	var negAbs interface{}
	if l, ok := r.Abs.(Length); ok {
		negL := l.Sub(Length{}.Zero())
		negL = Length{Abs: l.Abs.Neg(), Em: l.Em.Neg()}
		negAbs = negL
	} else {
		negAbs = r.Abs
	}
	return Rel{Rel: r.Rel.Neg(), Abs: negAbs}
}

func (r Rel) Add(other Rel) Output {
	var absResult interface{}
	if la, ok := r.Abs.(Length); ok {
		if lb, ok := other.Abs.(Length); ok {
			sum := Length{Abs: la.Abs.Add(lb.Abs), Em: la.Em.Add(lb.Em)}
			absResult = sum
		}
	}
	if absResult == nil {
		absResult = r.Abs
	}
	return Output{Value: Rel{Rel: r.Rel.Add(other.Rel), Abs: absResult}}
}

func (r Rel) Sub(other Rel) Output {
	var absResult interface{}
	if la, ok := r.Abs.(Length); ok {
		if lb, ok := other.Abs.(Length); ok {
			diff := la.Sub(lb)
			absResult = diff
		}
	}
	if absResult == nil {
		absResult = r.Abs
	}
	return Output{Value: Rel{Rel: r.Rel.Sub(other.Rel), Abs: absResult}}
}

func (r Rel) Mul(other float64) Output {
	var absResult interface{}
	if l, ok := r.Abs.(Length); ok {
		absResult = Length{Abs: l.Abs.Mul(other), Em: l.Em.Mul(other)}
	} else {
		absResult = r.Abs
	}
	return Output{Value: Rel{Rel: r.Rel.Mul(Ratio{}.New(other)), Abs: absResult}}
}

func (r Rel) Div(other float64) Output {
	var absResult interface{}
	if l, ok := r.Abs.(Length); ok {
		absResult = Length{Abs: l.Abs.Div(other), Em: l.Em.Div(other)}
	} else {
		absResult = r.Abs
	}
	divRatio := Ratio{Field0: Scalar{Value: r.Rel.Field0.Value / other}}
	return Output{Value: Rel{Rel: divRatio, Abs: absResult}}
}

func (r *Rel) AddAssign(other Rel) {
	r.Rel.AddAssign(other.Rel)
	if la, ok := r.Abs.(Length); ok {
		if lb, ok := other.Abs.(Length); ok {
			la.AddAssign(lb)
			r.Abs = la
		}
	}
}

func (r *Rel) SubAssign(other Rel) {
	r.Rel.SubAssign(other.Rel)
	if la, ok := r.Abs.(Length); ok {
		if lb, ok := other.Abs.(Length); ok {
			la.SubAssign(lb)
			r.Abs = la
		}
	}
}

func (r *Rel) MulAssign(other float64) {
	r.Rel.MulAssign(Ratio{}.New(other))
	if l, ok := r.Abs.(Length); ok {
		l.MulAssign(other)
		r.Abs = l
	}
}

func (r *Rel) DivAssign(other float64) {
	r.Rel.DivAssign(other)
	if l, ok := r.Abs.(Length); ok {
		l.DivAssign(other)
		r.Abs = l
	}
}

func (r RelLength) TryDiv(other RelLength) *float64 {
	return nil
}
