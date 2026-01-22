package utils

import (
	"fmt"
	"math"
)

// Scalar is a 64-bit float that implements Eq, Ord and Hash.
// Panics if it's NaN during any of those operations.
// All operations implemented for this type are cross-platform deterministic.
type Scalar struct {
	Value float64
}

// ScalarZero is the scalar containing 0.0.
var ScalarZero = Scalar{Value: 0.0}

// ScalarOne is the scalar containing 1.0.
var ScalarOne = Scalar{Value: 1.0}

// ScalarInfinity is the scalar containing positive infinity.
var ScalarInfinity = Scalar{Value: math.Inf(1)}

// New creates a Scalar with the given value (Rust-style constructor).
// If the value is NaN, then it is set to 0.0 in the result.
func (Scalar) New(x float64) Scalar {
	if math.IsNaN(x) {
		return Scalar{Value: 0.0}
	}
	return Scalar{Value: x}
}

// NewScalar creates a Scalar with the given value.
// If the value is NaN, then it is set to 0.0 in the result.
func NewScalar(x float64) Scalar {
	if math.IsNaN(x) {
		return Scalar{Value: 0.0}
	}
	return Scalar{Value: x}
}

// Get returns the value of this Scalar.
func (s Scalar) Get() float64 {
	return s.Value
}

// Sqrt returns the square root of this scalar.
func (s Scalar) Sqrt() Scalar {
	return NewScalar(math.Sqrt(s.Value))
}

// Powi raises a number to an integer power.
// This is a deterministic implementation ported from LLVM.
func (s Scalar) Powi(b int32) Scalar {
	a := s.Value
	recip := b < 0
	var r float64 = 1.0

	for {
		if (b & 1) != 0 {
			r *= a
		}
		b /= 2
		if b == 0 {
			break
		}
		a *= a
	}

	if recip {
		r = 1.0 / r
	}

	return NewScalar(r)
}

// Zero returns the identity element for addition.
func (s Scalar) Zero() Numeric {
	return Scalar{Value: 0.0}
}

// IsZero returns whether the value is zero.
func (s Scalar) IsZero() bool {
	return s.Value == 0.0
}

// IsFinite returns whether the value consists only of finite parts.
func (s Scalar) IsFinite() bool {
	return !math.IsInf(s.Value, 0) && !math.IsNaN(s.Value)
}

// Neg returns the negation of the value.
func (s Scalar) Neg() Numeric {
	return NewScalar(-s.Value)
}

// Add returns the sum with another Numeric.
func (s Scalar) Add(other Numeric) Numeric {
	if o, ok := other.(Scalar); ok {
		return NewScalar(s.Value + o.Value)
	}
	panic("Scalar.Add: incompatible type")
}

// Sub returns the difference with another Numeric.
func (s Scalar) Sub(other Numeric) Numeric {
	if o, ok := other.(Scalar); ok {
		return NewScalar(s.Value - o.Value)
	}
	panic("Scalar.Sub: incompatible type")
}

// MulF64 returns the product with a float64.
func (s Scalar) MulF64(f float64) Numeric {
	return NewScalar(s.Value * f)
}

// DivF64 returns the quotient with a float64.
func (s Scalar) DivF64(f float64) Numeric {
	return NewScalar(s.Value / f)
}

// AddScalar returns the sum with another Scalar.
func (s Scalar) AddScalar(other Scalar) Scalar {
	return NewScalar(s.Value + other.Value)
}

// AddF64 returns the sum with a float64.
func (s Scalar) AddF64(other float64) Scalar {
	return NewScalar(s.Value + other)
}

// SubScalar returns the difference with another Scalar.
func (s Scalar) SubScalar(other Scalar) Scalar {
	return NewScalar(s.Value - other.Value)
}

// SubF64 returns the difference with a float64.
func (s Scalar) SubF64(other float64) Scalar {
	return NewScalar(s.Value - other)
}

// MulScalar returns the product with another Scalar.
func (s Scalar) MulScalar(other Scalar) Scalar {
	return NewScalar(s.Value * other.Value)
}

// Mul returns the product with a float64.
func (s Scalar) Mul(other float64) Scalar {
	return NewScalar(s.Value * other)
}

