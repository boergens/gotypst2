package layout


type Fr struct {
	Field0 Scalar
}

func (r Fr) Zero() Fr { panic("unimplemented") }

func (r Fr) One() Fr { panic("unimplemented") }

func (r Fr) New(ratio float64) Fr { panic("unimplemented") }

func (r Fr) Get() float64 { panic("unimplemented") }

func (r Fr) Abs() Fr { panic("unimplemented") }

func (r Fr) Share(total Fr, remaining Abs) Abs { panic("unimplemented") }

func (r Fr) IsFinite() bool { panic("unimplemented") }

func (r Fr) Repr() string { panic("unimplemented") }

func (r Fr) Neg() Fr { panic("unimplemented") }

func (r Fr) Add(other Fr) Fr { panic("unimplemented") }

func (r Fr) Sub(other Fr) Fr { panic("unimplemented") }

func (r Fr) Mul(other float64) Fr { panic("unimplemented") }

func (r Fr) Div(other Fr) float64 { panic("unimplemented") }

func (r *Fr) AddAssign(other Fr) {}

func (r *Fr) SubAssign(other Fr) {}

func (r *Fr) MulAssign(other float64) {}

func (r *Fr) DivAssign(other float64) {}

func (r Fr) Sum(iter interface{}) Fr { panic("unimplemented") }
