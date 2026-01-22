package syntax

// Maximum nesting depth to prevent stack overflow.
const maxDepth = 256

// Parse parses a source file as top-level markup.
func Parse(text string) *SyntaxNode {
	p := newParser(text, 0, ModeMarkup)
	markupExprs(p, true, SyntaxSetOf(End))
	return p.finishInto(Markup)
}

// ParseCode parses top-level code.
func ParseCode(text string) *SyntaxNode {
	p := newParser(text, 0, ModeCode)
	codeExprs(p, SyntaxSetOf(End))
	return p.finishInto(Code)
}

// ParseMath parses top-level math.
func ParseMath(text string) *SyntaxNode {
	p := newParser(text, 0, ModeMath)
	mathExprs(p, SyntaxSetOf(End))
	return p.finishInto(Math)
}

// AtNewline defines how to proceed with parsing when at a newline.
type AtNewline int

const (
	// AtNewlineContinue continues at newlines.
	AtNewlineContinue AtNewline = iota
	// AtNewlineStop stops at any newline.
	AtNewlineStop
	// AtNewlineContextualContinue continues only if there is a continuation with else or . (Code only).
	AtNewlineContextualContinue
	// AtNewlineStopParBreak stops only at a parbreak, not normal newlines (Markup only).
	AtNewlineStopParBreak
	// AtNewlineRequireColumn requires that the token's column be >= a column (Markup only).
	AtNewlineRequireColumn
)

// atNewlineWithColumn creates an AtNewline mode that requires a minimum column.
type atNewlineWithColumn struct {
	mode   AtNewline
	column int
}

// stopAt returns whether to stop at a newline based on the current context.
func (a atNewlineWithColumn) stopAt(newline *newlineInfo, kind SyntaxKind) bool {
	switch a.mode {
	case AtNewlineContinue:
		return false
	case AtNewlineStop:
		return true
	case AtNewlineContextualContinue:
		return kind != Else && kind != Dot
	case AtNewlineStopParBreak:
		return newline != nil && newline.parbreak
	case AtNewlineRequireColumn:
		if newline == nil || newline.column < 0 {
			return false
		}
		return newline.column <= a.column
	}
	return false
}

// newlineInfo contains information about newlines in a group of trivia.
type newlineInfo struct {
	// column is the column of the start of the next token in its line (-1 if unknown).
	column int
	// parbreak indicates whether any of our newlines were paragraph breaks.
	parbreak bool
}

// token is a single token returned from the lexer with a cached SyntaxKind
// and a record of preceding trivia.
type token struct {
	// kind is the SyntaxKind of the current token.
	kind SyntaxKind
	// node is the SyntaxNode of the current token.
	node *SyntaxNode
	// nTrivia is the number of preceding trivia before this token.
	nTrivia int
	// newline contains info about newlines in preceding trivia (nil if none).
	newline *newlineInfo
	// start is the index into text of the start of our current token.
	start int
	// prevEnd is the index into text of the end of the previous token.
	prevEnd int
}

// marker represents a node's position in the parser. Used for wrapping.
type marker int

// Parser is a recursive descent parser for Typst.
type Parser struct {
	// text is the source text shared with the lexer.
	text string
	// lexer is a lexer over the source text.
	lexer *Lexer
	// nlMode is the newline mode.
	nlMode atNewlineWithColumn
	// tok is the current token under inspection.
	tok token
	// balanced indicates whether the parser has balanced delimiters.
	balanced bool
	// nodes are the parsed syntax nodes.
	nodes []*SyntaxNode
	// depth is the current expression nesting depth.
	depth int
}

// newParser creates a new parser starting from the given text offset and syntax mode.
func newParser(text string, offset int, mode SyntaxMode) *Parser {
	lexer := NewLexer(text, mode)
	lexer.Jump(offset)
	p := &Parser{
		text:     text,
		lexer:    lexer,
		nlMode:   atNewlineWithColumn{mode: AtNewlineContinue},
		balanced: true,
		nodes:    make([]*SyntaxNode, 0),
		depth:    0,
	}
	p.tok = p.lex()
	return p
}

// finish consumes the parser and returns all parsed nodes.
func (p *Parser) finish() []*SyntaxNode {
	return p.nodes
}

