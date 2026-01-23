package layout


type Length struct {
	Abs Abs
	Em Em
}

func (r Length) Zero() Length { panic("unimplemented") }

func (r Length) TryAbs() *Length { panic("unimplemented") }

func (r Length) TryDiv(other Length) *float64 { panic("unimplemented") }

func (r Length) At(fontSize Abs) Abs { panic("unimplemented") }

func (r Length) ToPt(span Span) (float64, error) { panic("unimplemented") }

func (r Length) ToMm(span Span) (float64, error) { panic("unimplemented") }

func (r Length) ToCm(span Span) (float64, error) { panic("unimplemented") }

func (r Length) ToInches(span Span) (float64, error) { panic("unimplemented") }

func (r Length) ToAbsolute(context Tracked) (Length, error) { panic("unimplemented") }

func (r Length) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Length) Scope() Scope { panic("unimplemented") }

func (r Length) Repr() string { panic("unimplemented") }

func (r Length) IsFinite() bool { panic("unimplemented") }

func (r Length) Neg() Output { panic("unimplemented") }

func (r Length) Add(rhs Length) Output { panic("unimplemented") }

func (r Length) Sub(other Length) Length { panic("unimplemented") }

func (r Length) Mul(rhs float64) Output { panic("unimplemented") }

func (r Length) Div(rhs float64) Output { panic("unimplemented") }

func (r *Length) AddAssign(other Length) {}

func (r *Length) SubAssign(other Length) {}

func (r *Length) MulAssign(other float64) {}

func (r *Length) DivAssign(other float64) {}
