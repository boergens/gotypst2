package layout


type Em struct {
	Field0 Scalar
}

func (r Em) Zero() Em { panic("unimplemented") }

func (r Em) One() Em { panic("unimplemented") }

func (r Em) New(em float64) Em { panic("unimplemented") }

func (r Em) FromUnits(units ImplInto, unitsPerEm float64) Em { panic("unimplemented") }

func (r Em) FromAbs(length Abs, fontSize Abs) Em { panic("unimplemented") }

func (r Em) FromLength(length Length, fontSize Abs) Em { panic("unimplemented") }

func (r Em) Get() float64 { panic("unimplemented") }

func (r Em) Abs() Em { panic("unimplemented") }

func (r Em) At(fontSize Abs) Abs { panic("unimplemented") }

func (r Em) IsFinite() bool { panic("unimplemented") }

func (r Em) Repr() string { panic("unimplemented") }

func (r Em) Neg() Em { panic("unimplemented") }

func (r Em) Add(other Em) Em { panic("unimplemented") }

func (r Em) Sub(other Em) Em { panic("unimplemented") }

func (r Em) Mul(other float64) Em { panic("unimplemented") }

func (r Em) Div(other float64) Em { panic("unimplemented") }

func (r *Em) AddAssign(other Em) {}

func (r *Em) SubAssign(other Em) {}

func (r *Em) MulAssign(other float64) {}

func (r *Em) DivAssign(other float64) {}

func (r Em) Sum(iter interface{}) Em { panic("unimplemented") }
