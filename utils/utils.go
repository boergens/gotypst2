// Package utils provides utilities for Typst.
// This is a Go port of the typst-utils Rust crate.
package utils

// MathClass represents the class of a mathematical character.
type MathClass int

const (
	// Normal is the default class for characters without special spacing.
	MathClassNormal MathClass = iota
	// Alphabetic is for letter-like characters.
	MathClassAlphabetic
	// Binary is for binary operators like + and -.
	MathClassBinary
	// Closing is for closing delimiters like ) and ].
	MathClassClosing
	// Diacritic is for combining marks and accents.
	MathClassDiacritic
	// Fence is for stretchy delimiters.
	MathClassFence
	// GlyphPart is for parts of large constructed glyphs.
	MathClassGlyphPart
	// Large is for large operators like sum and integral.
	MathClassLarge
	// Opening is for opening delimiters like ( and [.
	MathClassOpening
	// Punctuation is for punctuation like comma and semicolon.
	MathClassPunctuation
	// Relation is for relations like = and <.
	MathClassRelation
	// Space is for whitespace.
	MathClassSpace
	// Unary is for unary operators.
	MathClassUnary
	// Vary is for operators that can be unary or binary.
	MathClassVary
	// Special is for special characters.
	MathClassSpecial
)

// DefaultMathClass returns the default math class of a character in Typst, if it has one.
// This is determined by the Unicode math class, with some manual overrides.
func DefaultMathClass(c rune) *MathClass {
	var class MathClass
	hasClass := true

	switch c {
	// Better spacing.
	// https://github.com/typst/typst/commit/2e039cb052fcb768027053cbf02ce396f6d7a6be
	case ':':
		class = MathClassRelation

	// Better spacing when used alongside + PLUS SIGN.
	// https://github.com/typst/typst/pull/1726
	case '\u22EF', '\u22F1', '\u22F0', '\u22EE': // ⋯ ⋱ ⋰ ⋮
		class = MathClassNormal

	// Better spacing.
	// https://github.com/typst/typst/pull/1855
	case '.', '/':
		class = MathClassNormal

	// ⊥ UP TACK should not be a relation, contrary to ⟂ PERPENDICULAR.
	// https://github.com/typst/typst/pull/5714
	case '\u22A5':
		class = MathClassNormal

	// Used as a binary connector in linear logic, where it is referred to
	// as "par".
	// https://github.com/typst/typst/issues/5764
	case '\u214B': // ⅋
		class = MathClassBinary

	// Those overrides should become the default in the next revision of
	// MathClass.txt.
	// https://github.com/typst/typst/issues/5764#issuecomment-2632435247
	case '\u23B0', '\u27C5': // ⎰ ⟅
		class = MathClassOpening
	case '\u23B1', '\u27C6': // ⎱ ⟆
		class = MathClassClosing

	// Both ∨ and ⟑ are classified as Binary.
	// https://github.com/typst/typst/issues/5764
	case '\u27C7': // ⟇
		class = MathClassBinary

	// Arabic comma.
	// https://github.com/latex3/unicode-math/pull/633#issuecomment-2028936135
	case '\u060C': // ،
		class = MathClassPunctuation

	default:
		// Fall back to Unicode math class lookup
		result := unicodeMathClass(c)
		if result == nil {
			hasClass = false
		} else {
			class = *result
		}
	}

	if !hasClass {
		return nil
	}
	return &class
}

