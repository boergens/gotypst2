package foundations

type Duration struct {
	Field0 Duration
}

func (r Duration) IsZero() bool { panic("unimplemented") }

func (r Duration) Decompose() [5]int64 { panic("unimplemented") }

func (r Duration) Construct(seconds int64, minutes int64, hours int64, days int64, weeks int64) Duration {
	panic("unimplemented")
}

func (r Duration) Seconds() float64 { panic("unimplemented") }

func (r Duration) Minutes() float64 { panic("unimplemented") }

func (r Duration) Hours() float64 { panic("unimplemented") }

func (r Duration) Days() float64 { panic("unimplemented") }

func (r Duration) Weeks() float64 { panic("unimplemented") }

func (r Duration) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Duration) Scope() Scope { panic("unimplemented") }

func (r Duration) Repr() string { panic("unimplemented") }

func (r Duration) Add(rhs Duration) Output { panic("unimplemented") }

func (r Duration) Sub(rhs Duration) Output { panic("unimplemented") }

func (r Duration) Neg() Output { panic("unimplemented") }

func (r Duration) Mul(rhs float64) Output { panic("unimplemented") }

func (r Duration) Div(rhs float64) Output { panic("unimplemented") }
