package layout

import "math"

type Point struct {
	X Abs
	Y Abs
}

func (r Point) Zero() Point {
	return Point{X: Abs{}.Zero(), Y: Abs{}.Zero()}
}

func (r Point) New(x Abs, y Abs) Point {
	return Point{X: x, Y: y}
}

func (r Point) Splat(value Abs) Point {
	return Point{X: value, Y: value}
}

func (r Point) WithX(x Abs) Point {
	return Point{X: x, Y: Abs{}.Zero()}
}

func (r Point) WithY(y Abs) Point {
	return Point{X: Abs{}.Zero(), Y: y}
}

func (r Point) Min(other Point) Point {
	return Point{X: r.X.Min(other.X), Y: r.Y.Min(other.Y)}
}

func (r Point) Max(other Point) Point {
	return Point{X: r.X.Max(other.X), Y: r.Y.Max(other.Y)}
}

func (r Point) Map(f interface{}) Point {
	if fn, ok := f.(func(Abs) Abs); ok {
		return Point{X: fn(r.X), Y: fn(r.Y)}
	}
	return r
}

func (r Point) Hypot() Abs {
	x := r.X.ToRaw()
	y := r.Y.ToRaw()
	return Abs{}.Raw(math.Sqrt(x*x + y*y))
}

func (r Point) Normalized() Point {
	h := r.Hypot().ToRaw()
	return r.Div(h)
}

func (r Point) Rot90ccw() Point {
	return Point{X: r.Y, Y: r.X.Neg()}
}

func (r Point) Transform(ts Transform) Point {
	return Point{}.New(
		ts.Sx.Of(r.X).Add(ts.Kx.Of(r.Y)).Add(ts.Tx),
		ts.Ky.Of(r.X).Add(ts.Sy.Of(r.Y)).Add(ts.Ty),
	)
}

func (r Point) TransformInf(ts Transform) Point {
	return Point{}.New(
		Abs{}.Raw(ts.Sx.Get()*r.X.ToRaw()).Add(Abs{}.Raw(ts.Kx.Get()*r.Y.ToRaw())).Add(ts.Tx),
		Abs{}.Raw(ts.Ky.Get()*r.X.ToRaw()).Add(Abs{}.Raw(ts.Sy.Get()*r.Y.ToRaw())).Add(ts.Ty),
	)
}

func (r Point) ToSize() Size {
	return Size{X: r.X, Y: r.Y}
}

func (r Point) IsFinite() bool {
	return r.X.IsFinite() && r.Y.IsFinite()
}

func (r Point) IsZero() bool {
	return r.X.IsZero() && r.Y.IsZero()
}

func (r Point) GetRef(axis Axis) Abs {
	switch axis {
	case AxisX:
		return r.X
	case AxisY:
		return r.Y
	}
	return Abs{}
}

func (r *Point) GetMut(axis Axis) Abs {
	switch axis {
	case AxisX:
		return r.X
	case AxisY:
		return r.Y
	}
	return Abs{}
}

func (r Point) Neg() Point {
	return Point{X: r.X.Neg(), Y: r.Y.Neg()}
}

func (r Point) Add(other Point) Point {
	return Point{X: r.X.Add(other.X), Y: r.Y.Add(other.Y)}
}

func (r Point) Sub(other Point) Point {
	return Point{X: r.X.Sub(other.X), Y: r.Y.Sub(other.Y)}
}

func (r Point) Mul(other float64) Point {
	return Point{X: r.X.Mul(other), Y: r.Y.Mul(other)}
}

func (r Point) Div(other float64) Point {
	return Point{X: r.X.Div(other), Y: r.Y.Div(other)}
}

func (r *Point) AddAssign(other Point) {
	r.X.AddAssign(other.X)
	r.Y.AddAssign(other.Y)
}

func (r *Point) SubAssign(other Point) {
	r.X.SubAssign(other.X)
	r.Y.SubAssign(other.Y)
}

func (r *Point) MulAssign(other float64) {
	r.X.MulAssign(other)
	r.Y.MulAssign(other)
}

func (r *Point) DivAssign(other float64) {
	r.X.DivAssign(other)
	r.Y.DivAssign(other)
}