// finishInto consumes the parser and generates a single top-level node.
func (p *Parser) finishInto(kind SyntaxKind) *SyntaxNode {
	return SyntaxNode{}.Inner(kind, p.finish())
}

// current returns the kind of the next token to be eaten.
func (p *Parser) current() SyntaxKind {
	return p.tok.kind
}

// at returns whether the current token is a given SyntaxKind.
func (p *Parser) at(kind SyntaxKind) bool {
	return p.tok.kind == kind
}

// atSet returns whether the current token is contained in a SyntaxSet.
func (p *Parser) atSet(set SyntaxSet) bool {
	return set.Contains(p.tok.kind)
}

// end returns whether we're at the end of the token stream.
func (p *Parser) end() bool {
	return p.at(End)
}

// directlyAt returns true if we're at the given kind with no preceding trivia.
func (p *Parser) directlyAt(kind SyntaxKind) bool {
	return p.tok.kind == kind && !p.hadTrivia()
}

// hadTrivia returns whether the current token had any preceding trivia.
func (p *Parser) hadTrivia() bool {
	return p.tok.nTrivia > 0
}

// hadNewline returns whether the current token had a newline in its preceding trivia.
func (p *Parser) hadNewline() bool {
	return p.tok.newline != nil
}

// currentColumn returns the column of the current token.
func (p *Parser) currentColumn() int {
	if p.tok.newline != nil && p.tok.newline.column >= 0 {
		return p.tok.newline.column
	}
	return p.lexer.Column(p.tok.start)
}

// currentText returns the current token's text.
func (p *Parser) currentText() string {
	return p.text[p.tok.start:p.currentEnd()]
}

// currentStart returns the offset into text of the current token's start.
func (p *Parser) currentStart() int {
	return p.tok.start
}

// currentEnd returns the offset into text of the current token's end.
func (p *Parser) currentEnd() int {
	return p.lexer.Cursor()
}

// prevEnd returns the offset into text of the previous token's end.
func (p *Parser) prevEnd() int {
	return p.tok.prevEnd
}

// marker returns a marker pointing to the current position.
func (p *Parser) marker() marker {
	return marker(len(p.nodes))
}

// beforeTrivia returns a marker pointing to the first trivia before this token.
func (p *Parser) beforeTrivia() marker {
	return marker(len(p.nodes) - p.tok.nTrivia)
}

// eat eats the current token by saving it to the nodes slice.
func (p *Parser) eat() {
	p.nodes = append(p.nodes, p.tok.node)
	p.tok = p.lex()
}

// eatIf eats the token if at the given kind. Returns true if eaten.
func (p *Parser) eatIf(kind SyntaxKind) bool {
	if p.at(kind) {
		p.eat()
		return true
	}
	return false
}

// assert asserts that we are at the given SyntaxKind and eats it.
func (p *Parser) assert(kind SyntaxKind) {
	if p.tok.kind != kind {
		panic("parser assertion failed")
	}
	p.eat()
}

// convertAndEat converts the current token's kind and eats it.
func (p *Parser) convertAndEat(kind SyntaxKind) {
	p.tok.node.ConvertToKind(kind)
	p.eat()
}

// flushTrivia detaches parsed trivia nodes from this token.
func (p *Parser) flushTrivia() {
	p.tok.nTrivia = 0
	p.tok.prevEnd = p.tok.start
}

// wrap wraps the nodes from a marker up to the current token in a new inner node.
func (p *Parser) wrap(from marker, kind SyntaxKind) {
	to := int(p.beforeTrivia())
	fromIdx := int(from)
	if fromIdx > to {
		fromIdx = to
	}
	children := make([]*SyntaxNode, to-fromIdx)
	copy(children, p.nodes[fromIdx:to])
	p.nodes = append(p.nodes[:fromIdx], p.nodes[to:]...)
	p.nodes = append(p.nodes[:fromIdx], append([]*SyntaxNode{SyntaxNode{}.Inner(kind, children)}, p.nodes[fromIdx:]...)...)
}

