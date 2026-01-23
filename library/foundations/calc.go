package foundations

import (
	"fmt"
	"math"
)

type ToAbs struct {
	Field0 Value
}

type Num interface{ isNum() }

type NumInt struct{ V int64 }
type NumFloat struct{ V float64 }

func (NumInt) isNum()   {}
func (NumFloat) isNum() {}

type DecNum interface{ isDecNum() }

type DecNumInt struct{ V int64 }
type DecNumFloat struct{ V float64 }
type DecNumDecimal struct{ V Decimal }

func (DecNumInt) isDecNum()     {}
func (DecNumFloat) isDecNum()   {}
func (DecNumDecimal) isDecNum() {}

type AngleLike interface{ isAngleLike() }

type AngleLikeInt struct{ V int64 }
type AngleLikeFloat struct{ V float64 }
type AngleLikeAngle struct{ V Angle }

func (AngleLikeInt) isAngleLike()   {}
func (AngleLikeFloat) isAngleLike() {}
func (AngleLikeAngle) isAngleLike() {}

type Abs struct{}
type Acos struct{}
type Asin struct{}
type Atan struct{}
type Atan2 struct{}
type Binom struct{}
type Ceil struct{}
type Clamp struct{}
type Cos struct{}
type Cosh struct{}
type DivEuclid struct{}
type Even struct{}
type Exp struct{}
type Fact struct{}
type Floor struct{}
type Fract struct{}
type Gcd struct{}
type Lcm struct{}
type Ln struct{}
type Log struct{}
type Max struct{}
type Min struct{}
type Norm struct{}
type Odd struct{}
type Perm struct{}
type Pow struct{}
type Quo struct{}
type Rem struct{}
type RemEuclid struct{}
type Root struct{}
type Round struct{}
type Sin struct{}
type Sinh struct{}
type Sqrt struct{}
type Tan struct{}
type Tanh struct{}
type Trunc struct{}

// Helper functions

func numFloat(n Num) float64 {
	switch v := n.(type) {
	case NumInt:
		return float64(v.V)
	case NumFloat:
		return v.V
	default:
		return 0
	}
}

func decNumIsZero(d DecNum) bool {
	switch v := d.(type) {
	case DecNumInt:
		return v.V == 0
	case DecNumFloat:
		return v.V == 0.0
	case DecNumDecimal:
		return v.V.IsZero()
	default:
		return false
	}
}

func decNumFloat(d DecNum) (float64, bool) {
	switch v := d.(type) {
	case DecNumInt:
		return float64(v.V), true
	case DecNumFloat:
		return v.V, true
	default:
		return 0, false
	}
}

func decNumDecimal(d DecNum) (Decimal, bool) {
	switch v := d.(type) {
	case DecNumInt:
		return DecimalFromInt64(v.V), true
	case DecNumDecimal:
		return v.V, true
	default:
		return Decimal{}, false
	}
}

func decNumApply2(a, b DecNum,
	intFn func(int64, int64) (DecNum, bool),
	floatFn func(float64, float64) (DecNum, bool),
	decimalFn func(Decimal, Decimal) (DecNum, bool),
) (DecNum, bool) {
	switch av := a.(type) {
	case DecNumInt:
		switch bv := b.(type) {
		case DecNumInt:
			return intFn(av.V, bv.V)
		case DecNumDecimal:
			return decimalFn(DecimalFromInt64(av.V), bv.V)
		case DecNumFloat:
			return floatFn(float64(av.V), bv.V)
		}
	case DecNumDecimal:
		switch bv := b.(type) {
		case DecNumInt:
			return decimalFn(av.V, DecimalFromInt64(bv.V))
		case DecNumDecimal:
			return decimalFn(av.V, bv.V)
		default:
			return nil, false
		}
	case DecNumFloat:
		switch bv := b.(type) {
		case DecNumInt:
			return floatFn(av.V, float64(bv.V))
		case DecNumFloat:
			return floatFn(av.V, bv.V)
		default:
			return nil, false
		}
	}
	return nil, false
}

