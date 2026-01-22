package syntax

// AST Kind Constants
// These aliases capture SyntaxKind values BEFORE any AST types might shadow them.
// Use these when comparing node.Kind() in AST code.
const (
	kindMarkup             = Markup
	kindText               = Text
	kindSpace              = Space
	kindLinebreak          = Linebreak
	kindParbreak           = Parbreak
	kindEscape             = Escape
	kindShorthand          = Shorthand
	kindSmartQuote         = SmartQuote
	kindStrong             = Strong
	kindEmph               = Emph
	kindRaw                = Raw
	kindRawLang            = RawLang
	kindRawDelim           = RawDelim
	kindRawTrimmed         = RawTrimmed
	kindLink               = Link
	kindLabel              = Label
	kindRef                = Ref
	kindRefMarker          = RefMarker
	kindHeading            = Heading
	kindHeadingMarker      = HeadingMarker
	kindListItem           = ListItem
	kindListMarker         = ListMarker
	kindEnumItem           = EnumItem
	kindEnumMarker         = EnumMarker
	kindTermItem           = TermItem
	kindTermMarker         = TermMarker
	kindEquation           = Equation
	kindMath               = Math
	kindMathText           = MathText
	kindMathIdent          = MathIdent
	kindMathShorthand      = MathShorthand
	kindMathAlignPoint     = MathAlignPoint
	kindMathDelimited      = MathDelimited
	kindMathAttach         = MathAttach
	kindMathPrimes         = MathPrimes
	kindMathFrac           = MathFrac
	kindMathRoot           = MathRoot
	kindHash               = Hash
	kindLeftBrace          = LeftBrace
	kindRightBrace         = RightBrace
	kindLeftBracket        = LeftBracket
	kindRightBracket       = RightBracket
	kindLeftParen          = LeftParen
	kindRightParen         = RightParen
	kindComma              = Comma
	kindSemicolon          = Semicolon
	kindColon              = Colon
	kindStar               = Star
	kindUnderscore         = Underscore
	kindDollar             = Dollar
	kindPlus               = Plus
	kindMinus              = Minus
	kindSlash              = Slash
	kindHat                = Hat
	kindDot                = Dot
	kindEq                 = Eq
	kindNot                = Not
	kindAnd                = And
	kindOr                 = Or
	kindNone               = None
	kindAuto               = Auto
	kindLet                = Let
	kindSet                = Set
	kindShow               = Show
	kindContext            = Context
	kindIf                 = If
	kindElse               = Else
	kindFor                = For
	kindIn                 = In
	kindWhile              = While
	kindBreak              = Break
	kindContinue           = Continue
	kindReturn             = Return
	kindImport             = Import
	kindInclude            = Include
	kindAs                 = As
	kindCode               = Code
	kindIdent              = Ident
	kindBool               = Bool
	kindInt                = Int
	kindFloat              = Float
	kindNumeric            = Numeric
	kindStr                = Str
	kindCodeBlock          = CodeBlock
	kindContentBlock       = ContentBlock
	kindParenthesized      = Parenthesized
	kindArray              = Array
	kindDict               = Dict
	kindNamed              = Named
	kindKeyed              = Keyed
	kindUnary              = Unary
	kindBinary             = Binary
	kindFieldAccess        = FieldAccess
	kindFuncCall           = FuncCall
	kindArgs               = Args
	kindSpread             = Spread
	kindClosure            = Closure
	kindParams             = Params
	kindLetBinding         = LetBinding
	kindSetRule            = SetRule
	kindShowRule           = ShowRule
	kindContextual         = Contextual
	kindConditional        = Conditional
	kindWhileLoop          = WhileLoop
	kindForLoop            = ForLoop
	kindModuleImport       = ModuleImport
	kindImportItems        = ImportItems
	kindImportItemPath     = ImportItemPath
	kindRenamedImportItem  = RenamedImportItem
	kindModuleInclude      = ModuleInclude
	kindLoopBreak          = LoopBreak
	kindLoopContinue       = LoopContinue
	kindFuncReturn         = FuncReturn
	kindDestructuring      = Destructuring
	kindDestructAssignment = DestructAssignment
)

// AstNode is a typed AST node.
// All AST node wrapper types implement this interface.
type AstNode interface {
	// ToUntyped returns a reference to the underlying syntax node.
	ToUntyped() *SyntaxNode
	// AstSpan returns the source code location.
	AstSpan() Span
}

// AstMarkup is the syntactical root capable of representing a full parsed document.
type AstMarkup struct{ node *SyntaxNode }

func (m AstMarkup) ToUntyped() *SyntaxNode { return m.node }
func (m AstMarkup) AstSpan() Span          { return m.node.Span() }

// FromUntyped converts an untyped node to AstMarkup.
func (AstMarkup) FromUntyped(node *SyntaxNode) (AstMarkup, bool) {
	if node.Kind() == kindMarkup {
		return AstMarkup{node}, true
	}
	return AstMarkup{}, false
}

// Exprs returns an iterator over the expressions in the markup.
func (m AstMarkup) Exprs() []Expr {
	var exprs []Expr
	wasStmt := false
	for _, child := range m.node.Children() {
		kind := child.Kind()
		// Ignore newline directly after statements without semicolons
		if wasStmt && kind == kindSpace {
			wasStmt = kind.IsStmt()
			continue
		}
		wasStmt = kind.IsStmt()
		if expr, ok := exprFromNodeWithSpace(child); ok {
			exprs = append(exprs, expr)
		}
	}
	return exprs
}

// placeholder returns a placeholder node for the given kind.
func placeholder(kind SyntaxKind) *SyntaxNode {
	return SyntaxNode{}.Placeholder(kind)
}
