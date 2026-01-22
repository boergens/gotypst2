package syntax

// Equation is a mathematical equation: `$x$`, `$ x^2 $`.
type AstEquation struct{ node *SyntaxNode }

func (e AstEquation) ToUntyped() *SyntaxNode { return e.node }
func (e AstEquation) AstSpan() Span          { return e.node.Span() }
func (e AstEquation) exprMarker()            {}
func (e AstEquation) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Equation.
func (AstEquation) FromUntyped(node *SyntaxNode) (AstEquation, bool) {
	if node.Kind() == kindEquation {
		return AstEquation{node}, true
	}
	return AstEquation{}, false
}

// Body returns the contained math.
func (e AstEquation) Body() AstMath {
	return castFirst(e.node, (AstMath{}).FromUntyped)
}

// Block returns whether the equation should be displayed as a separate block.
func (e AstEquation) Block() bool {
	children := e.node.Children()
	if len(children) < 3 {
		return false
	}
	// Check if second child (after $) and second-to-last child (before $) are spaces
	isSpace := func(n *SyntaxNode) bool {
		return n != nil && n.Kind() == kindSpace
	}
	return isSpace(children[1]) && isSpace(children[len(children)-2])
}

// Math is the contents of a mathematical equation: `x^2 + 1`.
type AstMath struct{ node *SyntaxNode }

func (m AstMath) ToUntyped() *SyntaxNode { return m.node }
func (m AstMath) AstSpan() Span          { return m.node.Span() }
func (m AstMath) exprMarker()            {}
func (m AstMath) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Math.
func (AstMath) FromUntyped(node *SyntaxNode) (AstMath, bool) {
	if node.Kind() == kindMath {
		return AstMath{node}, true
	}
	return AstMath{}, false
}

// Exprs returns the expressions the mathematical content consists of.
func (m AstMath) Exprs() []Expr {
	var exprs []Expr
	for _, child := range m.node.Children() {
		if expr, ok := exprFromNodeWithSpace(child); ok {
			exprs = append(exprs, expr)
		}
	}
	return exprs
}

// WasDeparenthesized returns whether this Math node was originally parenthesized.
func (m AstMath) WasDeparenthesized() bool {
	children := m.node.Children()
	if len(children) < 2 {
		return false
	}
	return children[0].Kind() == kindLeftParen && children[len(children)-1].Kind() == kindRightParen
}

// MathTextKind represents the underlying text kind in math.
type MathTextKind int

const (
	MathTextGrapheme MathTextKind = iota
	MathTextNumber
)

// MathText is a lone text fragment in math: `x`, `25`, `3.1415`, `=`, `[`.
type AstMathText struct{ node *SyntaxNode }

func (t AstMathText) ToUntyped() *SyntaxNode { return t.node }
func (t AstMathText) AstSpan() Span          { return t.node.Span() }
func (t AstMathText) exprMarker()            {}
func (t AstMathText) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to MathText.
func (AstMathText) FromUntyped(node *SyntaxNode) (AstMathText, bool) {
	if node.Kind() == kindMathText {
		return AstMathText{node}, true
	}
	return AstMathText{}, false
}

// Get returns the underlying text and its kind.
func (t AstMathText) Get() (string, MathTextKind) {
	text := t.node.Text()
	if len(text) > 0 {
		r := []rune(text)[0]
		if r >= '0' && r <= '9' {
			return text, MathTextNumber
		}
	}
	return text, MathTextGrapheme
}

// MathIdent is an identifier in math: `pi`.
type AstMathIdent struct{ node *SyntaxNode }

func (i AstMathIdent) ToUntyped() *SyntaxNode { return i.node }
func (i AstMathIdent) AstSpan() Span          { return i.node.Span() }
func (i AstMathIdent) exprMarker()            {}
func (i AstMathIdent) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to MathIdent.
func (AstMathIdent) FromUntyped(node *SyntaxNode) (AstMathIdent, bool) {
	if node.Kind() == kindMathIdent {
		return AstMathIdent{node}, true
	}
	return AstMathIdent{}, false
}

// Get returns the identifier.
func (i AstMathIdent) Get() string {
	return i.node.Text()
}

// AsStr returns the identifier as a string (alias for Get).
func (i AstMathIdent) AsStr() string {
	return i.Get()
}