func decNumApply3(a, b, c DecNum,
	intFn func(int64, int64, int64) int64,
	floatFn func(float64, float64, float64) float64,
	decimalFn func(Decimal, Decimal, Decimal) Decimal,
) (DecNum, bool) {
	// If all three are Int, use intFn
	ai, aIsInt := a.(DecNumInt)
	bi, bIsInt := b.(DecNumInt)
	ci, cIsInt := c.(DecNumInt)
	if aIsInt && bIsInt && cIsInt {
		return DecNumInt{V: intFn(ai.V, bi.V, ci.V)}, true
	}

	// If any is Decimal, convert all to Decimal (fails if any is Float)
	_, aIsDec := a.(DecNumDecimal)
	_, bIsDec := b.(DecNumDecimal)
	_, cIsDec := c.(DecNumDecimal)
	if aIsDec || bIsDec || cIsDec {
		ad, aOk := decNumDecimal(a)
		bd, bOk := decNumDecimal(b)
		cd, cOk := decNumDecimal(c)
		if !aOk || !bOk || !cOk {
			return nil, false
		}
		return DecNumDecimal{V: decimalFn(ad, bd, cd)}, true
	}

	// Otherwise use float (convert all to float)
	af, aOk := decNumFloat(a)
	bf, bOk := decNumFloat(b)
	cf, cOk := decNumFloat(c)
	if !aOk || !bOk || !cOk {
		return nil, false
	}
	return DecNumFloat{V: floatFn(af, bf, cf)}, true
}

func checkedMulU64(a, b uint64) (uint64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	result := a * b
	if result/a != b {
		return 0, false
	}
	return result, true
}

func checkedDivU64(a, b uint64) (uint64, bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

func checkedPowI64(base int64, exp uint32) (int64, bool) {
	if exp == 0 {
		return 1, true
	}
	result := int64(1)
	b := base
	e := exp
	for e > 0 {
		if e%2 == 1 {
			r, ok := checkedMulI64(result, b)
			if !ok {
				return 0, false
			}
			result = r
		}
		e /= 2
		if e > 0 {
			r, ok := checkedMulI64(b, b)
			if !ok {
				return 0, false
			}
			b = r
		}
	}
	return result, true
}

func checkedMulI64(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	result := a * b
	if result/a != b {
		return 0, false
	}
	return result, true
}

func checkedDivI64(a, b int64) (int64, bool) {
	if b == 0 || (a == math.MinInt64 && b == -1) {
		return 0, false
	}
	return a / b, true
}

func checkedRemI64(a, b int64) (int64, bool) {
	if b == 0 || (a == math.MinInt64 && b == -1) {
		return 0, false
	}
	return a % b, true
}

func checkedDivEuclidI64(a, b int64) (int64, bool) {
	if b == 0 || (a == math.MinInt64 && b == -1) {
		return 0, false
	}
	q := a / b
	r := a % b
	if r < 0 {
		if b > 0 {
			q--
		} else {
			q++
		}
	}
	return q, true
}

func checkedRemEuclidI64(a, b int64) (int64, bool) {
	if b == 0 || (a == math.MinInt64 && b == -1) {
		return 0, false
	}
	r := a % b
	if r < 0 {
		if b > 0 {
			r += b
		} else {
			r -= b
		}
	}
	return r, true
}

func convertFloatToInt(f float64) (int64, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) || f > float64(math.MaxInt64) || f < float64(math.MinInt64) {
		return 0, false
	}
	return int64(f), true
}

func isNormalFloat(f float64) bool {
	if f == 0 || math.IsInf(f, 0) || math.IsNaN(f) {
		return false
	}
	return math.Abs(f) >= 2.2250738585072014e-308
}

func saturateI16(v int64) int16 {
	if v > math.MaxInt16 {
		return math.MaxInt16
	}
	if v < math.MinInt16 {
		return math.MinInt16
	}
	return int16(v)
}

func saturateI32(v int64) int32 {
	if v > math.MaxInt32 {
		return math.MaxInt32
	}
	if v < math.MinInt32 {
		return math.MinInt32
	}
	return int32(v)
}

func roundWithPrecision(n float64, digits int16) float64 {
	if digits >= 0 {
		factor := math.Pow(10, float64(digits))
		return math.Round(n*factor) / factor
	}
	factor := math.Pow(10, float64(-digits))
	return math.Round(n/factor) * factor
}