// wrapError wraps the nodes from a marker in an error node.
func (p *Parser) wrapError(from marker, message string) {
	to := int(p.beforeTrivia())
	fromIdx := int(from)
	if fromIdx > to {
		fromIdx = to
	}
	var text string
	for i := fromIdx; i < to; i++ {
		text += p.nodes[i].IntoText()
	}
	p.nodes = append(p.nodes[:fromIdx], p.nodes[to:]...)
	errNode := SyntaxNode{}.Error(NewSyntaxError(message), text)
	p.nodes = append(p.nodes[:fromIdx], append([]*SyntaxNode{errNode}, p.nodes[fromIdx:]...)...)
}

// expect expects a token and produces an error if not found.
func (p *Parser) expect(kind SyntaxKind) bool {
	if p.at(kind) {
		p.eat()
		return true
	}
	p.expected(kind.Name())
	return false
}

// expected produces an "expected X" error.
func (p *Parser) expected(what string) {
	p.balanced = false
	if p.tok.node == nil {
		p.tok.node = SyntaxNode{}.Error(NewSyntaxError("expected "+what), "")
	} else {
		// Insert error before current token
		errNode := SyntaxNode{}.Error(NewSyntaxError("expected "+what), "")
		p.nodes = append(p.nodes, errNode)
	}
}

// unexpected produces an "unexpected X" error.
func (p *Parser) unexpected() {
	p.balanced = false
	if p.tok.node != nil {
		p.tok.node.Unexpected()
	}
	p.eat()
}

// hint adds a hint to the current error.
func (p *Parser) hint(hint string) {
	if len(p.nodes) > 0 {
		p.nodes[len(p.nodes)-1].Hint(hint)
	}
}

// expectClosingDelimiter expects a closing delimiter and produces an error if not found.
func (p *Parser) expectClosingDelimiter(open marker, kind SyntaxKind) {
	if !p.eatIf(kind) {
		p.balanced = false
		p.nodes[open].Expected(kind.Name())
	}
}

// withNlMode runs a function with a specific newline mode.
func (p *Parser) withNlMode(mode AtNewline, f func(*Parser)) {
	p.withNlModeColumn(mode, 0, f)
}

// withNlModeColumn runs a function with a specific newline mode and column requirement.
func (p *Parser) withNlModeColumn(mode AtNewline, column int, f func(*Parser)) {
	previous := p.nlMode
	p.nlMode = atNewlineWithColumn{mode: mode, column: column}
	f(p)
	p.nlMode = previous
	if p.tok.newline != nil && p.nlMode != previous {
		actualKind := p.tok.node.Kind()
		if p.nlMode.stopAt(p.tok.newline, actualKind) {
			p.tok.kind = End
		} else {
			p.tok.kind = actualKind
		}
	}
}

// enterModes runs a function with specific syntax and newline modes.
func (p *Parser) enterModes(mode SyntaxMode, stop AtNewline, f func(*Parser)) {
	previous := p.lexer.Mode()
	p.lexer.SetMode(mode)
	p.withNlMode(stop, f)
	if mode != previous {
		p.lexer.SetMode(previous)
		p.lexer.Jump(p.tok.prevEnd)
		p.nodes = p.nodes[:len(p.nodes)-p.tok.nTrivia]
		p.tok = p.lex()
	}
}

// increaseDepth increases the nesting depth and returns false if too deep.
func (p *Parser) increaseDepth() bool {
	if p.depth >= maxDepth {
		p.unexpected()
		return false
	}
	p.depth++
	return true
}

// decreaseDepth decreases the nesting depth.
func (p *Parser) decreaseDepth() {
	p.depth--
}

// checkDepthUntil checks depth and skips to stop set if too deep.
func (p *Parser) checkDepthUntil(stopSet SyntaxSet) bool {
	if p.depth >= maxDepth {
		for !p.atSet(stopSet) {
			p.unexpected()
		}
		return false
	}
	return true
}

// lex moves the lexer forward and prepares the current token.
func (p *Parser) lex() token {
	prevEnd := p.lexer.Cursor()
	start := prevEnd
	kind, node := p.lexer.Next()
	nTrivia := 0
	hadNewline := false
	parbreak := false

	for kind.IsTrivia() {
		hadNewline = hadNewline || p.lexer.Newline()
		parbreak = parbreak || kind == Parbreak
		nTrivia++
		p.nodes = append(p.nodes, node)
		start = p.lexer.Cursor()
		kind, node = p.lexer.Next()
	}

	var newline *newlineInfo
	if hadNewline {
		col := -1
		if p.lexer.Mode() == ModeMarkup {
			col = p.lexer.Column(start)
		}
		newline = &newlineInfo{column: col, parbreak: parbreak}
		if p.nlMode.stopAt(newline, kind) {
			kind = End
		}
	}

	return token{
		kind:    kind,
		node:    node,
		nTrivia: nTrivia,
		newline: newline,
		start:   start,
		prevEnd: prevEnd,
	}
}

