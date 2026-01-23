package layout


type Size int

func (r Size) Zero() Size { panic("unimplemented") }

func (r Size) Fits(other Size) bool { panic("unimplemented") }

func (r Size) ToPoint() Point { panic("unimplemented") }

func (r Size) AspectRatio() Ratio { panic("unimplemented") }

func (r Size) IsFinite() bool { panic("unimplemented") }

func (r Size) Neg() Size { panic("unimplemented") }

func (r Size) Add(other Size) Size { panic("unimplemented") }

func (r Size) Sub(other Size) Size { panic("unimplemented") }

func (r Size) Mul(other float64) Size { panic("unimplemented") }

func (r Size) Div(other float64) Size { panic("unimplemented") }

func (r *Size) SubAssign(other Size) {}

func (r *Size) AddAssign(other Size) {}

func (r *Size) MulAssign(other float64) {}

func (r *Size) DivAssign(other float64) {}