func roundIntWithPrecision(n int64, digits int16) (int64, bool) {
	if digits >= 0 {
		return n, true
	}
	absDig := int(-digits)
	factor := int64(1)
	for i := 0; i < absDig; i++ {
		newFactor := factor * 10
		if newFactor/10 != factor {
			return 0, false
		}
		factor = newFactor
	}
	half := factor / 2
	if n >= 0 {
		return ((n + half) / factor) * factor, true
	}
	return -((-n + half) / factor) * factor, true
}

func factImpl(start, end uint64) (int64, bool) {
	if end+1 < start {
		return 0, true
	}
	realStart := start
	if realStart < 1 {
		realStart = 1
	}
	count := uint64(1)
	for i := realStart; i <= end; i++ {
		next, ok := checkedMulU64(count, i)
		if !ok {
			return 0, false
		}
		count = next
	}
	if count > uint64(math.MaxInt64) {
		return 0, false
	}
	return int64(count), true
}

func binomImpl(n, k uint64) (int64, bool) {
	if k > n {
		return 0, true
	}
	realK := k
	if n-k < realK {
		realK = n - k
	}
	if realK == 0 {
		return 1, true
	}
	result := uint64(1)
	for i := uint64(0); i < realK; i++ {
		next, ok := checkedMulU64(result, n-i)
		if !ok {
			return 0, false
		}
		div, ok := checkedDivU64(next, i+1)
		if !ok {
			return 0, false
		}
		result = div
	}
	if result > uint64(math.MaxInt64) {
		return 0, false
	}
	return int64(result), true
}

func calcTooLarge() error {
	return fmt.Errorf("the result is too large")
}

func calcCantApplyToDecimalAndFloat() error {
	return fmt.Errorf("cannot apply this operation to a decimal and a float")
}

// Module and function implementations

func NewModule() Module {
	scope := NewScope()
	scope.DefineFunc(Abs{})
	scope.DefineFunc(Pow{})
	scope.DefineFunc(Exp{})
	scope.DefineFunc(Sqrt{})
	scope.DefineFunc(Root{})
	scope.DefineFunc(Sin{})
	scope.DefineFunc(Cos{})
	scope.DefineFunc(Tan{})
	scope.DefineFunc(Asin{})
	scope.DefineFunc(Acos{})
	scope.DefineFunc(Atan{})
	scope.DefineFunc(Atan2{})
	scope.DefineFunc(Sinh{})
	scope.DefineFunc(Cosh{})
	scope.DefineFunc(Tanh{})
	scope.DefineFunc(Log{})
	scope.DefineFunc(Ln{})
	scope.DefineFunc(Fact{})
	scope.DefineFunc(Perm{})
	scope.DefineFunc(Binom{})
	scope.DefineFunc(Gcd{})
	scope.DefineFunc(Lcm{})
	scope.DefineFunc(Floor{})
	scope.DefineFunc(Ceil{})
	scope.DefineFunc(Trunc{})
	scope.DefineFunc(Fract{})
	scope.DefineFunc(Round{})
	scope.DefineFunc(Clamp{})
	scope.DefineFunc(Min{})
	scope.DefineFunc(Max{})
	scope.DefineFunc(Even{})
	scope.DefineFunc(Odd{})
	scope.DefineFunc(Rem{})
	scope.DefineFunc(DivEuclid{})
	scope.DefineFunc(RemEuclid{})
	scope.DefineFunc(Quo{})
	scope.DefineFunc(Norm{})
	scope.Define("inf", math.Inf(1))
	scope.Define("pi", math.Pi)
	scope.Define("tau", 2*math.Pi)
	scope.Define("e", math.E)
	return ModuleNew("calc", scope)
}

func NewAbs(value ToAbs) Value {
	return value.Field0
}

