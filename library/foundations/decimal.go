package foundations

import "fmt"

type Decimal struct {
	Field0 Decimal
}

type ToDecimal interface{ isToDecimal() }

type ToDecimalDecimal struct{ V Decimal }
type ToDecimalStr struct{ V string }
type ToDecimalInt struct{ V int64 }
type ToDecimalFloat struct{ V float64 }

func (ToDecimalDecimal) isToDecimal() {}
func (ToDecimalStr) isToDecimal()     {}
func (ToDecimalInt) isToDecimal()     {}
func (ToDecimalFloat) isToDecimal()   {}

func (r Decimal) IsZero() bool {
	return r.Field0.IsZero()
}

func (r Decimal) IsNegative() bool {
	return r.Field0.IsNegative()
}

func (r Decimal) IsInteger() bool {
	return r.Field0.IsInteger()
}

func (r Decimal) Abs() Decimal {
	result := r
	if r.IsNegative() {
		result = r.Neg()
	}
	return result
}

func (r Decimal) Floor() Decimal {
	return r.Field0.Floor()
}

func (r Decimal) Ceil() Decimal {
	return r.Field0.Ceil()
}

func (r Decimal) Trunc() Decimal {
	return r.Field0.Trunc()
}

func (r Decimal) Fract() Decimal {
	return r.Field0.Fract()
}

func (r Decimal) Round(digits int32) *Decimal {
	result := r.Field0.Round(digits)
	return result
}

func (r Decimal) CheckedAdd(other Decimal) *Decimal {
	result := r.Field0.CheckedAdd(other)
	return result
}

func (r Decimal) CheckedSub(other Decimal) *Decimal {
	result := r.Field0.CheckedSub(other)
	return result
}

func (r Decimal) CheckedMul(other Decimal) *Decimal {
	result := r.Field0.CheckedMul(other)
	return result
}

func (r Decimal) CheckedDiv(other Decimal) *Decimal {
	if other.IsZero() {
		return nil
	}
	result := r.Field0.CheckedDiv(other)
	return result
}

func (r Decimal) CheckedDivEuclid(other Decimal) *Decimal {
	if other.IsZero() {
		return nil
	}
	q := r.Field0.CheckedDiv(other)
	if q == nil {
		return nil
	}
	truncQ := q.Trunc()

	rem := r.CheckedRem(other)
	if rem != nil && rem.IsNegative() {
		if !other.IsNegative() {
			one := Decimal{}
			result := truncQ.CheckedSub(one)
			return result
		}
		one := Decimal{}
		result := truncQ.CheckedAdd(one)
		return result
	}
	return &truncQ
}

func (r Decimal) CheckedRemEuclid(other Decimal) *Decimal {
	rem := r.CheckedRem(other)
	if rem == nil {
		return nil
	}
	if rem.IsNegative() {
		abs := other.Abs()
		result := rem.CheckedAdd(abs)
		return result
	}
	return rem
}

func (r Decimal) CheckedRem(other Decimal) *Decimal {
	if other.IsZero() {
		return nil
	}
	result := r.Field0.CheckedRem(other)
	return result
}

func (r Decimal) CheckedPowi(other int64) *Decimal {
	result := r.Field0.CheckedPowi(other)
	return result
}

func (r Decimal) Construct(engine Engine, value Spanned) (Decimal, error) {
	switch v := value.V.(type) {
	case ToDecimalStr:
		d, err := Decimal{}.FromStr(v.V)
		if err != nil {
			return Decimal{}, err
		}
		return d, nil
	case ToDecimalInt:
		return DecimalFromInt(v.V), nil
	case ToDecimalFloat:
		d, err := DecimalTryFromFloat(v.V)
		if err != nil {
			return Decimal{}, err
		}
		return d, nil
	case ToDecimalDecimal:
		return v.V, nil
	default:
		return Decimal{}, fmt.Errorf("cannot convert to decimal")
	}
}

func (r Decimal) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r Decimal) Scope() Scope {
	return Scope{}
}

func (r Decimal) FromStr(s string) (Decimal, error) {
	return Decimal{}, fmt.Errorf("not yet implemented: decimal parsing for %q", s)
}

func (r Decimal) Repr() string {
	return fmt.Sprintf("decimal(\"%v\")", r.Field0)
}

func (r Decimal) Neg() Decimal {
	return r.Field0.Neg()
}

func DecimalFromInt(v int64) Decimal {
	return Decimal{}
}

func DecimalTryFromFloat(v float64) (Decimal, error) {
	return Decimal{}, fmt.Errorf("not yet implemented: decimal from float")
}
