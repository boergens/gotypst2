package layout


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

func (r Abs) Zero() Abs { panic("unimplemented") }

func (r Abs) Inf() Abs { panic("unimplemented") }

func (r Abs) Raw(raw float64) Abs { panic("unimplemented") }

func (r Abs) WithUnit(val float64, unit AbsUnit) Abs { panic("unimplemented") }

func (r Abs) Pt(pt float64) Abs { panic("unimplemented") }

func (r Abs) Mm(mm float64) Abs { panic("unimplemented") }

func (r Abs) Cm(cm float64) Abs { panic("unimplemented") }

func (r Abs) Inches(inches float64) Abs { panic("unimplemented") }

func (r Abs) ToRaw() float64 { panic("unimplemented") }

func (r Abs) Scalar() Scalar { panic("unimplemented") }

func (r Abs) ToUnit(unit AbsUnit) float64 { panic("unimplemented") }

func (r Abs) ToPt() float64 { panic("unimplemented") }

func (r Abs) ToMm() float64 { panic("unimplemented") }

func (r Abs) ToCm() float64 { panic("unimplemented") }

func (r Abs) ToInches() float64 { panic("unimplemented") }

func (r Abs) Abs() Abs { panic("unimplemented") }

func (r Abs) Min(other Abs) Abs { panic("unimplemented") }

func (r *Abs) SetMin(other Abs) {}

func (r Abs) Max(other Abs) Abs { panic("unimplemented") }

func (r *Abs) SetMax(other Abs) {}

func (r Abs) Fits(other Abs) bool { panic("unimplemented") }

func (r Abs) ApproxEq(other Abs) bool { panic("unimplemented") }

func (r Abs) ApproxEmpty() bool { panic("unimplemented") }

func (r Abs) Signum() float64 { panic("unimplemented") }

func (r Abs) IsFinite() bool { panic("unimplemented") }

func (r Abs) Repr() string { panic("unimplemented") }

func (r Abs) Neg() Abs { panic("unimplemented") }

func (r Abs) Add(other Abs) Abs { panic("unimplemented") }

func (r Abs) Sub(other Abs) Abs { panic("unimplemented") }

func (r Abs) Mul(other float64) Abs { panic("unimplemented") }

func (r Abs) Div(other float64) Abs { panic("unimplemented") }

func (r *Abs) AddAssign(other Abs) {}

func (r *Abs) SubAssign(other Abs) {}

func (r *Abs) MulAssign(other float64) {}

func (r *Abs) DivAssign(other float64) {}

func (r Abs) Rem(other Abs) Output { panic("unimplemented") }

func (r Abs) Sum(iter interface{}) Abs { panic("unimplemented") }

func (r F64) Mul(other Abs) Abs { panic("unimplemented") }