// Markup parsing functions

// markup parses markup expressions until a stop condition is met.
func markup(p *Parser, atStart bool, wrapTrivia bool, stopSet SyntaxSet) {
	var m marker
	if wrapTrivia {
		m = p.beforeTrivia()
	} else {
		m = p.marker()
	}
	markupExprs(p, atStart, stopSet)
	if wrapTrivia {
		p.flushTrivia()
	}
	p.wrap(m, Markup)
}

// markupExprs parses a sequence of markup expressions.
func markupExprs(p *Parser, atStart bool, stopSet SyntaxSet) {
	if !p.checkDepthUntil(stopSet) {
		return
	}

	atStart = atStart || p.hadNewline()
	nesting := 0
	for !p.atSet(stopSet) || (nesting > 0 && p.at(RightBracket)) {
		markupExpr(p, atStart, &nesting)
		atStart = p.hadNewline()
	}
}

// markupExpr parses a single markup expression.
func markupExpr(p *Parser, atStart bool, nesting *int) {
	if !p.increaseDepth() {
		return
	}
	defer p.decreaseDepth()

	switch p.current() {
	case LeftBracket:
		*nesting++
		p.convertAndEat(Text)
	case RightBracket:
		if *nesting > 0 {
			*nesting--
			p.convertAndEat(Text)
		} else {
			p.unexpected()
			p.hint("try using a backslash escape: \\]")
		}

	case Shebang:
		p.eat()

	case Text, Linebreak, Escape, Shorthand, SmartQuote, Link, Label:
		p.eat()

	case Raw:
		p.eat()

	case Hash:
		embeddedCodeExpr(p)
	case Star:
		strong(p)
	case Underscore:
		emph(p)
	case HeadingMarker:
		if atStart {
			heading(p)
		} else {
			p.convertAndEat(Text)
		}
	case ListMarker:
		if atStart {
			listItem(p)
		} else {
			p.convertAndEat(Text)
		}
	case EnumMarker:
		if atStart {
			enumItem(p)
		} else {
			p.convertAndEat(Text)
		}
	case TermMarker:
		if atStart {
			termItem(p)
		} else {
			p.convertAndEat(Text)
		}
	case RefMarker:
		reference(p)
	case Dollar:
		equation(p)

	case Colon:
		p.convertAndEat(Text)

	default:
		p.unexpected()
	}
}

// strong parses strong content: *Strong*
func strong(p *Parser) {
	p.withNlMode(AtNewlineStopParBreak, func(p *Parser) {
		m := p.marker()
		p.assert(Star)
		markup(p, false, true, SyntaxSetOf(Star, RightBracket, End))
		p.expectClosingDelimiter(m, Star)
		p.wrap(m, Strong)
	})
}

// emph parses emphasized content: _Emphasized_
func emph(p *Parser) {
	p.withNlMode(AtNewlineStopParBreak, func(p *Parser) {
		m := p.marker()
		p.assert(Underscore)
		markup(p, false, true, SyntaxSetOf(Underscore, RightBracket, End))
		p.expectClosingDelimiter(m, Underscore)
		p.wrap(m, Emph)
	})
}

// heading parses a section heading: = Introduction
func heading(p *Parser) {
	p.withNlMode(AtNewlineStop, func(p *Parser) {
		m := p.marker()
		p.assert(HeadingMarker)
		markup(p, false, false, SyntaxSetOf(Label, RightBracket, End))
		p.wrap(m, Heading)
	})
}

// listItem parses an item in a bullet list: - ...
func listItem(p *Parser) {
	col := p.currentColumn()
	p.withNlModeColumn(AtNewlineRequireColumn, col, func(p *Parser) {
		m := p.marker()
		p.assert(ListMarker)
		markup(p, true, false, SyntaxSetOf(RightBracket, End))
		p.wrap(m, ListItem)
	})
}