func NewPow(span Span, base DecNum, exponent Spanned) (DecNum, error) {
	expNum := exponent.V.(Num)
	expFloat := numFloat(expNum)

	// Check zero to the power of zero
	if expFloat == 0.0 && decNumIsZero(base) {
		return nil, fmt.Errorf("zero to the power of zero is undefined")
	}

	// Validate exponent
	switch ev := expNum.(type) {
	case NumInt:
		if ev.V > math.MaxInt32 || ev.V < math.MinInt32 {
			return nil, fmt.Errorf("exponent is too large")
		}
	case NumFloat:
		if !isNormalFloat(ev.V) && ev.V != 0.0 {
			return nil, fmt.Errorf("exponent may not be infinite, subnormal, or NaN")
		}
	}

	// Apply power operation
	switch bv := base.(type) {
	case DecNumInt:
		if ei, ok := expNum.(NumInt); ok && ei.V >= 0 {
			result, ok := checkedPowI64(bv.V, uint32(ei.V))
			if !ok {
				return nil, calcTooLarge()
			}
			return DecNumInt{V: result}, nil
		}
	case DecNumDecimal:
		if ei, ok := expNum.(NumInt); ok {
			result, ok := bv.V.CheckedPowi(ei.V)
			if !ok {
				return nil, calcTooLarge()
			}
			return DecNumDecimal{V: result}, nil
		}
	}

	// Float case
	af, ok := decNumFloat(base)
	if !ok {
		return nil, calcCantApplyToDecimalAndFloat()
	}

	var result float64
	if af == math.E {
		result = math.Exp(expFloat)
	} else if af == 2.0 {
		result = math.Exp2(expFloat)
	} else if ei, ok := expNum.(NumInt); ok {
		result = math.Pow(af, float64(ei.V))
	} else {
		result = math.Pow(af, expFloat)
	}

	if math.IsNaN(result) {
		return nil, fmt.Errorf("the result is not a real number")
	}

	return DecNumFloat{V: result}, nil
}

func NewExp(span Span, exponent Spanned) (float64, error) {
	expNum := exponent.V.(Num)

	switch ev := expNum.(type) {
	case NumInt:
		if ev.V > math.MaxInt32 || ev.V < math.MinInt32 {
			return 0, fmt.Errorf("exponent is too large")
		}
	case NumFloat:
		if !isNormalFloat(ev.V) && ev.V != 0.0 {
			return 0, fmt.Errorf("exponent may not be infinite, subnormal, or NaN")
		}
	}

	result := math.Exp(numFloat(expNum))
	if math.IsNaN(result) {
		return 0, fmt.Errorf("the result is not a real number")
	}

	return result, nil
}

func NewSqrt(value Spanned) (float64, error) {
	num := value.V.(Num)
	f := numFloat(num)
	if f < 0.0 {
		return 0, fmt.Errorf("cannot take square root of negative number")
	}
	return math.Sqrt(f), nil
}

func NewRoot(radicand float64, index Spanned) (float64, error) {
	idx := index.V.(int64)
	if idx == 0 {
		return 0, fmt.Errorf("cannot take the 0th root of a number")
	}
	if radicand < 0.0 {
		if idx%2 == 0 {
			return 0, fmt.Errorf("negative numbers do not have a real nth root when n is even")
		}
		return -math.Pow(-radicand, 1.0/float64(idx)), nil
	}
	return math.Pow(radicand, 1.0/float64(idx)), nil
}

func NewSin(angle AngleLike) float64 {
	switch v := angle.(type) {
	case AngleLikeAngle:
		return v.V.Sin()
	case AngleLikeInt:
		return math.Sin(float64(v.V))
	case AngleLikeFloat:
		return math.Sin(v.V)
	default:
		return 0
	}
}

func NewCos(angle AngleLike) float64 {
	switch v := angle.(type) {
	case AngleLikeAngle:
		return v.V.Cos()
	case AngleLikeInt:
		return math.Cos(float64(v.V))
	case AngleLikeFloat:
		return math.Cos(v.V)
	default:
		return 0
	}
}

func NewTan(angle AngleLike) float64 {
	switch v := angle.(type) {
	case AngleLikeAngle:
		return v.V.Tan()
	case AngleLikeInt:
		return math.Tan(float64(v.V))
	case AngleLikeFloat:
		return math.Tan(v.V)
	default:
		return 0
	}
}

func NewAsin(value Spanned) (Angle, error) {
	num := value.V.(Num)
	val := numFloat(num)
	if val < -1.0 || val > 1.0 {
		return Angle{}, fmt.Errorf("value must be between -1 and 1")
	}
	return AngleAsin(val), nil
}

