package foundations

type Decimal struct {
	Field0 Decimal
}

type ToDecimal int

func (r Decimal) IsZero() bool { panic("unimplemented") }

func (r Decimal) IsNegative() bool { panic("unimplemented") }

func (r Decimal) IsInteger() bool { panic("unimplemented") }

func (r Decimal) Abs() Decimal { panic("unimplemented") }

func (r Decimal) Floor() Decimal { panic("unimplemented") }

func (r Decimal) Ceil() Decimal { panic("unimplemented") }

func (r Decimal) Trunc() Decimal { panic("unimplemented") }

func (r Decimal) Fract() Decimal { panic("unimplemented") }

func (r Decimal) Round(digits int32) *Decimal { panic("unimplemented") }

func (r Decimal) CheckedAdd(other Decimal) *Decimal { panic("unimplemented") }

func (r Decimal) CheckedSub(other Decimal) *Decimal { panic("unimplemented") }

func (r Decimal) CheckedMul(other Decimal) *Decimal { panic("unimplemented") }

func (r Decimal) CheckedDiv(other Decimal) *Decimal { panic("unimplemented") }

func (r Decimal) CheckedDivEuclid(other Decimal) *Decimal { panic("unimplemented") }

func (r Decimal) CheckedRemEuclid(other Decimal) *Decimal { panic("unimplemented") }

func (r Decimal) CheckedRem(other Decimal) *Decimal { panic("unimplemented") }

func (r Decimal) CheckedPowi(other int64) *Decimal { panic("unimplemented") }

func (r Decimal) Construct(engine Engine, value Spanned) SourceResult { panic("unimplemented") }

func (r Decimal) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Decimal) Scope() Scope { panic("unimplemented") }

func (r Decimal) FromStr(s string) (Decimal, error) { panic("unimplemented") }

func (r Decimal) Repr() string { panic("unimplemented") }

func (r Decimal) Neg() Decimal { panic("unimplemented") }