// enumItem parses an item in an enumeration: + ... or 1. ...
func enumItem(p *Parser) {
	col := p.currentColumn()
	p.withNlModeColumn(AtNewlineRequireColumn, col, func(p *Parser) {
		m := p.marker()
		p.assert(EnumMarker)
		markup(p, true, false, SyntaxSetOf(RightBracket, End))
		p.wrap(m, EnumItem)
	})
}

// termItem parses an item in a term list: / Term: Details
func termItem(p *Parser) {
	col := p.currentColumn()
	p.withNlModeColumn(AtNewlineRequireColumn, col, func(p *Parser) {
		m := p.marker()
		p.withNlMode(AtNewlineStop, func(p *Parser) {
			p.assert(TermMarker)
			markup(p, false, false, SyntaxSetOf(Colon, RightBracket, End))
		})
		p.expect(Colon)
		markup(p, true, false, SyntaxSetOf(RightBracket, End))
		p.wrap(m, TermItem)
	})
}

// reference parses a reference: @target, @target[..]
func reference(p *Parser) {
	m := p.marker()
	p.assert(RefMarker)
	if p.directlyAt(LeftBracket) {
		contentBlock(p)
	}
	p.wrap(m, Ref)
}

// equation parses a mathematical equation: $x$, $ x^2 $
func equation(p *Parser) {
	m := p.marker()
	p.enterModes(ModeMath, AtNewlineContinue, func(p *Parser) {
		p.assert(Dollar)
		math(p, SyntaxSetOf(Dollar, End))
		p.expectClosingDelimiter(m, Dollar)
	})
	p.wrap(m, Equation)
}

// Math parsing functions

// math parses the contents of a mathematical equation.
func math(p *Parser, stopSet SyntaxSet) {
	m := p.marker()
	mathExprs(p, stopSet)
	p.wrap(m, Math)
}

// mathExprs parses a sequence of math expressions.
func mathExprs(p *Parser, stopSet SyntaxSet) int {
	if !p.checkDepthUntil(stopSet) {
		return 1
	}

	count := 0
	for !p.atSet(stopSet) {
		if p.atSet(MathExprSet()) {
			mathExpr(p)
		} else {
			p.unexpected()
		}
		count++
	}
	return count
}

// mathExpr parses a single math expression.
func mathExpr(p *Parser) {
	mathExprPrec(p, 0, SyntaxSet{})
}

// mathExprPrec parses a math expression with at least the given precedence.
func mathExprPrec(p *Parser, minPrec int, stopSet SyntaxSet) {
	if !p.increaseDepth() {
		return
	}
	defer p.decreaseDepth()

	m := p.marker()
	continuable := false

	switch p.current() {
	case Hash:
		embeddedCodeExpr(p)
	case MathIdent, FieldAccess:
		continuable = true
		p.eat()
		if mathFuncPrec >= minPrec && p.directlyAt(LeftParen) {
			mathArgs(p)
			p.wrap(m, FuncCall)
			continuable = false
		}
	case LeftBrace, LeftParen:
		mathDelimited(p)
	case Dot, Bang, Comma, Semicolon, RightBrace, RightParen:
		p.convertAndEat(MathText)
	case MathText:
		continuable = isMathAlphabetic(p.currentText())
		p.eat()
	case Linebreak, MathAlignPoint, MathShorthand:
		p.eat()
	case MathPrimes, Escape, Str:
		continuable = true
		p.eat()
	case Root:
		p.eat()
		m2 := p.marker()
		mathExprPrec(p, mathRootPrec, SyntaxSet{})
		mathUnparen(p, m2)
		p.wrap(m, MathRoot)
	default:
		p.expected("expression")
	}

	// Maybe recognize an implicit function call
	if continuable && mathFuncPrec >= minPrec && !p.hadTrivia() && p.atSet(SyntaxSetOf(LeftBrace, LeftParen)) {
		mathDelimited(p)
		p.wrap(m, Math)
	}

	// Parse infix and postfix operators
	for !p.atSet(stopSet) {
		opKind := p.current()
		hadTrivia := p.hadTrivia()
		wrapper, infixAssoc, prec := mathOp(opKind, hadTrivia)
		if wrapper == End || prec < minPrec {
			break
		}

		// Eat the operator
		if opKind == Bang {
			p.convertAndEat(MathText)
		} else {
			p.eat()
		}

		// Slash removes parens from its left operand
		if wrapper == MathFrac {
			mathUnparen(p, m)
		}

		// Parse the operator's right operand
		if infixAssoc != AssocNone {
			nextPrec := prec
			if infixAssoc == AssocLeft {
				nextPrec = prec + 1
			}
			mRhs := p.marker()
			mathExprPrec(p, nextPrec, SyntaxSet{})
			mathUnparen(p, mRhs)
		}

		p.wrap(m, wrapper)
	}
}

