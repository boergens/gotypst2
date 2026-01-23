package layout


type Ratio struct {
	Field0 Scalar
}

func (r F64) Div(other Ratio) F64 { panic("unimplemented") }

func (r Ratio) Zero() Ratio { panic("unimplemented") }

func (r Ratio) One() Ratio { panic("unimplemented") }

func (r Ratio) New(ratio float64) Ratio { panic("unimplemented") }

func (r Ratio) Get() float64 { panic("unimplemented") }

func (r Ratio) Scalar() Scalar { panic("unimplemented") }

func (r Ratio) IsZero() bool { panic("unimplemented") }

func (r Ratio) IsOne() bool { panic("unimplemented") }

func (r Ratio) Abs() Ratio { panic("unimplemented") }

func (r Ratio) Of(whole interface{}) interface{} { panic("unimplemented") }

func (r Ratio) Repr() string { panic("unimplemented") }

func (r Ratio) Neg() Ratio { panic("unimplemented") }

func (r Ratio) Add(other Ratio) Ratio { panic("unimplemented") }

func (r Ratio) Sub(other Ratio) Ratio { panic("unimplemented") }

func (r Ratio) Mul(other Ratio) Ratio { panic("unimplemented") }

func (r Ratio) Div(other Ratio) float64 { panic("unimplemented") }

func (r *Ratio) AddAssign(other Ratio) {}

func (r *Ratio) SubAssign(other Ratio) {}

func (r *Ratio) MulAssign(other Ratio) {}

func (r *Ratio) DivAssign(other float64) {}