// DivScalar returns the quotient with another Scalar.
func (s Scalar) DivScalar(other Scalar) Scalar {
	return NewScalar(s.Value / other.Value)
}

// Div returns the quotient with a float64.
func (s Scalar) Div(other float64) Scalar {
	return NewScalar(s.Value / other)
}

// RemScalar returns the remainder with another Scalar.
func (s Scalar) RemScalar(other Scalar) Scalar {
	return NewScalar(math.Mod(s.Value, other.Value))
}

// Rem returns the remainder with a float64.
func (s Scalar) Rem(other float64) Scalar {
	return NewScalar(math.Mod(s.Value, other))
}

// NegScalar returns the negation.
func (s Scalar) NegScalar() Scalar {
	return NewScalar(-s.Value)
}

// Equal checks equality. Panics if either value is NaN.
func (s Scalar) Equal(other Scalar) bool {
	if math.IsNaN(s.Value) || math.IsNaN(other.Value) {
		panic("float is NaN")
	}
	return s.Value == other.Value
}

// EqualF64 checks equality with a float64.
func (s Scalar) EqualF64(other float64) bool {
	return s.Equal(Scalar{Value: other})
}

// Eq checks equality (alias for Equal).
func (s Scalar) Eq(other Scalar) bool {
	return s.Equal(other)
}

// PartialCmp compares two Scalars, returning the ordering.
func (s Scalar) PartialCmp(other Scalar) *int {
	result := s.Cmp(other)
	return &result
}

// From creates a Scalar from a float64 (Rust-style From trait).
func ScalarFrom(f float64) Scalar {
	return NewScalar(f)
}

// Sum computes the sum of an iterator of Scalars.
func (Scalar) Sum(scalars []Scalar) Scalar {
	var sum float64
	for _, s := range scalars {
		sum += s.Value
	}
	return NewScalar(sum)
}

// SumRef computes the sum of an iterator of Scalar references.
func (Scalar) SumRef(scalars []*Scalar) Scalar {
	var sum float64
	for _, s := range scalars {
		if s != nil {
			sum += s.Value
		}
	}
	return NewScalar(sum)
}

// Cmp compares two Scalars. Panics if either is NaN.
func (s Scalar) Cmp(other Scalar) int {
	if math.IsNaN(s.Value) || math.IsNaN(other.Value) {
		panic("float is NaN")
	}
	if s.Value < other.Value {
		return -1
	}
	if s.Value > other.Value {
		return 1
	}
	return 0
}

// Less returns true if s < other.
func (s Scalar) Less(other Scalar) bool {
	return s.Cmp(other) < 0
}

// LessOrEqual returns true if s <= other.
func (s Scalar) LessOrEqual(other Scalar) bool {
	return s.Cmp(other) <= 0
}

// Greater returns true if s > other.
func (s Scalar) Greater(other Scalar) bool {
	return s.Cmp(other) > 0
}

// GreaterOrEqual returns true if s >= other.
func (s Scalar) GreaterOrEqual(other Scalar) bool {
	return s.Cmp(other) >= 0
}

// Hash returns a hash value for the Scalar.
func (s Scalar) Hash() uint64 {
	if math.IsNaN(s.Value) {
		panic("float is NaN")
	}
	return math.Float64bits(s.Value)
}

// String returns a string representation of the Scalar.
func (s Scalar) String() string {
	return fmt.Sprintf("%v", s.Value)
}

// ScalarFromF64 creates a Scalar from a float64.
func ScalarFromF64(f float64) Scalar {
	return NewScalar(f)
}

// F64FromScalar extracts the float64 from a Scalar.
func F64FromScalar(s Scalar) float64 {
	return s.Value
}

// From creates a Scalar from a float64 (Rust-style From trait).
func (Scalar) From(f float64) Scalar {
	return NewScalar(f)
}

// FromF64 is an alias for From.
func (Scalar) FromF64(f float64) Scalar {
	return NewScalar(f)
}

// Sum returns the sum of a slice of Scalars.
func ScalarSum(scalars []Scalar) Scalar {
	var sum float64
	for _, s := range scalars {
		sum += s.Value
	}
	return NewScalar(sum)
}
