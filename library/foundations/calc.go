package foundations


type ToAbs struct {
	Field0 Value
}

type Num interface { isNum() }

type NumInt struct { V int64 }
type NumFloat struct { V float64 }

func (NumInt) isNum() {}
func (NumFloat) isNum() {}

type DecNum interface { isDecNum() }

type DecNumInt struct { V int64 }
type DecNumFloat struct { V float64 }
type DecNumDecimal struct { V Decimal }

func (DecNumInt) isDecNum() {}
func (DecNumFloat) isDecNum() {}
func (DecNumDecimal) isDecNum() {}

type AngleLike interface { isAngleLike() }

type AngleLikeInt struct { V int64 }
type AngleLikeFloat struct { V float64 }
type AngleLikeAngle struct { V Angle }

func (AngleLikeInt) isAngleLike() {}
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

func NewModule() Module { panic("unimplemented") }

func NewAbs(value ToAbs) Value { panic("unimplemented") }

func NewPow(span Span, base DecNum, exponent Spanned) (DecNum, error) { panic("unimplemented") }

func NewExp(span Span, exponent Spanned) (float64, error) { panic("unimplemented") }

func NewSqrt(value Spanned) (float64, error) { panic("unimplemented") }

func NewRoot(radicand float64, index Spanned) (float64, error) { panic("unimplemented") }

func NewSin(angle AngleLike) float64 { panic("unimplemented") }

func NewCos(angle AngleLike) float64 { panic("unimplemented") }

func NewTan(angle AngleLike) float64 { panic("unimplemented") }

func NewAsin(value Spanned) (Angle, error) { panic("unimplemented") }

func NewAcos(value Spanned) (Angle, error) { panic("unimplemented") }

func NewAtan(value Num) Angle { panic("unimplemented") }

func NewAtan2(x Num, y Num) Angle { panic("unimplemented") }

func NewSinh(value float64) float64 { panic("unimplemented") }

func NewCosh(value float64) float64 { panic("unimplemented") }

func NewTanh(value float64) float64 { panic("unimplemented") }

func NewLog(span Span, value Spanned, base Spanned) (float64, error) { panic("unimplemented") }

func NewLn(span Span, value Spanned) (float64, error) { panic("unimplemented") }

func NewFact(number uint64) (int64, error) { panic("unimplemented") }

func NewPerm(base uint64, numbers uint64) (int64, error) { panic("unimplemented") }

func NewBinom(n uint64, k uint64) (int64, error) { panic("unimplemented") }

func NewGcd(a int64, b int64) (int64, error) { panic("unimplemented") }

func NewLcm(a int64, b int64) (int64, error) { panic("unimplemented") }

func NewFloor(value DecNum) (int64, error) { panic("unimplemented") }

func NewCeil(value DecNum) (int64, error) { panic("unimplemented") }

func NewTrunc(value DecNum) (int64, error) { panic("unimplemented") }

func NewFract(value DecNum) DecNum { panic("unimplemented") }

func NewRound(value DecNum, digits int64) (DecNum, error) { panic("unimplemented") }

func NewClamp(span Span, value DecNum, min DecNum, max Spanned) (DecNum, error) { panic("unimplemented") }

func NewMin(span Span, values []Spanned) (Value, error) { panic("unimplemented") }

func NewMax(span Span, values []Spanned) (Value, error) { panic("unimplemented") }

func NewEven(value int64) bool { panic("unimplemented") }

func NewOdd(value int64) bool { panic("unimplemented") }

func NewRem(span Span, dividend DecNum, divisor Spanned) (DecNum, error) { panic("unimplemented") }

func NewDivEuclid(span Span, dividend DecNum, divisor Spanned) (DecNum, error) { panic("unimplemented") }

func NewRemEuclid(span Span, dividend DecNum, divisor Spanned) (DecNum, error) { panic("unimplemented") }

func NewQuo(span Span, dividend DecNum, divisor Spanned) (int64, error) { panic("unimplemented") }

func NewNorm(p Spanned, values []float64) (float64, error) { panic("unimplemented") }

func (r Abs) Data() NativeFuncData { panic("unimplemented") }

func (r Acos) Data() NativeFuncData { panic("unimplemented") }

func (r Asin) Data() NativeFuncData { panic("unimplemented") }

func (r Atan) Data() NativeFuncData { panic("unimplemented") }

func (r Atan2) Data() NativeFuncData { panic("unimplemented") }

func (r Binom) Data() NativeFuncData { panic("unimplemented") }

func (r Ceil) Data() NativeFuncData { panic("unimplemented") }

func (r Clamp) Data() NativeFuncData { panic("unimplemented") }

func (r Cos) Data() NativeFuncData { panic("unimplemented") }

func (r Cosh) Data() NativeFuncData { panic("unimplemented") }

func (r DivEuclid) Data() NativeFuncData { panic("unimplemented") }

func (r Even) Data() NativeFuncData { panic("unimplemented") }

func (r Exp) Data() NativeFuncData { panic("unimplemented") }

func (r Fact) Data() NativeFuncData { panic("unimplemented") }

func (r Floor) Data() NativeFuncData { panic("unimplemented") }

func (r Fract) Data() NativeFuncData { panic("unimplemented") }

func (r Gcd) Data() NativeFuncData { panic("unimplemented") }

func (r Lcm) Data() NativeFuncData { panic("unimplemented") }

func (r Ln) Data() NativeFuncData { panic("unimplemented") }

func (r Log) Data() NativeFuncData { panic("unimplemented") }

func (r Max) Data() NativeFuncData { panic("unimplemented") }

func (r Min) Data() NativeFuncData { panic("unimplemented") }

func (r Norm) Data() NativeFuncData { panic("unimplemented") }

func (r Odd) Data() NativeFuncData { panic("unimplemented") }

func (r Perm) Data() NativeFuncData { panic("unimplemented") }

func (r Pow) Data() NativeFuncData { panic("unimplemented") }

func (r Quo) Data() NativeFuncData { panic("unimplemented") }

func (r Rem) Data() NativeFuncData { panic("unimplemented") }

func (r RemEuclid) Data() NativeFuncData { panic("unimplemented") }

func (r Root) Data() NativeFuncData { panic("unimplemented") }

func (r Round) Data() NativeFuncData { panic("unimplemented") }

func (r Sin) Data() NativeFuncData { panic("unimplemented") }

func (r Sinh) Data() NativeFuncData { panic("unimplemented") }

func (r Sqrt) Data() NativeFuncData { panic("unimplemented") }

func (r Tan) Data() NativeFuncData { panic("unimplemented") }

func (r Tanh) Data() NativeFuncData { panic("unimplemented") }

func (r Trunc) Data() NativeFuncData { panic("unimplemented") }
