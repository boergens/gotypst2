package layout


type Angle struct {
	Field0 Scalar
}

type AngleUnit int

const (
	AngleUnitRad AngleUnit = iota
	AngleUnitDeg
)

type Quadrant int

const (
	QuadrantFirst Quadrant = iota
	QuadrantSecond
	QuadrantThird
	QuadrantFourth
)

func (r Angle) Zero() Angle { panic("unimplemented") }

func (r Angle) Raw(raw float64) Angle { panic("unimplemented") }

func (r Angle) WithUnit(val float64, unit AngleUnit) Angle { panic("unimplemented") }

func (r Angle) Rad(rad float64) Angle { panic("unimplemented") }

func (r Angle) Deg(deg float64) Angle { panic("unimplemented") }

func (r Angle) FromRatio(r Ratio) Angle { panic("unimplemented") }

func (r Angle) ToRaw() float64 { panic("unimplemented") }

func (r Angle) ToUnit(unit AngleUnit) float64 { panic("unimplemented") }

func (r Angle) Normalized() Angle { panic("unimplemented") }

func (r Angle) Abs() Angle { panic("unimplemented") }

func (r Angle) Sin() float64 { panic("unimplemented") }

func (r Angle) Cos() float64 { panic("unimplemented") }

func (r Angle) Tan() float64 { panic("unimplemented") }

func (r Angle) Asin(x float64) Angle { panic("unimplemented") }

func (r Angle) Acos(x float64) Angle { panic("unimplemented") }

func (r Angle) Atan(x float64) Angle { panic("unimplemented") }

func (r Angle) Atan2(y float64, x float64) Angle { panic("unimplemented") }

func (r Angle) Quadrant() Quadrant { panic("unimplemented") }

func (r Angle) ToRad() float64 { panic("unimplemented") }

func (r Angle) ToDeg() float64 { panic("unimplemented") }

func (r Angle) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Angle) Scope() Scope { panic("unimplemented") }

func (r Angle) IsFinite() bool { panic("unimplemented") }

func (r Angle) Repr() string { panic("unimplemented") }

func (r Angle) Neg() Angle { panic("unimplemented") }

func (r Angle) Add(other Angle) Angle { panic("unimplemented") }

func (r Angle) Sub(other Angle) Angle { panic("unimplemented") }

func (r Angle) Mul(other float64) Angle { panic("unimplemented") }

func (r Angle) Div(other Angle) float64 { panic("unimplemented") }

func (r *Angle) AddAssign(other Angle) {}

func (r *Angle) SubAssign(other Angle) {}

func (r *Angle) MulAssign(other float64) {}

func (r *Angle) DivAssign(other float64) {}

func (r Angle) Sum(iter interface{}) Angle { panic("unimplemented") }