func NewAcos(value Spanned) (Angle, error) {
	num := value.V.(Num)
	val := numFloat(num)
	if val < -1.0 || val > 1.0 {
		return Angle{}, fmt.Errorf("value must be between -1 and 1")
	}
	return AngleAcos(val), nil
}

func NewAtan(value Num) Angle {
	return AngleAtan(numFloat(value))
}

func NewAtan2(x Num, y Num) Angle {
	return AngleAtan2(numFloat(y), numFloat(x))
}

func NewSinh(value float64) float64 {
	return math.Sinh(value)
}

func NewCosh(value float64) float64 {
	return math.Cosh(value)
}

func NewTanh(value float64) float64 {
	return math.Tanh(value)
}

func NewLog(span Span, value Spanned, base Spanned) (float64, error) {
	num := value.V.(Num)
	number := numFloat(num)
	if number <= 0.0 {
		return 0, fmt.Errorf("value must be strictly positive")
	}

	baseVal := base.V.(float64)
	if !isNormalFloat(baseVal) {
		return 0, fmt.Errorf("base may not be zero, NaN, infinite, or subnormal")
	}

	var result float64
	if baseVal == math.E {
		result = math.Log(number)
	} else if baseVal == 2.0 {
		result = math.Log2(number)
	} else if baseVal == 10.0 {
		result = math.Log10(number)
	} else {
		result = math.Log(number) / math.Log(baseVal)
	}

	if math.IsInf(result, 0) || math.IsNaN(result) {
		return 0, fmt.Errorf("the result is not a real number")
	}

	return result, nil
}

func NewLn(span Span, value Spanned) (float64, error) {
	num := value.V.(Num)
	number := numFloat(num)
	if number <= 0.0 {
		return 0, fmt.Errorf("value must be strictly positive")
	}

	result := math.Log(number)
	if math.IsInf(result, 0) {
		return 0, fmt.Errorf("result close to -inf")
	}

	return result, nil
}

func NewFact(number uint64) (int64, error) {
	result, ok := factImpl(1, number)
	if !ok {
		return 0, calcTooLarge()
	}
	return result, nil
}

func NewPerm(base uint64, numbers uint64) (int64, error) {
	if base < numbers {
		return 0, nil
	}
	result, ok := factImpl(base-numbers+1, base)
	if !ok {
		return 0, calcTooLarge()
	}
	return result, nil
}

func NewBinom(n uint64, k uint64) (int64, error) {
	result, ok := binomImpl(n, k)
	if !ok {
		return 0, calcTooLarge()
	}
	return result, nil
}

func NewGcd(a int64, b int64) (int64, error) {
	x, y := a, b
	for y != 0 {
		rem, ok := checkedRemI64(x, y)
		if !ok {
			return 0, calcTooLarge()
		}
		x = y
		y = rem
	}
	if x < 0 {
		return -x, nil
	}
	return x, nil
}

func NewLcm(a int64, b int64) (int64, error) {
	if a == b {
		if a < 0 {
			return -a, nil
		}
		return a, nil
	}

	g, err := NewGcd(a, b)
	if err != nil {
		return 0, err
	}

	q, ok := checkedDivI64(a, g)
	if !ok {
		return 0, calcTooLarge()
	}

	result := q * b
	// Check for overflow
	if b != 0 && result/b != q {
		return 0, calcTooLarge()
	}

	if result < 0 {
		return -result, nil
	}
	return result, nil
}

func NewFloor(value DecNum) (int64, error) {
	switch v := value.(type) {
	case DecNumInt:
		return v.V, nil
	case DecNumFloat:
		floored := math.Floor(v.V)
		result, ok := convertFloatToInt(floored)
		if !ok {
			return 0, calcTooLarge()
		}
		return result, nil
	case DecNumDecimal:
		result, ok := v.V.Floor().Int64()
		if !ok {
			return 0, calcTooLarge()
		}
		return result, nil
	default:
		return 0, calcTooLarge()
	}
}

