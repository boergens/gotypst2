package syntax

// SyntaxSet is a set of syntax kinds.
// Based on rust-analyzer's TokenSet.
type SyntaxSet struct {
	Bits [2]uint64 // Go doesn't have u128, so we use two uint64s
}

// New creates a new empty set.
func New() SyntaxSet {
	return SyntaxSet{}
}

// SyntaxSetOf creates a new set containing the given syntax kinds.
func SyntaxSetOf(kinds ...SyntaxKind) SyntaxSet {
	s := SyntaxSet{}
	for _, k := range kinds {
		s = s.Add(k)
	}
	return s
}

// Add inserts a syntax kind into the set.
// You can only add kinds with discriminator < 128.
func (s SyntaxSet) Add(kind SyntaxKind) SyntaxSet {
	if kind < 64 {
		s.Bits[0] |= 1 << kind
	} else if kind < 128 {
		s.Bits[1] |= 1 << (kind - 64)
	}
	return s
}

// Remove removes a syntax kind from the set. Does nothing if not present.
// You can only remove kinds with discriminator < 128.
func (s SyntaxSet) Remove(kind SyntaxKind) SyntaxSet {
	if kind < 64 {
		s.Bits[0] &^= 1 << kind
	} else if kind < 128 {
		s.Bits[1] &^= 1 << (kind - 64)
	}
	return s
}

// Union combines two syntax sets.
func (s SyntaxSet) Union(other SyntaxSet) SyntaxSet {
	return SyntaxSet{
		Bits: [2]uint64{
			s.Bits[0] | other.Bits[0],
			s.Bits[1] | other.Bits[1],
		},
	}
}

// Contains returns whether the set contains the given syntax kind.
func (s SyntaxSet) Contains(kind SyntaxKind) bool {
	if kind < 64 {
		return (s.Bits[0] & (1 << kind)) != 0
	} else if kind < 128 {
		return (s.Bits[1] & (1 << (kind - 64))) != 0
	}
	return false
}

// STMT contains syntax kinds that can start a statement.
var STMT = New().Add(Let).Add(Set).Add(Show).Add(Import).Add(Include).Add(Return)

// MATHEXPR contains syntax kinds that can start a math expression.
var MATHEXPR = New().
	Add(Hash).
	Add(MathIdent).
	Add(FieldAccess).
	Add(Dot).
	Add(Comma).
	Add(Semicolon).
	Add(LeftBrace).
	Add(RightBrace).
	Add(LeftParen).
	Add(RightParen).
	Add(MathText).
	Add(MathShorthand).
	Add(Linebreak).
	Add(MathAlignPoint).
	Add(MathPrimes).
	Add(Escape).
	Add(Str).
	Add(Root).
	Add(Bang)

// UNARYOP contains syntax kinds that are unary operators.
var UNARYOP = New().Add(Plus).Add(Minus).Add(Not)

// BINARYOP contains syntax kinds that are binary operators.
var BINARYOP = New().
	Add(Plus).Add(Minus).Add(Star).Add(Slash).
	Add(And).Add(Or).
	Add(EqEq).Add(ExclEq).Add(Lt).Add(LtEq).Add(Gt).Add(GtEq).
	Add(Eq).Add(In).
	Add(PlusEq).Add(HyphEq).Add(StarEq).Add(SlashEq)

// ATOMICCODEPRIMARY contains syntax kinds that can start an atomic code primary.
var ATOMICCODEPRIMARY = New().
	Add(Ident).
	Add(LeftBrace).
	Add(LeftBracket).
	Add(LeftParen).
	Add(Dollar).
	Add(Let).
	Add(Set).
	Add(Show).
	Add(Context).
	Add(If).
	Add(While).
	Add(For).
	Add(Import).
	Add(Include).
	Add(Break).
	Add(Continue).
	Add(Return).
	Add(None).
	Add(Auto).
	Add(Int).
	Add(Float).
	Add(Bool).
	Add(Numeric).
	Add(Str).
	Add(Label).
	Add(Raw)

// CODEPRIMARY contains syntax kinds that can start a code primary.
var CODEPRIMARY = ATOMICCODEPRIMARY.Add(Underscore)

// CODEEXPR contains syntax kinds that can start a code expression.
var CODEEXPR = CODEPRIMARY.Union(UNARYOP)

// ATOMICCODEEXPR contains syntax kinds that can start an atomic code expression.
var ATOMICCODEEXPR = ATOMICCODEPRIMARY

// PATTERNLEAF contains syntax kinds that can start a pattern leaf.
var PATTERNLEAF = ATOMICCODEEXPR

// PATTERN contains syntax kinds that can start a pattern.
var PATTERN = PATTERNLEAF.Add(LeftParen).Add(Underscore)

// ARRAYORDICTITEM contains syntax kinds that can start an argument in a function call.
var ARRAYORDICTITEM = CODEEXPR.Add(Dots)

// ARG contains syntax kinds that can start an argument in a function call.
var ARG = CODEEXPR.Add(Dots)

// PARAM contains syntax kinds that can start a parameter in a parameter list.
var PARAM = PATTERN.Add(Dots)

// DESTRUCTURINGITEM contains syntax kinds that can start a destructuring item.
var DESTRUCTURINGITEM = PATTERN.Add(Dots)
