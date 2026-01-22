package utils

import "math"

// RoundWithPrecision returns value with n digits after floating point where n is precision.
// Standard rounding rules apply (if n+1th digit >= 5, round away from zero).
//
// If precision is negative, returns value with n less significant integer
// digits before floating point where n is -precision. Standard rounding
// rules apply to the first remaining significant digit (if nth digit from
// the floating point >= 5, round away from zero).
//
// If rounding the value will have no effect (e.g., it's infinite or NaN),
// returns value unchanged.
//
// Note that rounding with negative precision may return plus or minus
// infinity if the result would overflow or underflow (respectively) the range
// of floating-point numbers.
func RoundWithPrecision(value float64, precision int16) float64 {
	// Don't attempt to round the float if that wouldn't have any effect.
	// This includes infinite or NaN values, as well as integer values
	// with a filled mantissa (which can't have a fractional part).
	// Rounding with a precision larger than the amount of digits that can be
	// effectively represented would also be a no-op.
	const mantissaDigits = 53 // f64 mantissa bits
	const maxDigits = 15      // approximate decimal digits in f64

	maxInt := float64(int64(1) << mantissaDigits)

	if math.IsInf(value, 0) ||
		math.IsNaN(value) ||
		(precision >= 0 && math.Abs(value) >= maxInt) ||
		precision >= int16(maxDigits) {
		return value
	}

	// Floats cannot have more than this amount of base-10 integer digits.
	const maxExp = 308 // f64::MAX_10_EXP
	if precision < -int16(maxExp) {
		// Multiply by zero to ensure sign is kept.
		return value * 0.0
	}

	if precision > 0 {
		offset := math.Pow10(int(precision))
		result := value * offset
		if math.IsInf(result, 0) {
			// This shouldn't happen with our checks, but be safe
			return value
		}
		return math.Round(result) / offset
	}

	// Divide instead of multiplying by a negative exponent given that
	// MAX_10_EXP is larger than MIN_10_EXP in absolute value
	// (|308| > |-307|), allowing for the precision of -308 to be used.
	offset := math.Pow10(int(-precision))
	return math.Round(value/offset) * offset
}

// RoundIntWithPrecision is used for rounding into integer digits, and is a no-op for positive
// precision.
//
// If precision is negative, returns value with n less significant integer
// digits from the first digit where n is -precision. Standard rounding
// rules apply to the first remaining significant digit (if nth digit from
// the first digit >= 5, round away from zero).
//
// Note that this may return (0, false) for negative precision when rounding
// beyond math.MaxInt64 or math.MinInt64.
func RoundIntWithPrecision(value int64, precision int16) (int64, bool) {
	if precision >= 0 {
		return value, true
	}

	digits := uint32(-precision)

	// Calculate 10^(digits-1)
	tenToDigits := int64(1)
	for i := uint32(0); i < digits-1; i++ {
		next := tenToDigits * 10
		if next/10 != tenToDigits {
			// Overflow - larger than any possible amount of integer digits
			return 0, true
		}
		tenToDigits = next
	}

	// Divide by 10^(digits - 1).
	// We keep the last digit we want to remove as the first digit of this
	// number, so we can check it with mod 10 for rounding purposes.
	truncated := value / tenToDigits
	if truncated == 0 {
		return 0, true
	}

	var rounded int64
	lastDigit := truncated % 10
	if lastDigit < 0 {
		lastDigit = -lastDigit
	}

	if lastDigit >= 5 {
		// Round away from zero (towards the next multiple of 10).
		// This may overflow in the particular case of rounding MAX/MIN with -1.
		var signum int64 = 1
		if truncated < 0 {
			signum = -1
		}
		adjustment := signum * (10 - (absInt64(truncated % 10)))
		// Check for overflow
		if (adjustment > 0 && truncated > math.MaxInt64-adjustment) ||
			(adjustment < 0 && truncated < math.MinInt64-adjustment) {
			return 0, false
		}
		rounded = truncated + adjustment
	} else {
		// Just replace the last digit with zero, since it's < 5.
		rounded = truncated - (truncated % 10)
	}

	// Multiply back by 10^(digits - 1).
	// May overflow / underflow, in which case we fail.
	result := rounded * tenToDigits
	if rounded != 0 && result/rounded != tenToDigits {
		return 0, false
	}

	return result, true
}

func absInt64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
