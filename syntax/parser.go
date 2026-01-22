package syntax

import (
	"gotypst2/timing"
	"gotypst2/utils"
	"unicode"
)

// Maximum nesting depth to prevent stack overflow.
const maxDepth = 256

// Parse parses a source file as top-level markup.
func Parse(text string) *SyntaxNode {
	scope := (timing.TimingScope{}).New("parse")
	defer scope.End()
	p := newParser(text, 0, ModeMarkup)
	markupExprs(p, true, SyntaxSetOf(End))
	return p.finishInto(Markup)
}

// ParseCode parses top-level code.
func ParseCode(text string) *SyntaxNode {
	scope := (timing.TimingScope{}).New("parse code")
	defer scope.End()
	p := newParser(text, 0, ModeCode)
	codeExprs(p, SyntaxSetOf(End))
	return p.finishInto(Code)
}

// ParseMath parses top-level math.
func ParseMath(text string) *SyntaxNode {
	scope := (timing.TimingScope{}).New("parse math")
	defer scope.End()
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

// peekNextKind returns the kind of the next token without consuming it.
func (p *Parser) peekNextKind() SyntaxKind {
	// Clone the lexer to peek ahead
	savedLexer := p.lexer.Clone()
	// Lex the next token
	kind, _ := savedLexer.Next()
	return kind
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

// eatAndGet eats the current token and returns the node.
func (p *Parser) eatAndGet() *SyntaxNode {
	node := p.tok.node
	p.eat()
	return node
}

// nodeAt returns the node at the given marker position.
func (p *Parser) nodeAt(m marker) *SyntaxNode {
	return p.nodes[m]
}

// expectedAt produces an "expected X" error at a specific marker position.
func (p *Parser) expectedAt(m marker, what string) {
	p.balanced = false
	errNode := SyntaxNode{}.Error(NewSyntaxError("expected "+what), "")
	idx := int(m)
	p.nodes = append(p.nodes[:idx], append([]*SyntaxNode{errNode}, p.nodes[idx:]...)...)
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
	runes := []rune(text)
	if len(runes) == 1 {
		c := runes[0]
		if unicode.IsLetter(c) {
			return true
		}
		if mc := utils.DefaultMathClass(c); mc != nil && *mc == utils.MathClassAlphabetic {
			return true
		}
		return false
	}
	for _, r := range runes {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return len(runes) > 0
}

// MathExprSet returns the set of syntax kinds that can start a math expression.
func MathExprSet() SyntaxSet {
	return MATHEXPR
}

// Code parsing functions

// code wraps code expressions in a Code node.
func code(p *Parser, stopSet SyntaxSet) {
	m := p.marker()
	codeExprs(p, stopSet)
	p.wrap(m, Code)
}

// codeExprs parses a sequence of code expressions.
func codeExprs(p *Parser, stopSet SyntaxSet) {
	if !p.checkDepthUntil(stopSet) {
		return
	}

	for !p.atSet(stopSet) {
		p.withNlMode(AtNewlineContextualContinue, func(p *Parser) {
			if !p.atSet(CODEEXPR) {
				p.unexpected()
				return
			}
			codeExpr(p)
			if !p.atSet(stopSet) && !p.eatIf(Semicolon) {
				p.expected("semicolon or line break")
				if p.at(Label) {
					p.hint("labels can only be applied in markup mode")
					p.hint("try wrapping your code in a markup block (`[ ]`)")
				}
			}
		})
	}
}

// codeExpr parses a single code expression.
func codeExpr(p *Parser) {
	codeExprPrec(p, false, 0)
}

// codeExprPrec parses a code expression with at least the given precedence.
func codeExprPrec(p *Parser, atomic bool, minPrec uint8) {
	if !p.increaseDepth() {
		return
	}
	defer p.decreaseDepth()

	m := p.marker()
	if !atomic && p.atSet(UNARYOP) {
		op := UnOp(0).FromKind(p.current())
		p.eat()
		codeExprPrec(p, atomic, op.Precedence())
		p.wrap(m, Unary)
	} else {
		codePrimary(p, atomic)
	}

	for {
		if p.directlyAt(LeftParen) || p.directlyAt(LeftBracket) {
			args(p)
			p.wrap(m, FuncCall)
			continue
		}

		// Check for field or method access: need . followed by Ident
		atFieldOrMethod := p.directlyAt(Dot) && p.peekNextKind() == Ident

		if atomic && !atFieldOrMethod {
			break
		}

		if p.eatIf(Dot) {
			p.expect(Ident)
			p.wrap(m, FieldAccess)
			continue
		}

		var binop *BinOp
		if p.atSet(BINARYOP) {
			op := BinOp(0).FromKind(p.current())
			binop = &op
		} else if minPrec <= BinOpNotIn.Precedence() && p.eatIf(Not) {
			if p.at(In) {
				op := BinOpNotIn
				binop = &op
			} else {
				p.expected("keyword `in`")
				break
			}
		}

		if binop != nil {
			prec := binop.Precedence()
			if prec < minPrec {
				break
			}

			if binop.Assoc() == AssocLeft {
				prec++
			}

			p.eat()
			codeExprPrec(p, false, prec)
			p.wrap(m, Binary)
			continue
		}

		break
	}
}

// codePrimary parses a primary in a code expression.
func codePrimary(p *Parser, atomic bool) {
	m := p.marker()
	switch p.current() {
	case Ident:
		p.eat()
		if !atomic && p.at(Arrow) {
			p.wrap(m, Params)
			p.assert(Arrow)
			codeExpr(p)
			p.wrap(m, Closure)
		}
	case Underscore:
		if atomic {
			p.expected("expression")
			return
		}
		p.eat()
		if p.at(Arrow) {
			p.wrap(m, Params)
			p.eat()
			codeExpr(p)
			p.wrap(m, Closure)
		} else if p.eatIf(Eq) {
			codeExpr(p)
			p.wrap(m, DestructAssignment)
		} else {
			p.nodeAt(m).Expected("expression")
		}
	case LeftBrace:
		codeBlock(p)
	case LeftBracket:
		contentBlock(p)
	case LeftParen:
		exprWithParen(p, atomic)
	case Dollar:
		equation(p)
	case Let:
		letBinding(p)
	case Set:
		setRule(p)
	case Show:
		showRule(p)
	case Context:
		contextual(p, atomic)
	case If:
		conditional(p)
	case While:
		whileLoop(p)
	case For:
		forLoop(p)
	case Import:
		moduleImport(p)
	case Include:
		moduleInclude(p)
	case Break:
		breakStmt(p)
	case Continue:
		continueStmt(p)
	case Return:
		returnStmt(p)
	case Raw:
		p.eat() // Raw is handled entirely in the Lexer.
	case None, Auto, Int, Float, Bool, Numeric, Str, Label:
		p.eat()
	default:
		p.expected("expression")
	}
}

// embeddedCodeExpr parses embedded code in markup/math: #expr
func embeddedCodeExpr(p *Parser) {
	p.enterModes(ModeCode, AtNewlineStop, func(p *Parser) {
		p.assert(Hash)
		if p.hadTrivia() || p.end() {
			p.expected("expression")
			return
		}

		stmt := p.atSet(STMT)
		at := p.atSet(ATOMICCODEEXPR)
		codeExprPrec(p, true, 0)

		// Consume error for things like `#12p` or `#"abc\"`.
		if !at {
			p.unexpected()
		}

		semi := (stmt || p.directlyAt(Semicolon)) && p.eatIf(Semicolon)

		if stmt && !semi && !p.end() && !p.at(RightBracket) {
			p.expected("semicolon or line break")
		}
	})
}

// block parses a content or code block.
func block(p *Parser) {
	switch p.current() {
	case LeftBracket:
		contentBlock(p)
	case LeftBrace:
		codeBlock(p)
	default:
		p.expected("block")
	}
}

// codeBlock parses a code block: { let x = 1; x + 2 }
func codeBlock(p *Parser) {
	m := p.marker()
	p.enterModes(ModeCode, AtNewlineContinue, func(p *Parser) {
		p.assert(LeftBrace)
		code(p, SyntaxSetOf(RightBrace, RightBracket, RightParen, End))
		p.expectClosingDelimiter(m, RightBrace)
	})
	p.wrap(m, CodeBlock)
}

// contentBlock parses a content block: [*Hi* there!]
func contentBlock(p *Parser) {
	m := p.marker()
	p.enterModes(ModeMarkup, AtNewlineContinue, func(p *Parser) {
		p.assert(LeftBracket)
		markup(p, true, true, SyntaxSetOf(RightBracket, End))
		p.expectClosingDelimiter(m, RightBracket)
	})
	p.wrap(m, ContentBlock)
}

// letBinding parses a let binding: let x = 1
func letBinding(p *Parser) {
	m := p.marker()
	p.assert(Let)

	m2 := p.marker()
	closure := false
	other := false

	if p.eatIf(Ident) {
		if p.directlyAt(LeftParen) {
			params(p)
			closure = true
		}
	} else {
		pattern(p, false, make(map[string]bool), "")
		other = true
	}

	if closure || other {
		if p.expect(Eq) {
			codeExpr(p)
		}
	} else {
		if p.eatIf(Eq) {
			codeExpr(p)
		}
	}

	if closure {
		p.wrap(m2, Closure)
	}

	p.wrap(m, LetBinding)
}

// setRule parses a set rule: set text(...)
func setRule(p *Parser) {
	m := p.marker()
	p.assert(Set)

	m2 := p.marker()
	p.expect(Ident)
	for p.eatIf(Dot) {
		p.expect(Ident)
		p.wrap(m2, FieldAccess)
	}

	args(p)
	if p.eatIf(If) {
		codeExpr(p)
	}
	p.wrap(m, SetRule)
}

// showRule parses a show rule: show heading: it => emph(it.body)
func showRule(p *Parser) {
	m := p.marker()
	p.assert(Show)
	m2 := p.beforeTrivia()

	if !p.at(Colon) {
		codeExpr(p)
	}

	if p.eatIf(Colon) {
		codeExpr(p)
	} else {
		p.expectedAt(m2, "colon")
	}

	p.wrap(m, ShowRule)
}

// contextual parses a contextual expression: context text.lang
func contextual(p *Parser, atomic bool) {
	m := p.marker()
	p.assert(Context)
	codeExprPrec(p, atomic, 0)
	p.wrap(m, Contextual)
}

// conditional parses an if-else conditional: if x { y } else { z }
func conditional(p *Parser) {
	m := p.marker()
	p.assert(If)
	codeExpr(p)
	block(p)
	if p.eatIf(Else) {
		if p.at(If) {
			conditional(p)
		} else {
			block(p)
		}
	}
	p.wrap(m, Conditional)
}

// whileLoop parses a while loop: while x { y }
func whileLoop(p *Parser) {
	m := p.marker()
	p.assert(While)
	codeExpr(p)
	block(p)
	p.wrap(m, WhileLoop)
}

// forLoop parses a for loop: for x in y { z }
func forLoop(p *Parser) {
	m := p.marker()
	p.assert(For)

	seen := make(map[string]bool)
	pattern(p, false, seen, "")

	if p.at(Comma) {
		node := p.eatAndGet()
		node.Unexpected()
		node.Hint("destructuring patterns must be wrapped in parentheses")
		if p.atSet(PATTERN) {
			pattern(p, false, seen, "")
		}
	}

	p.expect(In)
	codeExpr(p)
	block(p)
	p.wrap(m, ForLoop)
}

// moduleImport parses a module import: import "utils.typ": a, b, c
func moduleImport(p *Parser) {
	m := p.marker()
	p.assert(Import)
	codeExpr(p)
	if p.eatIf(As) {
		// Allow renaming a full module import.
		p.expect(Ident)
	}

	if p.eatIf(Colon) {
		if p.at(LeftParen) {
			p.withNlMode(AtNewlineContinue, func(p *Parser) {
				m2 := p.marker()
				p.assert(LeftParen)
				importItems(p)
				p.expectClosingDelimiter(m2, RightParen)
			})
		} else if !p.eatIf(Star) {
			importItems(p)
		}
	}

	p.wrap(m, ModuleImport)
}

// importItems parses items to import from a module: a, b, c
func importItems(p *Parser) {
	m := p.marker()
	for !p.current().IsTerminator() {
		itemMarker := p.marker()
		if !p.eatIf(Ident) {
			p.unexpected()
		}

		// Nested import path: a.b.c
		for p.eatIf(Dot) {
			p.expect(Ident)
		}

		p.wrap(itemMarker, ImportItemPath)

		// Rename imported item.
		if p.eatIf(As) {
			p.expect(Ident)
			p.wrap(itemMarker, RenamedImportItem)
		}

		if !p.current().IsTerminator() {
			p.expect(Comma)
		}
	}

	p.wrap(m, ImportItems)
}

// moduleInclude parses a module include: include "chapter1.typ"
func moduleInclude(p *Parser) {
	m := p.marker()
	p.assert(Include)
	codeExpr(p)
	p.wrap(m, ModuleInclude)
}

// breakStmt parses a break from a loop: break
func breakStmt(p *Parser) {
	m := p.marker()
	p.assert(Break)
	p.wrap(m, LoopBreak)
}

// continueStmt parses a continue in a loop: continue
func continueStmt(p *Parser) {
	m := p.marker()
	p.assert(Continue)
	p.wrap(m, LoopContinue)
}

// returnStmt parses a return from a function: return, return x + 1
func returnStmt(p *Parser) {
	m := p.marker()
	p.assert(Return)
	if p.atSet(CODEEXPR) {
		codeExpr(p)
	}
	p.wrap(m, FuncReturn)
}

// exprWithParen parses an expression that starts with a parenthesis.
func exprWithParen(p *Parser, atomic bool) {
	if atomic {
		// Atomic expressions aren't modified by operators that follow them,
		// so our first guess of array/dict will be correct.
		parenthesizedOrArrayOrDict(p)
		return
	}

	// For non-atomic, we may need to backtrack if it turns out to be a closure
	// or destructuring assignment. For simplicity, we parse as array/dict first
	// and then check what follows.
	// TODO: Implement memoization for backtracking like Rust does
	m := p.marker()
	kind := parenthesizedOrArrayOrDict(p)

	if p.at(Arrow) {
		// Need to reparse as params - for now, convert to closure
		// This is a simplified version; full implementation needs backtracking
		p.wrap(m, Params)
		p.assert(Arrow)
		codeExpr(p)
		p.wrap(m, Closure)
	} else if p.at(Eq) && kind != Parenthesized {
		// Need to reparse as destructuring
		p.assert(Eq)
		codeExpr(p)
		p.wrap(m, DestructAssignment)
	}
}

// groupState tracks state during array/dictionary parsing.
type groupState struct {
	count          int
	maybeJustParen bool
	kind           *SyntaxKind
	seen           map[string]bool
}

// parenthesizedOrArrayOrDict parses a parenthesized expression, array, or dictionary.
func parenthesizedOrArrayOrDict(p *Parser) SyntaxKind {
	state := groupState{
		count:          0,
		maybeJustParen: true,
		kind:           nil,
		seen:           make(map[string]bool),
	}

	m := p.marker()
	p.withNlMode(AtNewlineContinue, func(p *Parser) {
		p.assert(LeftParen)
		if p.eatIf(Colon) {
			kind := Dict
			state.kind = &kind
		}

		for !p.current().IsTerminator() {
			if !p.atSet(ARRAYORDICTITEM) {
				p.unexpected()
				continue
			}

			arrayOrDictItem(p, &state)
			state.count++

			if !p.current().IsTerminator() && p.expect(Comma) {
				state.maybeJustParen = false
			}
		}

		p.expectClosingDelimiter(m, RightParen)
	})

	var kind SyntaxKind
	if state.maybeJustParen && state.count == 1 {
		kind = Parenthesized
	} else if state.kind != nil {
		kind = *state.kind
	} else {
		kind = Array
	}

	p.wrap(m, kind)
	return kind
}

// arrayOrDictItem parses a single item in an array or dictionary.
func arrayOrDictItem(p *Parser, state *groupState) {
	m := p.marker()

	if p.eatIf(Dots) {
		// Parse a spread item: ..item
		codeExpr(p)
		p.wrap(m, Spread)
		state.maybeJustParen = false
		return
	}

	codeExpr(p)

	if p.eatIf(Colon) {
		// Parse a named/keyed pair: name: item or "key": item
		codeExpr(p)

		node := p.nodeAt(m)
		var pairKind SyntaxKind
		if node.Kind() == Ident {
			pairKind = Named
		} else {
			pairKind = Keyed
		}

		p.wrap(m, pairKind)
		state.maybeJustParen = false

		if state.kind != nil && *state.kind == Array {
			p.nodeAt(m).Expected("expression")
		} else {
			kind := Dict
			state.kind = &kind
		}
	} else {
		// Positional item
		if state.kind != nil && *state.kind == Dict {
			p.nodeAt(m).Expected("named or keyed pair")
		} else {
			kind := Array
			state.kind = &kind
		}
	}
}

// args parses a function call's argument list: (12pt, y)
func args(p *Parser) {
	if !p.directlyAt(LeftParen) && !p.directlyAt(LeftBracket) {
		p.expected("argument list")
		if p.at(LeftParen) || p.at(LeftBracket) {
			p.hint("there may not be any spaces before the argument list")
		}
	}

	m := p.marker()
	if p.at(LeftParen) {
		m2 := p.marker()
		p.withNlMode(AtNewlineContinue, func(p *Parser) {
			p.assert(LeftParen)

			seen := make(map[string]bool)
			for !p.current().IsTerminator() {
				if !p.atSet(ARG) {
					p.unexpected()
					continue
				}

				arg(p, seen)

				if !p.current().IsTerminator() {
					p.expect(Comma)
				}
			}

			p.expectClosingDelimiter(m2, RightParen)
		})
	}

	for p.directlyAt(LeftBracket) {
		contentBlock(p)
	}

	p.wrap(m, Args)
}

// arg parses a single argument in an argument list.
func arg(p *Parser, seen map[string]bool) {
	m := p.marker()

	// Parse a spread argument: ..args
	if p.eatIf(Dots) {
		codeExpr(p)
		p.wrap(m, Spread)
		return
	}

	// Parse a normal positional argument or an argument name.
	wasAtExpr := p.atSet(CODEEXPR)
	text := p.currentText()
	codeExpr(p)

	// Parse a named argument: thickness: 12pt
	if p.eatIf(Colon) {
		// Recover from bad argument name.
		if wasAtExpr {
			if p.nodeAt(m).Kind() != Ident {
				p.nodeAt(m).Expected("identifier")
			} else if seen[text] {
				p.nodeAt(m).ConvertToError("duplicate argument: " + text)
			} else {
				seen[text] = true
			}
		}

		codeExpr(p)
		p.wrap(m, Named)
	}
}

// params parses a closure's parameters: (x, y)
func params(p *Parser) {
	m := p.marker()
	p.withNlMode(AtNewlineContinue, func(p *Parser) {
		p.assert(LeftParen)

		seen := make(map[string]bool)
		sink := false

		for !p.current().IsTerminator() {
			if !p.atSet(PARAM) {
				p.unexpected()
				continue
			}

			param(p, seen, &sink)

			if !p.current().IsTerminator() {
				p.expect(Comma)
			}
		}

		p.expectClosingDelimiter(m, RightParen)
	})
	p.wrap(m, Params)
}

// param parses a single parameter in a parameter list.
func param(p *Parser, seen map[string]bool, sink *bool) {
	m := p.marker()

	// Parse argument sink: ..sink
	if p.eatIf(Dots) {
		if p.atSet(PATTERNLEAF) {
			patternLeaf(p, false, seen, "parameter")
		}
		p.wrap(m, Spread)
		if *sink {
			p.nodeAt(m).ConvertToError("only one argument sink is allowed")
		}
		*sink = true
		return
	}

	// Parse a normal positional parameter or a parameter name.
	wasAtPat := p.atSet(PATTERN)
	pattern(p, false, seen, "parameter")

	// Parse a named parameter: thickness: 12pt
	if p.eatIf(Colon) {
		// Recover from bad parameter name.
		if wasAtPat && p.nodeAt(m).Kind() != Ident {
			p.nodeAt(m).Expected("identifier")
		}

		codeExpr(p)
		p.wrap(m, Named)
	}
}

// pattern parses a binding or reassignment pattern.
func pattern(p *Parser, reassignment bool, seen map[string]bool, dupe string) {
	if !p.increaseDepth() {
		return
	}
	defer p.decreaseDepth()

	switch p.current() {
	case Underscore:
		p.eat()
	case LeftParen:
		destructuringOrParenthesized(p, reassignment, seen)
	default:
		patternLeaf(p, reassignment, seen, dupe)
	}
}

// destructuringOrParenthesized parses a destructuring pattern or just a parenthesized pattern.
func destructuringOrParenthesized(p *Parser, reassignment bool, seen map[string]bool) {
	sink := false
	count := 0
	maybeJustParens := true

	m := p.marker()
	p.withNlMode(AtNewlineContinue, func(p *Parser) {
		p.assert(LeftParen)

		for !p.current().IsTerminator() {
			if !p.atSet(DESTRUCTURINGITEM) {
				p.unexpected()
				continue
			}

			destructuringItem(p, reassignment, seen, &maybeJustParens, &sink)
			count++

			if !p.current().IsTerminator() && p.expect(Comma) {
				maybeJustParens = false
			}
		}

		p.expectClosingDelimiter(m, RightParen)
	})

	if maybeJustParens && count == 1 && !sink {
		p.wrap(m, Parenthesized)
	} else {
		p.wrap(m, Destructuring)
	}
}

// destructuringItem parses an item in a destructuring pattern.
func destructuringItem(p *Parser, reassignment bool, seen map[string]bool, maybeJustParens *bool, sink *bool) {
	m := p.marker()

	// Parse destructuring sink: ..rest
	if p.eatIf(Dots) {
		if p.atSet(PATTERNLEAF) {
			patternLeaf(p, reassignment, seen, "")
		}
		p.wrap(m, Spread)
		if *sink {
			p.nodeAt(m).ConvertToError("only one destructuring sink is allowed")
		}
		*sink = true
		return
	}

	// Parse a normal positional pattern or a destructuring key.
	wasAtPat := p.atSet(PATTERN)

	// Check if this is a named destructuring item (ident followed by colon)
	if p.eatIf(Ident) && p.at(Colon) {
		// This is a named item
	} else {
		// Not a named item, need to parse full pattern
		// We already ate the ident, so we need to check if it was an ident
		// If we ate something, it's now in the nodes - just continue
		if !wasAtPat || p.nodeAt(m) == nil {
			pattern(p, reassignment, seen, "")
		}
	}

	// Parse named destructuring item.
	if p.eatIf(Colon) {
		// Recover from bad named destructuring.
		if wasAtPat && p.nodeAt(m).Kind() != Ident {
			p.nodeAt(m).Expected("identifier")
		}

		pattern(p, reassignment, seen, "")
		p.wrap(m, Named)
		*maybeJustParens = false
	}
}

// patternLeaf parses a leaf in a pattern - either an identifier or an expression.
func patternLeaf(p *Parser, reassignment bool, seen map[string]bool, dupe string) {
	if p.current().IsKeyword() {
		p.eatAndGet().Expected("pattern")
		return
	} else if !p.atSet(PATTERNLEAF) {
		p.expected("pattern")
		return
	}

	m := p.marker()
	text := p.currentText()

	// We parse an atomic expression even though we only want an identifier for
	// better error recovery.
	codeExprPrec(p, true, 0)

	if !reassignment {
		node := p.nodeAt(m)
		if node.Kind() == Ident {
			if seen[text] {
				if dupe != "" {
					node.ConvertToError("duplicate " + dupe + ": " + text)
				} else {
					node.ConvertToError("duplicate binding: " + text)
				}
			} else {
				seen[text] = true
			}
		} else {
			node.Expected("pattern")
		}
	}
}

// reparseMarkup reparses a subsection of markup incrementally.
func reparseMarkup(
	text string,
	rangeStart, rangeEnd int,
	atStart *bool,
	nesting *int,
	topLevel bool,
) []*SyntaxNode {
	p := newParser(text, rangeStart, ModeMarkup)
	*atStart = *atStart || p.hadNewline()
	for !p.end() && p.currentStart() < rangeEnd {
		// If not top-level and at a new RightBracket, stop the reparse.
		if !topLevel && *nesting == 0 && p.at(RightBracket) {
			break
		}
		markupExpr(p, *atStart, nesting)
		*atStart = p.hadNewline()
	}
	if !p.balanced || p.currentStart() != rangeEnd {
		return nil
	}
	return p.finish()
}

// reparseBlock reparses a full content or code block.
func reparseBlock(text string, rangeStart, rangeEnd int) *SyntaxNode {
	p := newParser(text, rangeStart, ModeCode)
	if !p.at(LeftBracket) && !p.at(LeftBrace) {
		return nil
	}
	block(p)
	if p.balanced && p.prevEnd() == rangeEnd {
		nodes := p.finish()
		if len(nodes) > 0 {
			return nodes[0]
		}
	}
	return nil
}