// MathShorthandList is a list of all shorthands in math mode.
var MathShorthandList = []struct {
	Text string
	Char rune
}{
	{"...", '…'},
	{"-", '−'},
	{"*", '∗'},
	{"~", '∼'},
	{"!=", '≠'},
	{":=", '≔'},
	{"::=", '⩴'},
	{"=:", '≕'},
	{"<<", '≪'},
	{"<<<", '⋘'},
	{">>", '≫'},
	{">>>", '⋙'},
	{"<=", '≤'},
	{">=", '≥'},
	{"->", '→'},
	{"-->", '⟶'},
	{"|->", '↦'},
	{">->", '↣'},
	{"->>", '↠'},
	{"<-", '←'},
	{"<--", '⟵'},
	{"<-<", '↢'},
	{"<<-", '↞'},
	{"<->", '↔'},
	{"<-->", '⟷'},
	{"~>", '⇝'},
	{"~~>", '⟿'},
	{"<~", '⇜'},
	{"<~~", '⬳'},
	{"=>", '⇒'},
	{"|=>", '⤇'},
	{"==>", '⟹'},
	{"<==", '⟸'},
	{"<=>", '⇔'},
	{"<==>", '⟺'},
	{"[|", '⟦'},
	{"|]", '⟧'},
	{"||", '‖'},
}

// MathShorthand is a shorthand for a unicode codepoint in math: `a <= b`.
type AstMathShorthand struct{ node *SyntaxNode }

func (s AstMathShorthand) ToUntyped() *SyntaxNode { return s.node }
func (s AstMathShorthand) AstSpan() Span          { return s.node.Span() }
func (s AstMathShorthand) exprMarker()            {}
func (s AstMathShorthand) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to MathShorthand.
func (AstMathShorthand) FromUntyped(node *SyntaxNode) (AstMathShorthand, bool) {
	if node.Kind() == kindMathShorthand {
		return AstMathShorthand{node}, true
	}
	return AstMathShorthand{}, false
}

// Get returns the shorthanded character.
func (s AstMathShorthand) Get() rune {
	text := s.node.Text()
	for _, sh := range MathShorthandList {
		if sh.Text == text {
			return sh.Char
		}
	}
	return 0
}

// MathAlignPoint is an alignment point in math: `&`.
type AstMathAlignPoint struct{ node *SyntaxNode }

func (a AstMathAlignPoint) ToUntyped() *SyntaxNode { return a.node }
func (a AstMathAlignPoint) AstSpan() Span          { return a.node.Span() }
func (a AstMathAlignPoint) exprMarker()            {}
func (a AstMathAlignPoint) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to MathAlignPoint.
func (AstMathAlignPoint) FromUntyped(node *SyntaxNode) (AstMathAlignPoint, bool) {
	if node.Kind() == kindMathAlignPoint {
		return AstMathAlignPoint{node}, true
	}
	return AstMathAlignPoint{}, false
}

// MathDelimited is matched delimiters in math: `[x + y]`.
type AstMathDelimited struct{ node *SyntaxNode }

func (d AstMathDelimited) ToUntyped() *SyntaxNode { return d.node }
func (d AstMathDelimited) AstSpan() Span          { return d.node.Span() }
func (d AstMathDelimited) exprMarker()            {}
func (d AstMathDelimited) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to MathDelimited.
func (AstMathDelimited) FromUntyped(node *SyntaxNode) (AstMathDelimited, bool) {
	if node.Kind() == kindMathDelimited {
		return AstMathDelimited{node}, true
	}
	return AstMathDelimited{}, false
}

// Open returns the opening delimiter.
func (d AstMathDelimited) Open() Expr {
	return castFirstExpr(d.node)
}

// Body returns the contents, including the delimiters.
func (d AstMathDelimited) Body() AstMath {
	return castFirst(d.node, (AstMath{}).FromUntyped)
}

// Close returns the closing delimiter.
func (d AstMathDelimited) Close() Expr {
	return castLastExpr(d.node)
}

// MathAttach is a base with optional attachments in math: `a_1^2`.
type AstMathAttach struct{ node *SyntaxNode }

func (a AstMathAttach) ToUntyped() *SyntaxNode { return a.node }
func (a AstMathAttach) AstSpan() Span          { return a.node.Span() }
func (a AstMathAttach) exprMarker()            {}
func (a AstMathAttach) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to MathAttach.
func (AstMathAttach) FromUntyped(node *SyntaxNode) (AstMathAttach, bool) {
	if node.Kind() == kindMathAttach {
		return AstMathAttach{node}, true
	}
	return AstMathAttach{}, false
}