const (
	mathFuncPrec = 2
	mathRootPrec = 2
)

// Assoc represents operator associativity.
type Assoc int

const (
	AssocNone Assoc = iota
	AssocLeft
	AssocRight
)

// mathOp returns the wrapper kind, associativity, and precedence for math operators.
func mathOp(kind SyntaxKind, hadTrivia bool) (SyntaxKind, Assoc, int) {
	switch kind {
	case Slash:
		return MathFrac, AssocLeft, 1
	case Underscore:
		return MathAttach, AssocRight, 2
	case Hat:
		return MathAttach, AssocRight, 2
	case MathPrimes:
		if !hadTrivia {
			return MathAttach, AssocNone, 2
		}
	case Bang:
		if !hadTrivia {
			return MathAttach, AssocNone, 2
		}
	}
	return End, AssocNone, 0
}

// mathUnparen removes parentheses from a node if it's a parenthesized group.
func mathUnparen(p *Parser, m marker) {
	// TODO: Implement paren removal logic
}

// mathDelimited parses delimited math content.
func mathDelimited(p *Parser) {
	m := p.marker()
	open := p.current()
	p.eat()

	var close SyntaxKind
	switch open {
	case LeftParen:
		close = RightParen
	case LeftBrace:
		close = RightBrace
	default:
		close = End
	}

	mathExprs(p, SyntaxSetOf(close, End))
	p.expectClosingDelimiter(m, close)
	p.wrap(m, Math)
}

// mathArgs parses function arguments in math mode.
func mathArgs(p *Parser) {
	m := p.marker()
	p.assert(LeftParen)
	mathExprs(p, SyntaxSetOf(RightParen, End))
	p.expectClosingDelimiter(m, RightParen)
	p.wrap(m, Args)
}

// isMathAlphabetic returns whether text is alphabetic for math continuability.
func isMathAlphabetic(text string) bool {
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}

// MathExprSet returns the set of syntax kinds that can start a math expression.
func MathExprSet() SyntaxSet {
	return MATHEXPR
}

// Code parsing functions

// codeExprs parses a sequence of code expressions.
func codeExprs(p *Parser, stopSet SyntaxSet) {
	if !p.checkDepthUntil(stopSet) {
		return
	}

	for !p.atSet(stopSet) {
		codeExpr(p)
	}
}

// codeExpr parses a single code expression.
func codeExpr(p *Parser) {
	if !p.increaseDepth() {
		return
	}
	defer p.decreaseDepth()

	// TODO: Full code expression parsing
	// For now, just eat tokens
	p.eat()
}

// embeddedCodeExpr parses embedded code in markup/math: #expr
func embeddedCodeExpr(p *Parser) {
	m := p.marker()
	p.assert(Hash)
	p.enterModes(ModeCode, AtNewlineContextualContinue, func(p *Parser) {
		// TODO: Parse code expression
		if !p.end() {
			codeExpr(p)
		}
	})
	// Don't wrap if nothing was parsed
	if int(p.beforeTrivia()) > int(m)+1 {
		p.wrap(m, Code)
	}
}

// contentBlock parses a content block: [...]
func contentBlock(p *Parser) {
	m := p.marker()
	p.assert(LeftBracket)
	p.enterModes(ModeMarkup, AtNewlineContinue, func(p *Parser) {
		markupExprs(p, true, SyntaxSetOf(RightBracket, End))
	})
	p.expectClosingDelimiter(m, RightBracket)
	p.wrap(m, ContentBlock)
}
