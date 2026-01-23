package foundations

import (
	"fmt"
	"math/big"
	"strings"
)

// Decimal is a fixed-point decimal number with up to 28-29 significant digits.
// It mirrors rust_decimal::Decimal with a 96-bit unsigned mantissa and a scale.
type Decimal struct {
	lo, mid, hi uint32
	scale       uint8 // 0-28
	neg         bool
}

// decimalMaxScale is the maximum scale (number of decimal places).
const decimalMaxScale = 28

// decimalMax96 is 2^96 - 1 (the maximum 96-bit mantissa value).
var decimalMax96 = func() *big.Int {
	v := new(big.Int).Lsh(big.NewInt(1), 96)
	v.Sub(v, big.NewInt(1))
	return v
}()

type ToDecimal int

// mantissa returns the 96-bit mantissa as a big.Int.
func (d Decimal) mantissa() *big.Int {
	v := new(big.Int)
	v.SetUint64(uint64(d.hi))
	v.Lsh(v, 32)
	v.Or(v, new(big.Int).SetUint64(uint64(d.mid)))
	v.Lsh(v, 32)
	v.Or(v, new(big.Int).SetUint64(uint64(d.lo)))
	return v
}

// bigValue returns the signed unscaled integer as a big.Int.
func (d Decimal) bigValue() *big.Int {
	v := d.mantissa()
	if d.neg {
		v.Neg(v)
	}
	return v
}