func NewCeil(value DecNum) (int64, error) {
	switch v := value.(type) {
	case DecNumInt:
		return v.V, nil
	case DecNumFloat:
		ceiled := math.Ceil(v.V)
		result, ok := convertFloatToInt(ceiled)
		if !ok {
			return 0, calcTooLarge()
		}
		return result, nil
	case DecNumDecimal:
		result, ok := v.V.Ceil().Int64()
		if !ok {
			return 0, calcTooLarge()
		}
		return result, nil
	default:
		return 0, calcTooLarge()
	}
}

func NewTrunc(value DecNum) (int64, error) {
	switch v := value.(type) {
	case DecNumInt:
		return v.V, nil
	case DecNumFloat:
		truncated := math.Trunc(v.V)
		result, ok := convertFloatToInt(truncated)
		if !ok {
			return 0, calcTooLarge()
		}
		return result, nil
	case DecNumDecimal:
		result, ok := v.V.Trunc().Int64()
		if !ok {
			return 0, calcTooLarge()
		}
		return result, nil
	default:
		return 0, calcTooLarge()
	}
}

func NewFract(value DecNum) DecNum {
	switch v := value.(type) {
	case DecNumInt:
		return DecNumInt{V: 0}
	case DecNumFloat:
		_, frac := math.Modf(v.V)
		return DecNumFloat{V: frac}
	case DecNumDecimal:
		return DecNumDecimal{V: v.V.Fract()}
	default:
		return DecNumInt{V: 0}
	}
}

func NewRound(value DecNum, digits int64) (DecNum, error) {
	switch v := value.(type) {
	case DecNumInt:
		result, ok := roundIntWithPrecision(v.V, saturateI16(digits))
		if !ok {
			return nil, calcTooLarge()
		}
		return DecNumInt{V: result}, nil
	case DecNumFloat:
		return DecNumFloat{V: roundWithPrecision(v.V, saturateI16(digits))}, nil
	case DecNumDecimal:
		result, ok := v.V.Round(saturateI32(digits))
		if !ok {
			return nil, calcTooLarge()
		}
		return DecNumDecimal{V: result}, nil
	default:
		return nil, calcTooLarge()
	}
}

func NewClamp(span Span, value DecNum, min DecNum, max Spanned) (DecNum, error) {
	maxVal := max.V.(DecNum)

	// Check that max >= min
	minGreaterThanMax, valid := decNumApply2(min, maxVal,
		func(a, b int64) (DecNum, bool) {
			if b < a {
				return nil, true // signal: max < min
			}
			return nil, false // signal: max >= min
		},
		func(a, b float64) (DecNum, bool) {
			if b < a {
				return nil, true
			}
			return nil, false
		},
		func(a, b Decimal) (DecNum, bool) {
			if b.LessThan(a) {
				return nil, true
			}
			return nil, false
		},
	)
	_ = minGreaterThanMax
	if valid {
		return nil, fmt.Errorf("max must be greater than or equal to min")
	}

	result, ok := decNumApply3(value, min, maxVal,
		func(v, lo, hi int64) int64 {
			if v < lo {
				return lo
			}
			if v > hi {
				return hi
			}
			return v
		},
		func(v, lo, hi float64) float64 {
			return math.Max(lo, math.Min(v, hi))
		},
		func(v, lo, hi Decimal) Decimal {
			return v.Clamp(lo, hi)
		},
	)
	if !ok {
		return nil, calcCantApplyToDecimalAndFloat()
	}
	return result, nil
}

func NewMin(span Span, values []Spanned) (Value, error) {
	return calcMinMax(span, values, -1)
}

func NewMax(span Span, values []Spanned) (Value, error) {
	return calcMinMax(span, values, 1)
}

func calcMinMax(span Span, values []Spanned, goal int) (Value, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("expected at least one value")
	}

	extremum := values[0].V.(Value)
	for _, sv := range values[1:] {
		v := sv.V.(Value)
		ordering, err := OpsCompare(v, extremum)
		if err != nil {
			return nil, err
		}
		if ordering == goal {
			extremum = v
		}
	}

	return extremum, nil
}

func NewEven(value int64) bool {
	return value%2 == 0
}

func NewOdd(value int64) bool {
	return value%2 != 0
}

