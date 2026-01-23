package layout

import "fmt"

type Length struct {
	Abs Abs
	Em  Em
}

func (r Length) Zero() Length {
	return Length{Abs: Abs{}.Zero(), Em: Em{}.Zero()}
}

func (r Length) TryAbs() *Length {
	if r.Abs.IsZero() || r.Em.IsZero() {
		result := Length{Abs: r.Abs.Abs(), Em: r.Em.Abs()}
		return &result
	}
	return nil
}

func (r Length) TryDiv(other Length) *float64 {
	if r.Abs.IsZero() && other.Abs.IsZero() {
		result := r.Em.Field0.Value / other.Em.Field0.Value
		return &result
	}
	if r.Em.IsZero() && other.Em.IsZero() {
		result := r.Abs.ToRaw() / other.Abs.ToRaw()
		return &result
	}
	return nil
}

func (r Length) At(fontSize Abs) Abs {
	return r.Abs.Add(r.Em.At(fontSize))
}

func (r Length) ensureThatEmIsZero(span Span, unit string) error {
	if r.Em == (Em{}.Zero()) {
		return nil
	}
	return fmt.Errorf("cannot convert a length with non-zero em units (%s) to %s", r.Repr(), unit)
}

func (r Length) ToPt(span Span) (float64, error) {
	if err := r.ensureThatEmIsZero(span, "pt"); err != nil {
		return 0, err
	}
	return r.Abs.ToPt(), nil
}

func (r Length) ToMm(span Span) (float64, error) {
	if err := r.ensureThatEmIsZero(span, "mm"); err != nil {
		return 0, err
	}
	return r.Abs.ToMm(), nil
}

func (r Length) ToCm(span Span) (float64, error) {
	if err := r.ensureThatEmIsZero(span, "cm"); err != nil {
		return 0, err
	}
	return r.Abs.ToCm(), nil
}

func (r Length) ToInches(span Span) (float64, error) {
	if err := r.ensureThatEmIsZero(span, "inches"); err != nil {
		return 0, err
	}
	return r.Abs.ToInches(), nil
}

func (r Length) ToAbsolute(context Tracked) (Length, error) {
	return Length{Abs: r.At(Abs{})}, nil
}

func (r Length) Constructor() *NativeFuncData {
	return nil
}

func (r Length) Scope() Scope {
	return Scope{}
}

func (r Length) Repr() string {
	absZero := r.Abs.IsZero()
	emZero := r.Em.IsZero()
	switch {
	case !absZero && !emZero:
		return fmt.Sprintf("%s + %s", r.Abs.Repr(), r.Em.Repr())
	case absZero && !emZero:
		return r.Em.Repr()
	default:
		return r.Abs.Repr()
	}
}

func (r Length) IsFinite() bool {
	return r.Abs.IsFinite() && r.Em.IsFinite()
}

func (r Length) Neg() Output {
	return Output{Value: Length{Abs: r.Abs.Neg(), Em: r.Em.Neg()}}
}

func (r Length) Add(rhs Length) Output {
	return Output{Value: Length{Abs: r.Abs.Add(rhs.Abs), Em: r.Em.Add(rhs.Em)}}
}

func (r Length) Sub(other Length) Length {
	return Length{Abs: r.Abs.Sub(other.Abs), Em: r.Em.Sub(other.Em)}
}

func (r Length) Mul(rhs float64) Output {
	return Output{Value: Length{Abs: r.Abs.Mul(rhs), Em: r.Em.Mul(rhs)}}
}

func (r Length) Div(rhs float64) Output {
	return Output{Value: Length{Abs: r.Abs.Div(rhs), Em: r.Em.Div(rhs)}}
}

func (r *Length) AddAssign(other Length) {
	r.Abs.AddAssign(other.Abs)
	r.Em.AddAssign(other.Em)
}

func (r *Length) SubAssign(other Length) {
	r.Abs.SubAssign(other.Abs)
	r.Em.SubAssign(other.Em)
}

func (r *Length) MulAssign(other float64) {
	r.Abs.MulAssign(other)
	r.Em.MulAssign(other)
}

func (r *Length) DivAssign(other float64) {
	r.Abs.DivAssign(other)
	r.Em.DivAssign(other)
}