// pow10 returns 10^n as a big.Int.
func pow10(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// fromBigIntAndScale creates a Decimal from a (possibly negative) big.Int and a scale.
// Returns nil if the mantissa doesn't fit in 96 bits.
func fromBigIntAndScale(v *big.Int, scale uint8) *Decimal {
	neg := v.Sign() < 0
	abs := new(big.Int).Abs(v)
	if abs.Cmp(decimalMax96) > 0 {
		return nil
	}
	var lo, mid, hi uint32
	mask32 := new(big.Int).SetUint64(0xFFFFFFFF)
	tmp := new(big.Int)
	lo = uint32(tmp.And(abs, mask32).Uint64())
	abs.Rsh(abs, 32)
	mid = uint32(tmp.And(abs, mask32).Uint64())
	abs.Rsh(abs, 32)
	hi = uint32(abs.Uint64())
	return &Decimal{lo: lo, mid: mid, hi: hi, scale: scale, neg: neg}
}

func (r Decimal) IsZero() bool {
	return r.lo == 0 && r.mid == 0 && r.hi == 0
}

func (r Decimal) IsNegative() bool {
	return r.neg && !r.IsZero()
}

func (r Decimal) IsInteger() bool {
	if r.scale == 0 {
		return true
	}
	// Check if fractional part is zero by dividing mantissa by 10^scale
	m := r.mantissa()
	p := pow10(int(r.scale))
	rem := new(big.Int).Mod(m, p)
	return rem.Sign() == 0
}

func (r Decimal) Abs() Decimal {
	result := r
	result.neg = false
	return result
}

func (r Decimal) Floor() Decimal {
	if r.scale == 0 {
		return r
	}
	m := r.bigValue()
	p := pow10(int(r.scale))
	// Floor division: for positive, truncate; for negative, round away from zero if remainder != 0
	q := new(big.Int)
	rem := new(big.Int)
	q.DivMod(m, p, rem)
	// big.Int.DivMod uses truncated division for negative numbers,
	// but floor requires rounding toward -inf.
	if rem.Sign() < 0 {
		q.Sub(q, big.NewInt(1))
	}
	// Reconstruct at scale 0, then set scale back for consistency
	result := fromBigIntAndScale(new(big.Int).Mul(q, p), r.scale)
	if result == nil {
		return r // overflow, shouldn't happen for floor
	}
	return *result
}

func (r Decimal) Ceil() Decimal {
	if r.scale == 0 {
		return r
	}
	m := r.bigValue()
	p := pow10(int(r.scale))
	q := new(big.Int)
	rem := new(big.Int)
	q.DivMod(m, p, rem)
	// Ceil: round toward +inf
	if rem.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	result := fromBigIntAndScale(new(big.Int).Mul(q, p), r.scale)
	if result == nil {
		return r
	}
	return *result
}

func (r Decimal) Trunc() Decimal {
	if r.scale == 0 {
		return r
	}
	m := r.mantissa()
	p := pow10(int(r.scale))
	q := new(big.Int).Div(m, p) // truncated (unsigned) division
	result := fromBigIntAndScale(q, 0)
	if result == nil {
		return r
	}
	result.neg = r.neg
	return *result
}

func (r Decimal) Fract() Decimal {
	if r.scale == 0 {
		return Decimal{} // zero
	}
	m := r.mantissa()
	p := pow10(int(r.scale))
	rem := new(big.Int).Mod(m, p) // unsigned remainder
	result := fromBigIntAndScale(rem, r.scale)
	if result == nil {
		return Decimal{}
	}
	result.neg = r.neg
	return *result
}

func (r Decimal) Round(digits int32) *Decimal {
	if digits >= 0 {
		return r.roundPositive(uint32(digits))
	}
	return r.roundNegative(-digits)
}

func (r Decimal) roundPositive(digits uint32) *Decimal {
	if uint32(r.scale) <= digits {
		return &r
	}
	// Need to reduce scale to digits
	m := r.bigValue()
	reduce := int(r.scale) - int(digits)
	p := pow10(reduce)
	q, rem := new(big.Int).DivMod(m, p, new(big.Int))
	// Midpoint away from zero rounding
	half := new(big.Int).Div(p, big.NewInt(2))
	absRem := new(big.Int).Abs(rem)
	if absRem.Cmp(half) >= 0 {
		if m.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	result := fromBigIntAndScale(q, uint8(digits))
	return result
}

func (r Decimal) roundNegative(digits int32) *Decimal {
	// Round to integer digits: e.g., -1 rounds to tens, -2 to hundreds
	// Work with the full unscaled value; effective shift = scale + digits
	m := r.bigValue()
	totalShift := int(r.scale) + int(digits)
	if totalShift <= 0 {
		// Shifting more than possible digits, result is zero (with sign preserved)
		zero := Decimal{neg: r.neg}
		return &zero
	}
	p := pow10(totalShift)
	q, rem := new(big.Int).DivMod(m, p, new(big.Int))
	// Midpoint away from zero
	half := new(big.Int).Div(p, big.NewInt(2))
	absRem := new(big.Int).Abs(rem)
	if absRem.Cmp(half) >= 0 {
		if m.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	// Multiply back
	result := new(big.Int).Mul(q, p)
	d := fromBigIntAndScale(result, r.scale)
	return d // may be nil on overflow
}

// normalizeScales adjusts two decimals to have the same scale.
func normalizeScales(a, b Decimal) (av, bv *big.Int, scale uint8) {
	av = a.bigValue()
	bv = b.bigValue()
	if a.scale == b.scale {
		return av, bv, a.scale
	}
	if a.scale > b.scale {
		diff := int(a.scale - b.scale)
		bv.Mul(bv, pow10(diff))
		return av, bv, a.scale
	}
	diff := int(b.scale - a.scale)
	av.Mul(av, pow10(diff))
	return av, bv, b.scale
}

func (r Decimal) CheckedAdd(other Decimal) *Decimal {
	av, bv, scale := normalizeScales(r, other)
	result := new(big.Int).Add(av, bv)
	return fromBigIntAndScale(result, scale)
}

func (r Decimal) CheckedSub(other Decimal) *Decimal {
	av, bv, scale := normalizeScales(r, other)
	result := new(big.Int).Sub(av, bv)
	return fromBigIntAndScale(result, scale)
}

func (r Decimal) CheckedMul(other Decimal) *Decimal {
	av := r.bigValue()
	bv := other.bigValue()
	result := new(big.Int).Mul(av, bv)
	newScale := int(r.scale) + int(other.scale)
	// If scale exceeds max, reduce it
	if newScale > decimalMaxScale {
		reduce := newScale - decimalMaxScale
		p := pow10(reduce)
		result.Div(result, p) // truncate excess digits
		newScale = decimalMaxScale
	}
	return fromBigIntAndScale(result, uint8(newScale))
}

func (r Decimal) CheckedDiv(other Decimal) *Decimal {
	if other.IsZero() {
		return nil
	}
	av := r.bigValue()
	bv := other.bigValue()
	// To preserve precision, multiply numerator by 10^(maxScale) before dividing
	targetScale := decimalMaxScale
	shifted := new(big.Int).Mul(av, pow10(targetScale))
	result := new(big.Int).Div(shifted, bv)
	newScale := int(r.scale) - int(other.scale) + targetScale
	// Adjust if scale is negative (shouldn't happen with our targetScale choice)
	for newScale < 0 {
		result.Mul(result, big.NewInt(10))
		newScale++
	}
	for newScale > decimalMaxScale {
		result.Div(result, big.NewInt(10))
		newScale--
	}
	return fromBigIntAndScale(result, uint8(newScale))
}

func (r Decimal) CheckedDivEuclid(other Decimal) *Decimal {
	if other.IsZero() {
		return nil
	}
	av, bv, _ := normalizeScales(r, other)
	// Euclidean division: q = trunc(a/b), adjusted if remainder is negative
	q := new(big.Int).Quo(av, bv)
	rem := new(big.Int).Rem(av, bv)
	if rem.Sign() < 0 {
		if bv.Sign() > 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return fromBigIntAndScale(q, 0)
}

func (r Decimal) CheckedRemEuclid(other Decimal) *Decimal {
	if other.IsZero() {
		return nil
	}
	av, bv, scale := normalizeScales(r, other)
	rem := new(big.Int).Rem(av, bv)
	if rem.Sign() < 0 {
		absB := new(big.Int).Abs(bv)
		rem.Add(rem, absB)
	}
	return fromBigIntAndScale(rem, scale)
}

func (r Decimal) CheckedRem(other Decimal) *Decimal {
	if other.IsZero() {
		return nil
	}
	av, bv, scale := normalizeScales(r, other)
	rem := new(big.Int).Rem(av, bv)
	return fromBigIntAndScale(rem, scale)
}

func (r Decimal) CheckedPowi(other int64) *Decimal {
	if other == 0 {
		one := Decimal{lo: 1}
		return &one
	}
	if other == 1 {
		return &r
	}
	if r.IsZero() {
		if other < 0 {
			return nil // division by zero
		}
		zero := Decimal{}
		return &zero
	}
	if other < 0 {
		// r^(-n) = 1/r^n
		pos := r.CheckedPowi(-other)
		if pos == nil {
			return nil
		}
		one := Decimal{lo: 1}
		return one.CheckedDiv(*pos)
	}
	// Positive exponent: repeated squaring
	base := r
	exp := other
	result := Decimal{lo: 1} // 1
	for exp > 0 {
		if exp%2 == 1 {
			next := result.CheckedMul(base)
			if next == nil {
				return nil
			}
			result = *next
		}
		exp /= 2
		if exp > 0 {
			next := base.CheckedMul(base)
			if next == nil {
				return nil
			}
			base = *next
		}
	}
	return &result
}

// Blocked: depends on Engine, Spanned, SourceResult types from other packages.
func (r Decimal) Construct(engine Engine, value Spanned) SourceResult { panic("unimplemented") }

// Blocked: NativeFuncData constructor requires macro-generated function registration.
func (r Decimal) Constructor() *NativeFuncData { panic("unimplemented") }

// Blocked: Scope requires macro-generated scope registration.
func (r Decimal) Scope() Scope { panic("unimplemented") }

func (r Decimal) FromStr(s string) (Decimal, error) {
	s = strings.TrimSpace(s)
	if len(s) == 0 {
		return Decimal{}, fmt.Errorf("invalid decimal: empty string")
	}
	neg := false
	if s[0] == '-' {
		neg = true
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}
	// Split on decimal point
	parts := strings.SplitN(s, ".", 2)
	intPart := parts[0]
	fracPart := ""
	if len(parts) == 2 {
		fracPart = parts[1]
	}
	// Combine into one integer string
	combined := intPart + fracPart
	// Remove leading zeros but keep at least one digit
	combined = strings.TrimLeft(combined, "0")
	if combined == "" {
		combined = "0"
	}
	scale := uint8(len(fracPart))
	if scale > decimalMaxScale {
		return Decimal{}, fmt.Errorf("invalid decimal: too many fractional digits")
	}
	// Parse the combined integer
	v, ok := new(big.Int).SetString(combined, 10)
	if !ok {
		return Decimal{}, fmt.Errorf("invalid decimal: %s", s)
	}
	if v.Cmp(decimalMax96) > 0 {
		return Decimal{}, fmt.Errorf("invalid decimal: value too large")
	}
	result := fromBigIntAndScale(v, scale)
	if result == nil {
		return Decimal{}, fmt.Errorf("invalid decimal: value too large")
	}
	result.neg = neg && !result.IsZero()
	return *result, nil
}

func (r Decimal) Repr() string {
	return fmt.Sprintf("decimal(\"%s\")", r.String())
}

// String returns the decimal formatted as a string with the appropriate scale.
func (r Decimal) String() string {
	m := r.mantissa()
	s := m.String()
	if r.scale == 0 {
		if r.neg {
			return "\u2212" + s
		}
		return s
	}
	// Pad with leading zeros if necessary
	for len(s) <= int(r.scale) {
		s = "0" + s
	}
	intPart := s[:len(s)-int(r.scale)]
	fracPart := s[len(s)-int(r.scale):]
	result := intPart + "." + fracPart
	if r.neg {
		return "\u2212" + result
	}
	return result
}

func (r Decimal) Neg() Decimal {
	result := r
	result.neg = !r.neg
	if result.IsZero() {
		result.neg = false
	}
	return result
}
