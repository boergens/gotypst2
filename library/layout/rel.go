package layout


type Rel struct {
	Rel Ratio
	Abs interface{}
}

type RelLength struct{}

func (r Rel) Zero() Rel { panic("unimplemented") }

func (r Rel) One() Rel { panic("unimplemented") }

func (r Rel) New(rel Ratio, abs interface{}) Rel { panic("unimplemented") }

func (r Rel) IsZero() bool { panic("unimplemented") }

func (r Rel) IsOne() bool { panic("unimplemented") }

func (r Rel) RelativeTo(whole interface{}) interface{} { panic("unimplemented") }

func (r Rel) Map(f interface{}) Rel { panic("unimplemented") }

func (r Rel) Repr() string { panic("unimplemented") }

func (r Rel) Neg() Rel { panic("unimplemented") }

func (r Rel) Add(other Rel) Output { panic("unimplemented") }

func (r Rel) Sub(other Rel) Output { panic("unimplemented") }

func (r Rel) Mul(other float64) Output { panic("unimplemented") }

func (r Rel) Div(other float64) Output { panic("unimplemented") }

func (r *Rel) AddAssign(other Rel) {}

func (r *Rel) SubAssign(other Rel) {}

func (r *Rel) MulAssign(other float64) {}

func (r *Rel) DivAssign(other float64) {}

func (r RelLength) TryDiv(other RelLength) *float64 { panic("unimplemented") }
