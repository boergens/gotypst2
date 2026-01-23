package layout


type Point struct {
	X Abs
	Y Abs
}

func (r Point) Zero() Point { panic("unimplemented") }

func (r Point) New(x Abs, y Abs) Point { panic("unimplemented") }

func (r Point) Splat(value Abs) Point { panic("unimplemented") }

func (r Point) WithX(x Abs) Point { panic("unimplemented") }

func (r Point) WithY(y Abs) Point { panic("unimplemented") }

func (r Point) Min(other Point) Point { panic("unimplemented") }

func (r Point) Max(other Point) Point { panic("unimplemented") }

func (r Point) Map(f interface{}) Point { panic("unimplemented") }

func (r Point) Hypot() Abs { panic("unimplemented") }

func (r Point) Normalized() Point { panic("unimplemented") }

func (r Point) Rot90ccw() Point { panic("unimplemented") }

func (r Point) Transform(ts Transform) Point { panic("unimplemented") }

func (r Point) TransformInf(ts Transform) Point { panic("unimplemented") }

func (r Point) ToSize() Size { panic("unimplemented") }

func (r Point) IsFinite() bool { panic("unimplemented") }

func (r Point) GetRef(axis Axis) Abs { panic("unimplemented") }

func (r *Point) GetMut(axis Axis) Abs { panic("unimplemented") }

func (r Point) Neg() Point { panic("unimplemented") }

func (r Point) Add(other Point) Point { panic("unimplemented") }

func (r Point) Sub(other Point) Point { panic("unimplemented") }

func (r Point) Mul(other float64) Point { panic("unimplemented") }

func (r Point) Div(other float64) Point { panic("unimplemented") }

func (r *Point) AddAssign(other Point) {}

func (r *Point) SubAssign(other Point) {}

func (r *Point) MulAssign(other float64) {}

func (r *Point) DivAssign(other float64) {}
