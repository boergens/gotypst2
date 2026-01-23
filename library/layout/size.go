package layout

type Size struct {
	X Abs
	Y Abs
}

func (r Size) Zero() Size {
	return Size{X: Abs{}.Zero(), Y: Abs{}.Zero()}
}

func (r Size) Fits(other Size) bool {
	return r.X.Fits(other.X) && r.Y.Fits(other.Y)
}

func (r Size) ToPoint() Point {
	return Point{X: r.X, Y: r.Y}
}

func (r Size) AspectRatio() Ratio {
	return Ratio{}.New(r.X.ToRaw() / r.Y.ToRaw())
}

func (r Size) IsFinite() bool {
	return r.X.IsFinite() && r.Y.IsFinite()
}

func (r Size) Neg() Size {
	return Size{X: r.X.Neg(), Y: r.Y.Neg()}
}

func (r Size) Add(other Size) Size {
	return Size{X: r.X.Add(other.X), Y: r.Y.Add(other.Y)}
}

func (r Size) Sub(other Size) Size {
	return Size{X: r.X.Sub(other.X), Y: r.Y.Sub(other.Y)}
}

func (r Size) Mul(other float64) Size {
	return Size{X: r.X.Mul(other), Y: r.Y.Mul(other)}
}

func (r Size) Div(other float64) Size {
	return Size{X: r.X.Div(other), Y: r.Y.Div(other)}
}

func (r *Size) SubAssign(other Size) {
	r.X.SubAssign(other.X)
	r.Y.SubAssign(other.Y)
}

func (r *Size) AddAssign(other Size) {
	r.X.AddAssign(other.X)
	r.Y.AddAssign(other.Y)
}

func (r *Size) MulAssign(other float64) {
	r.X.MulAssign(other)
	r.Y.MulAssign(other)
}

func (r *Size) DivAssign(other float64) {
	r.X.DivAssign(other)
	r.Y.DivAssign(other)
}