// unicodeMathClass returns the Unicode math class of a character.
// This is a simplified implementation that covers common cases.
func unicodeMathClass(c rune) *MathClass {
	// Check common ranges and characters
	switch {
	// Basic Latin letters
	case (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z'):
		class := MathClassAlphabetic
		return &class

	// Digits
	case c >= '0' && c <= '9':
		class := MathClassNormal
		return &class

	// Common operators
	case c == '+' || c == '-' || c == '*' || c == '\u00D7' || c == '\u00F7': // × ÷
		class := MathClassBinary
		return &class

	case c == '=' || c == '<' || c == '>' || c == '\u2264' || c == '\u2265': // ≤ ≥
		class := MathClassRelation
		return &class

	case c == '(' || c == '[' || c == '{':
		class := MathClassOpening
		return &class

	case c == ')' || c == ']' || c == '}':
		class := MathClassClosing
		return &class

	case c == ',' || c == ';':
		class := MathClassPunctuation
		return &class

	case c == ' ':
		class := MathClassSpace
		return &class

	// Greek letters (uppercase)
	case c >= '\u0391' && c <= '\u03A9':
		class := MathClassAlphabetic
		return &class

	// Greek letters (lowercase)
	case c >= '\u03B1' && c <= '\u03C9':
		class := MathClassAlphabetic
		return &class

	// Mathematical operators (U+2200-U+22FF)
	case c >= '\u2200' && c <= '\u22FF':
		return mathOperatorClass(c)

	// Miscellaneous Mathematical Symbols-A (U+27C0-U+27EF)
	case c >= '\u27C0' && c <= '\u27EF':
		return miscMathSymbolsAClass(c)

	// Miscellaneous Mathematical Symbols-B (U+2980-U+29FF)
	case c >= '\u2980' && c <= '\u29FF':
		return miscMathSymbolsBClass(c)

	// Supplemental Mathematical Operators (U+2A00-U+2AFF)
	case c >= '\u2A00' && c <= '\u2AFF':
		return suppMathOperatorsClass(c)

	default:
		return nil
	}
}

// mathOperatorClass returns the math class for Mathematical Operators block.
func mathOperatorClass(c rune) *MathClass {
	var class MathClass

	switch c {
	// Relations
	case '\u2208', '\u2209', '\u220B', '\u220C': // ∈ ∉ ∋ ∌
		class = MathClassRelation
	case '\u2223', '\u2224', '\u2225', '\u2226': // ∣ ∤ ∥ ∦
		class = MathClassRelation
	case '\u223C', '\u2243', '\u2245', '\u2248': // ∼ ≃ ≅ ≈
		class = MathClassRelation
	case '\u2260', '\u2261', '\u2262': // ≠ ≡ ≢
		class = MathClassRelation
	case '\u2264', '\u2265', '\u226A', '\u226B': // ≤ ≥ ≪ ≫
		class = MathClassRelation
	case '\u227A', '\u227B', '\u227C', '\u227D': // ≺ ≻ ≼ ≽
		class = MathClassRelation
	case '\u2282', '\u2283', '\u2284', '\u2285': // ⊂ ⊃ ⊄ ⊅
		class = MathClassRelation
	case '\u2286', '\u2287': // ⊆ ⊇
		class = MathClassRelation
	case '\u22A2', '\u22A3', '\u22A4': // ⊢ ⊣ ⊤
		class = MathClassRelation
	case '\u22A8', '\u22A9', '\u22AA': // ⊨ ⊩ ⊪
		class = MathClassRelation
	case '\u22C8': // ⋈
		class = MathClassRelation

	// Binary operators
	case '\u2200', '\u2203': // ∀ ∃
		class = MathClassLarge
	case '\u2202', '\u2206', '\u2207': // ∂ ∆ ∇
		class = MathClassNormal
	case '\u2212', '\u2213': // − ∓
		class = MathClassBinary
	case '\u2215', '\u2216': // ∕ ∖
		class = MathClassBinary
	case '\u2217', '\u2218', '\u2219': // ∗ ∘ ∙
		class = MathClassBinary
	case '\u221A': // √
		class = MathClassNormal
	case '\u2227', '\u2228', '\u2229', '\u222A': // ∧ ∨ ∩ ∪
		class = MathClassBinary
	case '\u222B', '\u222C', '\u222D', '\u222E': // ∫ ∬ ∭ ∮
		class = MathClassLarge
	case '\u2234', '\u2235': // ∴ ∵
		class = MathClassRelation
	case '\u2236', '\u2237': // ∶ ∷
		class = MathClassRelation
	case '\u2240': // ≀
		class = MathClassBinary
	case '\u2295', '\u2296', '\u2297', '\u2298', '\u2299': // ⊕ ⊖ ⊗ ⊘ ⊙
		class = MathClassBinary
	case '\u22C0', '\u22C1', '\u22C2', '\u22C3': // ⋀ ⋁ ⋂ ⋃
		class = MathClassLarge
	case '\u22C4', '\u22C5', '\u22C6': // ⋄ ⋅ ⋆
		class = MathClassBinary

	default:
		// Default to binary for operators
		class = MathClassBinary
	}

	return &class
}

// miscMathSymbolsAClass returns the math class for Miscellaneous Mathematical Symbols-A.
func miscMathSymbolsAClass(c rune) *MathClass {
	var class MathClass

	switch {
	case c >= '\u27E6' && c <= '\u27E7': // ⟦ ⟧
		if c == '\u27E6' {
			class = MathClassOpening
		} else {
			class = MathClassClosing
		}
	case c >= '\u27E8' && c <= '\u27EB': // ⟨ ⟩ ⟪ ⟫
		if c == '\u27E8' || c == '\u27EA' {
			class = MathClassOpening
		} else {
			class = MathClassClosing
		}
	case c >= '\u27EC' && c <= '\u27EF': // ⟬ ⟭ ⟮ ⟯
		if c == '\u27EC' || c == '\u27EE' {
			class = MathClassOpening
		} else {
			class = MathClassClosing
		}
	default:
		class = MathClassNormal
	}

	return &class
}

// miscMathSymbolsBClass returns the math class for Miscellaneous Mathematical Symbols-B.
func miscMathSymbolsBClass(c rune) *MathClass {
	class := MathClassNormal

	switch {
	case c >= '\u2983' && c <= '\u2998':
		// Various brackets
		if (c-'\u2983')%2 == 0 {
			class = MathClassOpening
		} else {
			class = MathClassClosing
		}
	}

	return &class
}

// suppMathOperatorsClass returns the math class for Supplemental Mathematical Operators.
func suppMathOperatorsClass(c rune) *MathClass {
	var class MathClass

	switch {
	case c >= '\u2A00' && c <= '\u2A1C': // N-ary operators
		class = MathClassLarge
	default:
		class = MathClassBinary
	}

	return &class
}

// OptionEQ checks if the Option-wrapped L is same to R.
func OptionEQ[L comparable, R comparable](left *L, other R) bool {
	if left == nil {
		return false
	}
	// Type assertion to check equality
	v := any(*left)
	o := any(other)
	return v == o
}

// Static is a container around a static reference that is cheap to clone and hash.
// In Go, we use a pointer and compare by address.
type Static[T any] struct {
	Value *T
}

// NewStatic creates a new Static wrapper.
func NewStatic[T any](value *T) Static[T] {
	return Static[T]{Value: value}
}

// Equal compares two Static values by pointer equality.
func (s Static[T]) Equal(other Static[T]) bool {
	return s.Value == other.Value
}

// GroupByKey splits a slice into consecutive runs with the same key.
// It returns an iterator that yields (key, subslice) pairs.
type GroupByKey[T any, K comparable] struct {
	slice []T
	keyFn func(*T) K
	pos   int
}

// NewGroupByKey creates a new GroupByKey iterator.
func NewGroupByKey[T any, K comparable](slice []T, keyFn func(*T) K) *GroupByKey[T, K] {
	return &GroupByKey[T, K]{
		slice: slice,
		keyFn: keyFn,
		pos:   0,
	}
}

// Next returns the next group (key, subslice) or false if done.
func (g *GroupByKey[T, K]) Next() (K, []T, bool) {
	if g.pos >= len(g.slice) {
		var zero K
		return zero, nil, false
	}

	key := g.keyFn(&g.slice[g.pos])
	start := g.pos
	g.pos++

	for g.pos < len(g.slice) && g.keyFn(&g.slice[g.pos]) == key {
		g.pos++
	}

	return key, g.slice[start:g.pos], true
}

// Collect returns all groups as a slice of (key, subslice) pairs.
func (g *GroupByKey[T, K]) Collect() []struct {
	Key   K
	Slice []T
} {
	var result []struct {
		Key   K
		Slice []T
	}

	for {
		key, slice, ok := g.Next()
		if !ok {
			break
		}
		result = append(result, struct {
			Key   K
			Slice []T
		}{Key: key, Slice: slice})
	}

	return result
}

// Numeric is a numeric type interface.
type Numeric interface {
	// Zero returns the identity element for addition.
	Zero() Numeric
	// IsZero returns whether the value is zero.
	IsZero() bool
	// IsFinite returns whether the value consists only of finite parts.
	IsFinite() bool
	// Neg returns the negation of the value.
	Neg() Numeric
	// Add returns the sum with another value.
	Add(other Numeric) Numeric
	// Sub returns the difference with another value.
	Sub(other Numeric) Numeric
	// MulF64 returns the product with a float64.
	MulF64(f float64) Numeric
	// DivF64 returns the quotient with a float64.
	DivF64(f float64) Numeric
}

// Get is a generic access interface to a structure's components.
type Get[Index any, Component any] interface {
	// GetRef borrows the component for the specified index.
	GetRef(index Index) *Component
	// GetMut borrows the component for the specified index mutably.
	GetMut(index Index) *Component
}

// SliceTrimStartMatches returns a slice with all matching elements from the start removed.
func SliceTrimStartMatches[T any](slice []T, f func(*T) bool) []T {
	i := 0
	for i < len(slice) && f(&slice[i]) {
		i++
	}
	return slice[i:]
}

// SliceTrimEndMatches returns a slice with all matching elements from the end removed.
func SliceTrimEndMatches[T any](slice []T, f func(*T) bool) []T {
	i := len(slice)
	for i > 0 && f(&slice[i-1]) {
		i--
	}
	return slice[:i]
}

// SliceSplitPrefixSuffix computes two indices which split a slice into three parts:
// - A prefix which matches f
// - An inner portion
// - A suffix which matches f and does not overlap with the prefix
//
// If all elements match f, the prefix becomes the entire slice and the suffix
// will be empty.
//
// Returns the indices at which the inner portion and the suffix start.
func SliceSplitPrefixSuffix[T any](slice []T, f func(*T) bool) (int, int) {
	start := -1
	for i := range slice {
		if !f(&slice[i]) {
			start = i
			break
		}
	}
	if start == -1 {
		return len(slice), len(slice)
	}

	end := start
	for i := start; i < len(slice); i++ {
		if !f(&slice[i]) {
			end = i + 1
		}
	}

	return start, end
}