func NewRem(span Span, dividend DecNum, divisor Spanned) (DecNum, error) {
	divisorVal := divisor.V.(DecNum)
	if decNumIsZero(divisorVal) {
		return nil, fmt.Errorf("divisor must not be zero")
	}

	result, ok := decNumApply2(dividend, divisorVal,
		func(a, b int64) (DecNum, bool) {
			r, ok := checkedRemI64(a, b)
			if !ok {
				r = 0
			}
			return DecNumInt{V: r}, true
		},
		func(a, b float64) (DecNum, bool) {
			return DecNumFloat{V: math.Mod(a, b)}, true
		},
		func(a, b Decimal) (DecNum, bool) {
			result, ok := a.CheckedRem(b)
			if !ok {
				return nil, false
			}
			return DecNumDecimal{V: result}, true
		},
	)
	if !ok {
		return nil, calcCantApplyToDecimalAndFloat()
	}
	if result == nil {
		return nil, fmt.Errorf("dividend too small compared to divisor")
	}
	return result, nil
}

func NewDivEuclid(span Span, dividend DecNum, divisor Spanned) (DecNum, error) {
	divisorVal := divisor.V.(DecNum)
	if decNumIsZero(divisorVal) {
		return nil, fmt.Errorf("divisor must not be zero")
	}

	result, ok := decNumApply2(dividend, divisorVal,
		func(a, b int64) (DecNum, bool) {
			r, ok := checkedDivEuclidI64(a, b)
			if !ok {
				return nil, false
			}
			return DecNumInt{V: r}, true
		},
		func(a, b float64) (DecNum, bool) {
			return DecNumFloat{V: divEuclidF64(a, b)}, true
		},
		func(a, b Decimal) (DecNum, bool) {
			result, ok := a.CheckedDivEuclid(b)
			if !ok {
				return nil, false
			}
			return DecNumDecimal{V: result}, true
		},
	)
	if !ok {
		return nil, calcCantApplyToDecimalAndFloat()
	}
	if result == nil {
		return nil, calcTooLarge()
	}
	return result, nil
}

func NewRemEuclid(span Span, dividend DecNum, divisor Spanned) (DecNum, error) {
	divisorVal := divisor.V.(DecNum)
	if decNumIsZero(divisorVal) {
		return nil, fmt.Errorf("divisor must not be zero")
	}

	result, ok := decNumApply2(dividend, divisorVal,
		func(a, b int64) (DecNum, bool) {
			r, ok := checkedRemEuclidI64(a, b)
			if !ok {
				r = 0
			}
			return DecNumInt{V: r}, true
		},
		func(a, b float64) (DecNum, bool) {
			return DecNumFloat{V: remEuclidF64(a, b)}, true
		},
		func(a, b Decimal) (DecNum, bool) {
			result, ok := a.CheckedRemEuclid(b)
			if !ok {
				return nil, false
			}
			return DecNumDecimal{V: result}, true
		},
	)
	if !ok {
		return nil, calcCantApplyToDecimalAndFloat()
	}
	if result == nil {
		return nil, fmt.Errorf("dividend too small compared to divisor")
	}
	return result, nil
}

func NewQuo(span Span, dividend DecNum, divisor Spanned) (int64, error) {
	divisorVal := divisor.V.(DecNum)
	if decNumIsZero(divisorVal) {
		return 0, fmt.Errorf("divisor must not be zero")
	}

	divided, ok := decNumApply2(dividend, divisorVal,
		func(a, b int64) (DecNum, bool) {
			q, ok := checkedDivI64(a, b)
			if !ok {
				return nil, false
			}
			// Round towards negative infinity if fraction is negative
			if (a < 0) != (b < 0) && a%b != 0 {
				q--
			}
			return DecNumInt{V: q}, true
		},
		func(a, b float64) (DecNum, bool) {
			return DecNumFloat{V: a / b}, true
		},
		func(a, b Decimal) (DecNum, bool) {
			result, ok := a.CheckedDiv(b)
			if !ok {
				return nil, false
			}
			return DecNumDecimal{V: result}, true
		},
	)
	if !ok {
		return 0, calcCantApplyToDecimalAndFloat()
	}
	if divided == nil {
		return 0, calcTooLarge()
	}

	return NewFloor(divided)
}