// Base returns the base, to which things are attached.
func (a AstMathAttach) Base() Expr {
	return castFirstExpr(a.node)
}

// Bottom returns the bottom attachment.
func (a AstMathAttach) Bottom() (Expr, bool) {
	children := a.node.Children()
	foundUnderscore := false
	for _, child := range children {
		if child.Kind() == kindUnderscore {
			foundUnderscore = true
			continue
		}
		if foundUnderscore {
			if expr, ok := exprFromNode(child); ok {
				return expr, true
			}
		}
	}
	return nil, false
}

// Top returns the top attachment.
func (a AstMathAttach) Top() (Expr, bool) {
	children := a.node.Children()
	foundHat := false
	for _, child := range children {
		if child.Kind() == kindHat {
			foundHat = true
			continue
		}
		if foundHat {
			if expr, ok := exprFromNode(child); ok {
				return expr, true
			}
		}
	}
	return nil, false
}

// Primes returns attached primes if present.
func (a AstMathAttach) Primes() (AstMathPrimes, bool) {
	children := a.node.Children()
	// Skip until we find the first expression, then look at the next child
	foundFirst := false
	for _, child := range children {
		if !foundFirst {
			if _, ok := exprFromNode(child); ok {
				foundFirst = true
			}
			continue
		}
		// This is the child after the first expression
		return AstMathPrimes{}.FromUntyped(child)
	}
	return AstMathPrimes{}, false
}

// MathPrimes is grouped primes in math: `a'''`.
type AstMathPrimes struct{ node *SyntaxNode }

func (p AstMathPrimes) ToUntyped() *SyntaxNode { return p.node }
func (p AstMathPrimes) AstSpan() Span          { return p.node.Span() }
func (p AstMathPrimes) exprMarker()            {}
func (p AstMathPrimes) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to MathPrimes.
func (AstMathPrimes) FromUntyped(node *SyntaxNode) (AstMathPrimes, bool) {
	if node.Kind() == kindMathPrimes {
		return AstMathPrimes{node}, true
	}
	return AstMathPrimes{}, false
}

// Count returns the number of grouped primes.
func (p AstMathPrimes) Count() int {
	// Single quotes are one byte each
	return len(p.node.Text())
}

// MathFrac is a fraction in math: `x/2`.
type AstMathFrac struct{ node *SyntaxNode }

func (f AstMathFrac) ToUntyped() *SyntaxNode { return f.node }
func (f AstMathFrac) AstSpan() Span          { return f.node.Span() }
func (f AstMathFrac) exprMarker()            {}
func (f AstMathFrac) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to MathFrac.
func (AstMathFrac) FromUntyped(node *SyntaxNode) (AstMathFrac, bool) {
	if node.Kind() == kindMathFrac {
		return AstMathFrac{node}, true
	}
	return AstMathFrac{}, false
}

// Num returns the numerator.
func (f AstMathFrac) Num() Expr {
	return castFirstExpr(f.node)
}

// Denom returns the denominator.
func (f AstMathFrac) Denom() Expr {
	return castLastExpr(f.node)
}

// MathRoot is a root in math: `√x`, `∛x` or `∜x`.
type AstMathRoot struct{ node *SyntaxNode }

func (r AstMathRoot) ToUntyped() *SyntaxNode { return r.node }
func (r AstMathRoot) AstSpan() Span          { return r.node.Span() }
func (r AstMathRoot) exprMarker()            {}
func (r AstMathRoot) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to MathRoot.
func (AstMathRoot) FromUntyped(node *SyntaxNode) (AstMathRoot, bool) {
	if node.Kind() == kindMathRoot {
		return AstMathRoot{node}, true
	}
	return AstMathRoot{}, false
}

// Index returns the index of the root (3 for cube root, 4 for fourth root, 0 for square root).
func (r AstMathRoot) Index() (uint8, bool) {
	children := r.node.Children()
	if len(children) == 0 {
		return 0, false
	}
	text := children[0].Text()
	switch text {
	case "∜":
		return 4, true
	case "∛":
		return 3, true
	case "√":
		return 0, false // Square root has no explicit index
	}
	return 0, false
}

// Radicand returns the radicand (the expression under the root).
func (r AstMathRoot) Radicand() Expr {
	return castFirstExpr(r.node)
}