func NewNorm(p Spanned, values []float64) (float64, error) {
	pVal := p.V.(float64)
	if pVal <= 0.0 {
		return 0, fmt.Errorf("p must be greater than zero")
	}

	if len(values) == 0 {
		return 0.0, nil
	}

	if math.IsInf(pVal, 1) {
		// When p is infinity, the p-norm is the maximum of absolute values
		maxVal := 0.0
		for _, v := range values {
			abs := math.Abs(v)
			if abs > maxVal {
				maxVal = abs
			}
		}
		return maxVal, nil
	}

	sum := 0.0
	for _, v := range values {
		sum += math.Pow(math.Abs(v), pVal)
	}
	return math.Pow(sum, 1.0/pVal), nil
}

func divEuclidF64(a, b float64) float64 {
	q := math.Trunc(a / b)
	if math.Mod(a, b) < 0.0 {
		if b > 0 {
			return q - 1.0
		}
		return q + 1.0
	}
	return q
}

func remEuclidF64(a, b float64) float64 {
	r := math.Mod(a, b)
	if r < 0 {
		if b > 0 {
			r += b
		} else {
			r -= b
		}
	}
	return r
}

// Data methods - return NativeFuncData for each function type

func (r Abs) Data() NativeFuncData       { return NativeFuncData{} }
func (r Acos) Data() NativeFuncData      { return NativeFuncData{} }
func (r Asin) Data() NativeFuncData      { return NativeFuncData{} }
func (r Atan) Data() NativeFuncData      { return NativeFuncData{} }
func (r Atan2) Data() NativeFuncData     { return NativeFuncData{} }
func (r Binom) Data() NativeFuncData     { return NativeFuncData{} }
func (r Ceil) Data() NativeFuncData      { return NativeFuncData{} }
func (r Clamp) Data() NativeFuncData     { return NativeFuncData{} }
func (r Cos) Data() NativeFuncData       { return NativeFuncData{} }
func (r Cosh) Data() NativeFuncData      { return NativeFuncData{} }
func (r DivEuclid) Data() NativeFuncData { return NativeFuncData{} }
func (r Even) Data() NativeFuncData      { return NativeFuncData{} }
func (r Exp) Data() NativeFuncData       { return NativeFuncData{} }
func (r Fact) Data() NativeFuncData      { return NativeFuncData{} }
func (r Floor) Data() NativeFuncData     { return NativeFuncData{} }
func (r Fract) Data() NativeFuncData     { return NativeFuncData{} }
func (r Gcd) Data() NativeFuncData       { return NativeFuncData{} }
func (r Lcm) Data() NativeFuncData       { return NativeFuncData{} }
func (r Ln) Data() NativeFuncData        { return NativeFuncData{} }
func (r Log) Data() NativeFuncData       { return NativeFuncData{} }
func (r Max) Data() NativeFuncData       { return NativeFuncData{} }
func (r Min) Data() NativeFuncData       { return NativeFuncData{} }
func (r Norm) Data() NativeFuncData      { return NativeFuncData{} }
func (r Odd) Data() NativeFuncData       { return NativeFuncData{} }
func (r Perm) Data() NativeFuncData      { return NativeFuncData{} }
func (r Pow) Data() NativeFuncData       { return NativeFuncData{} }
func (r Quo) Data() NativeFuncData       { return NativeFuncData{} }
func (r Rem) Data() NativeFuncData       { return NativeFuncData{} }
func (r RemEuclid) Data() NativeFuncData { return NativeFuncData{} }
func (r Root) Data() NativeFuncData      { return NativeFuncData{} }
func (r Round) Data() NativeFuncData     { return NativeFuncData{} }
func (r Sin) Data() NativeFuncData       { return NativeFuncData{} }
func (r Sinh) Data() NativeFuncData      { return NativeFuncData{} }
func (r Sqrt) Data() NativeFuncData      { return NativeFuncData{} }
func (r Tan) Data() NativeFuncData       { return NativeFuncData{} }
func (r Tanh) Data() NativeFuncData      { return NativeFuncData{} }
func (r Trunc) Data() NativeFuncData     { return NativeFuncData{} }
