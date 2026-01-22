package syntax

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SyntaxMode represents the syntax mode of a portion of Typst code.
type SyntaxMode int

const (
	// ModeMarkup is text and markup, as in the top level.
	ModeMarkup SyntaxMode = iota
	// ModeMath is math atoms, operators, etc., as in equations.
	ModeMath
	// ModeCode is keywords, literals and operators, as after hashes.
	ModeCode
)

// Lexer is an iterator over a source code string which returns tokens.
type Lexer struct {
	s       *Scanner
	mode    SyntaxMode
	newline bool
	error   *SyntaxError
}

// NewLexer creates a new lexer with the given mode.
func NewLexer(text string, mode SyntaxMode) *Lexer {
	return &Lexer{
		s:       NewScanner(text),
		mode:    mode,
		newline: false,
		error:   nil,
	}
}

// New creates a new lexer (method form for portcheck compatibility).
func (Lexer) New(text string, mode SyntaxMode) *Lexer {
	return NewLexer(text, mode)
}

// Clone creates a copy of the lexer for peeking ahead.
func (l *Lexer) Clone() *Lexer {
	return &Lexer{
		s:       l.s.Clone(),
		mode:    l.mode,
		newline: l.newline,
		error:   l.error,
	}
}

// Mode returns the current lexing mode.
func (l *Lexer) Mode() SyntaxMode {
	return l.mode
}

// SetMode changes the lexing mode.
func (l *Lexer) SetMode(mode SyntaxMode) {
	l.mode = mode
}

// Cursor returns the index in the string at which the last token ends.
func (l *Lexer) Cursor() int {
	return l.s.cursor
}

// Jump jumps to the given index in the string.
func (l *Lexer) Jump(index int) {
	l.s.Jump(index)
}

// Newline returns whether the last token contained a newline.
func (l *Lexer) Newline() bool {
	return l.newline
}

// Column returns the number of characters until the most recent newline.
func (l *Lexer) Column(index int) int {
	s := l.s.Clone()
	s.Jump(index)
	before := s.Before()
	count := 0
	for i := len(before) - 1; i >= 0; {
		r, size := utf8.DecodeLastRuneInString(before[:i+1])
		if IsNewline(r) {
			break
		}
		count++
		i -= size
	}
	return count
}

// setError constructs a full-positioned syntax error.
func (l *Lexer) setError(message string) SyntaxKind {
	l.error = NewSyntaxError(message)
	return Error
}

// hint adds a hint to the current error if present.
func (l *Lexer) hint(message string) {
	if l.error != nil {
		l.error.Hints = append(l.error.Hints, message)
	}
}

// Next returns the next token in the text.
func (l *Lexer) Next() (SyntaxKind, *SyntaxNode) {
	l.error = nil
	start := l.s.cursor
	l.newline = false

	c, ok := l.s.Eat()
	if !ok {
		text := l.s.From(start)
		return End, SyntaxNode{}.Leaf(End, text)
	}

	var kind SyntaxKind
	var node *SyntaxNode

	if isSpace(c, l.mode) {
		kind = l.whitespace(start, c)
	} else if c == '#' && start == 0 && l.s.EatIf('!') {
		kind = l.shebang()
	} else if c == '/' && l.s.EatIf('/') {
		kind = l.lineComment()
	} else if c == '/' && l.s.EatIf('*') {
		kind = l.blockComment()
	} else if c == '*' && l.s.EatIf('/') {
		kind = l.setError("unexpected end of block comment")
		l.hint("consider escaping the `*` with a backslash or opening the block comment with `/*`")
	} else if c == '`' && l.mode != ModeMath {
		return l.raw()
	} else {
		switch l.mode {
		case ModeMarkup:
			kind = l.markup(start, c)
		case ModeMath:
			kind, node = l.math(start, c)
			if node != nil {
				return kind, node
			}
		case ModeCode:
			kind = l.code(start, c)
		}
	}

	text := l.s.From(start)
	if l.error != nil {
		node = SyntaxNode{}.Error(l.error, text)
	} else {
		node = SyntaxNode{}.Leaf(kind, text)
	}
	return kind, node
}

func (l *Lexer) whitespace(start int, c rune) SyntaxKind {
	l.s.EatWhile(func(r rune) bool { return isSpace(r, l.mode) })
	text := l.s.From(start)

	newlines := 0
	if c == ' ' && len(text) == 1 {
		newlines = 0
	} else {
		newlines = countNewlines(text)
	}

	l.newline = newlines > 0
	if l.mode == ModeMarkup && newlines >= 2 {
		return Parbreak
	}
	return Space
}

func (l *Lexer) shebang() SyntaxKind {
	l.s.EatUntil(IsNewline)
	return Shebang
}

func (l *Lexer) lineComment() SyntaxKind {
	l.s.EatUntil(IsNewline)
	return LineComment
}

func (l *Lexer) blockComment() SyntaxKind {
	state := '_'
	depth := 1

	for {
		c, ok := l.s.Eat()
		if !ok {
			break
		}

		switch {
		case state == '*' && c == '/':
			depth--
			if depth == 0 {
				return BlockComment
			}
			state = '_'
		case state == '/' && c == '*':
			depth++
			state = '_'
		default:
			state = c
		}
	}

	return BlockComment
}

// Markup mode lexing
func (l *Lexer) markup(start int, c rune) SyntaxKind {
	switch c {
	case '\\':
		return l.backslash()
	case 'h':
		if l.s.EatIfStr("ttp://") {
			return l.link()
		}
		if l.s.EatIfStr("ttps://") {
			return l.link()
		}
		return l.text()
	case '<':
		if l.s.At(isIDContinue) {
			return l.label()
		}
		return l.text()
	case '@':
		if l.s.At(isIDContinue) {
			return l.refMarker()
		}
		return l.text()
	case '.':
		if l.s.EatIfStr("..") {
			return Shorthand
		}
		return l.text()
	case '-':
		if l.s.EatIfStr("--") {
			return Shorthand
		}
		if l.s.EatIf('-') {
			return Shorthand
		}
		if l.s.EatIf('?') {
			return Shorthand
		}
		if l.s.At(unicode.IsDigit) {
			return Shorthand
		}
		if l.spaceOrEnd() {
			return ListMarker
		}
		return l.text()
	case '*':
		if !l.inWord() {
			return Star
		}
		return l.text()
	case '_':
		if !l.inWord() {
			return Underscore
		}
		return l.text()
	case '#':
		return Hash
	case '[':
		return LeftBracket
	case ']':
		return RightBracket
	case '\'':
		return SmartQuote
	case '"':
		return SmartQuote
	case '$':
		return Dollar
	case '~':
		return Shorthand
	case ':':
		return Colon
	case '=':
		l.s.EatWhile(func(r rune) bool { return r == '=' })
		if l.spaceOrEnd() {
			return HeadingMarker
		}
		return l.text()
	case '+':
		if l.spaceOrEnd() {
			return EnumMarker
		}
		return l.text()
	case '/':
		if l.spaceOrEnd() {
			return TermMarker
		}
		return l.text()
	}

	if c >= '0' && c <= '9' {
		return l.numbering(start)
	}

	return l.text()
}

func (l *Lexer) backslash() SyntaxKind {
	if l.s.EatIfStr("u{") {
		hex := l.s.EatWhile(isASCIIAlphanumeric)
		if !l.s.EatIf('}') {
			return l.setError("unclosed Unicode escape sequence")
		}

		if _, err := strconv.ParseInt(hex, 16, 32); err != nil {
			return l.setError(fmt.Sprintf("invalid Unicode codepoint: %s", hex))
		}

		return Escape
	}

	if l.s.Done() || l.s.At(unicode.IsSpace) {
		return Linebreak
	}

	l.s.Eat()
	return Escape
}

func (l *Lexer) raw() (SyntaxKind, *SyntaxNode) {
	start := l.s.cursor - 1

	// Determine number of opening backticks
	backticks := 1
	for l.s.EatIf('`') {
		backticks++
	}

	// Special case for ``
	if backticks == 2 {
		nodes := []*SyntaxNode{
			SyntaxNode{}.Leaf(RawDelim, "`"),
			SyntaxNode{}.Leaf(RawDelim, "`"),
		}
		return Raw, SyntaxNode{}.Inner(Raw, nodes)
	}

	// Find end of raw text
	found := 0
	for found < backticks {
		c, ok := l.s.Eat()
		if !ok {
			msg := NewSyntaxError("unclosed raw text")
			return Error, SyntaxNode{}.Error(msg, l.s.From(start))
		}
		if c == '`' {
			found++
		} else {
			found = 0
		}
	}
	end := l.s.cursor

	var nodes []*SyntaxNode
	prevStart := start

	pushRaw := func(kind SyntaxKind) {
		text := l.s.text[prevStart:l.s.cursor]
		if len(text) > 0 {
			nodes = append(nodes, SyntaxNode{}.Leaf(kind, text))
		}
		prevStart = l.s.cursor
	}

	// Opening delimiter
	l.s.Jump(start + backticks)
	pushRaw(RawDelim)

	if backticks >= 3 {
		l.blockyRaw(end-backticks, &nodes, &prevStart)
	} else {
		l.inlineRaw(end-backticks, &nodes, &prevStart)
	}

	// Closing delimiter
	l.s.Jump(end)
	pushRaw(RawDelim)

	return Raw, SyntaxNode{}.Inner(Raw, nodes)
}

func (l *Lexer) blockyRaw(innerEnd int, nodes *[]*SyntaxNode, prevStart *int) {
	pushRaw := func(kind SyntaxKind) {
		text := l.s.text[*prevStart:l.s.cursor]
		if len(text) > 0 {
			*nodes = append(*nodes, SyntaxNode{}.Leaf(kind, text))
		}
		*prevStart = l.s.cursor
	}

	// Language tag
	tagStart := l.s.cursor
	l.s.EatUntil(func(c rune) bool { return unicode.IsSpace(c) || c == '`' })
	if l.s.cursor > tagStart {
		pushRaw(RawLang)
	}

	// Get the lines between backticks
	remaining := l.s.text[l.s.cursor:innerEnd]
	lines := SplitNewlines(remaining)

	// Determine dedent level
	dedent := -1
	for i, line := range lines {
		if i == 0 {
			continue // Skip first line
		}
		if allWhitespace(line) && i != len(lines)-1 {
			continue
		}
		ws := countLeadingWhitespace(line)
		if dedent < 0 || ws < dedent {
			dedent = ws
		}
	}
	if dedent < 0 {
		dedent = 0
	}

	// Check if last line is all whitespace
	trimLastLine := len(lines) > 0 && allWhitespace(lines[len(lines)-1])
	if trimLastLine {
		lines = lines[:len(lines)-1]
	} else if len(lines) > 0 {
		// Trim trailing space if last line ends with backtick
		last := lines[len(lines)-1]
		if strings.HasSuffix(strings.TrimRight(last, " \t"), "`") {
			if strings.HasSuffix(last, " ") {
				lines[len(lines)-1] = last[:len(last)-1]
			}
		}
	}

	// Handle first line
	if len(lines) > 0 {
		firstLine := lines[0]
		if allWhitespace(firstLine) {
			l.s.cursor += len(firstLine)
		} else {
			lineEnd := l.s.cursor + len(firstLine)
			if l.s.EatIf(' ') {
				pushRaw(RawTrimmed)
			}
			l.s.Jump(lineEnd)
			pushRaw(Text)
		}
		lines = lines[1:]
	}

	// Add remaining lines
	for _, line := range lines {
		l.s.EatNewline()
		offset := min(dedent, countLeadingWhitespace(line))
		l.s.cursor += runeOffset(line, offset)
		pushRaw(RawTrimmed)
		l.s.cursor += len(line) - runeOffset(line, offset)
		pushRaw(Text)
	}

	// Add final trimmed
	if l.s.cursor < innerEnd {
		l.s.Jump(innerEnd)
		pushRaw(RawTrimmed)
	}
}

func (l *Lexer) inlineRaw(innerEnd int, nodes *[]*SyntaxNode, prevStart *int) {
	pushRaw := func(kind SyntaxKind) {
		text := l.s.text[*prevStart:l.s.cursor]
		if len(text) > 0 {
			*nodes = append(*nodes, SyntaxNode{}.Leaf(kind, text))
		}
		*prevStart = l.s.cursor
	}

	for l.s.cursor < innerEnd {
		if l.s.At(IsNewline) {
			pushRaw(Text)
			l.s.EatNewline()
			pushRaw(RawTrimmed)
			continue
		}
		l.s.Eat()
	}
	pushRaw(Text)
}

func (l *Lexer) link() SyntaxKind {
	link, balanced := LinkPrefix(l.s.After())
	l.s.cursor += len(link)

	if !balanced {
		return l.setError("automatic links cannot contain unbalanced brackets, use the `link` function instead")
	}

	return Link
}

func (l *Lexer) numbering(start int) SyntaxKind {
	l.s.EatWhile(isASCIIDigit)

	read := l.s.From(start)
	if l.s.EatIf('.') && l.spaceOrEnd() {
		if _, err := strconv.ParseUint(read, 10, 64); err == nil {
			return EnumMarker
		}
	}

	return l.text()
}

func (l *Lexer) refMarker() SyntaxKind {
	l.s.EatWhile(isValidInLabelLiteral)

	// Don't include trailing characters likely to be part of text
	for {
		c := l.s.Scout(-1)
		if c != '.' && c != ':' {
			break
		}
		l.s.Uneat()
	}

	return RefMarker
}

func (l *Lexer) label() SyntaxKind {
	labelText := l.s.EatWhile(isValidInLabelLiteral)
	if labelText == "" {
		return l.setError("label cannot be empty")
	}

	if !l.s.EatIf('>') {
		return l.setError("unclosed label")
	}

	return Label
}

func (l *Lexer) text() SyntaxKind {
	special := map[rune]bool{
		' ': true, '\t': true, '\n': true, '\x0b': true, '\x0c': true, '\r': true,
		'\\': true, '/': true, '[': true, ']': true, '~': true, '-': true,
		'.': true, '\'': true, '"': true, '*': true, '_': true, ':': true,
		'h': true, '`': true, '$': true, '<': true, '>': true, '@': true, '#': true,
	}

	for {
		l.s.EatUntil(func(c rune) bool {
			if special[c] {
				return true
			}
			return unicode.IsSpace(c)
		})

		s := l.s.Clone()
		c, ok := s.Eat()
		if !ok {
			break
		}

		cont := false
		switch c {
		case ' ':
			if s.At(unicode.IsLetter) || s.At(unicode.IsDigit) {
				cont = true
			}
		case '/':
			if !s.At(func(r rune) bool { return r == '/' || r == '*' }) {
				cont = true
			}
		case '-':
			if !s.At(func(r rune) bool { return r == '-' || r == '?' }) {
				cont = true
			}
		case '.':
			if !s.AtStr("..") {
				cont = true
			}
		case 'h':
			if !s.AtStr("ttp://") && !s.AtStr("ttps://") {
				cont = true
			}
		case '@':
			if !s.At(isValidInLabelLiteral) {
				cont = true
			}
		}

		if !cont {
			break
		}
		l.s = s
	}

	return Text
}

func (l *Lexer) inWord() bool {
	wordy := func(c rune) bool {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) {
			return false
		}
		// Exclude CJK scripts
		if unicode.Is(unicode.Han, c) ||
			unicode.Is(unicode.Hiragana, c) ||
			unicode.Is(unicode.Katakana, c) ||
			unicode.Is(unicode.Hangul, c) {
			return false
		}
		return true
	}
	prev := l.s.Scout(-2)
	next := l.s.Peek()
	return wordy(prev) && wordy(next)
}

func (l *Lexer) spaceOrEnd() bool {
	return l.s.Done() ||
		l.s.At(unicode.IsSpace) ||
		l.s.AtStr("//") ||
		l.s.AtStr("/*")
}

// Math mode lexing
func (l *Lexer) math(start int, c rune) (SyntaxKind, *SyntaxNode) {
	switch c {
	case '\\':
		return l.backslash(), nil
	case '"':
		return l.str(), nil
	case '-':
		if l.s.EatIfStr(">>") {
			return MathShorthand, nil
		}
		if l.s.EatIf('>') {
			return MathShorthand, nil
		}
		if l.s.EatIfStr("->") {
			return MathShorthand, nil
		}
		return MathShorthand, nil
	case ':':
		if l.s.EatIf('=') {
			return MathShorthand, nil
		}
		if l.s.EatIfStr(":=") {
			return MathShorthand, nil
		}
		return Colon, nil
	case '!':
		if l.s.EatIf('=') {
			return MathShorthand, nil
		}
		return Bang, nil
	case '.':
		if l.s.EatIfStr("..") {
			return MathShorthand, nil
		}
		return Dot, nil
	case '<':
		shorthands := []string{"==>", "-->", "--", "-<", "->", "<-", "<<", "=>", "==", "~~", "=", "<", "-", "~"}
		for _, sh := range shorthands {
			if l.s.EatIfStr(sh) {
				return MathShorthand, nil
			}
		}
		return Lt, nil
	case '>':
		if l.s.EatIfStr("->") || l.s.EatIfStr(">>") {
			return MathShorthand, nil
		}
		if l.s.EatIf('=') || l.s.EatIf('>') {
			return MathShorthand, nil
		}
		return Gt, nil
	case '=':
		if l.s.EatIfStr("=>") || l.s.EatIf('>') || l.s.EatIf(':') {
			return MathShorthand, nil
		}
		return Eq, nil
	case '|':
		if l.s.EatIfStr("->") || l.s.EatIfStr("=>") || l.s.EatIf('|') {
			return MathShorthand, nil
		}
		if l.s.EatIf(']') {
			return RightBrace, nil
		}
		return MathText, nil
	case '~':
		if l.s.EatIfStr("~>") || l.s.EatIf('>') {
			return MathShorthand, nil
		}
		return MathShorthand, nil
	case '*':
		return MathShorthand, nil
	case ',':
		return Comma, nil
	case ';':
		return Semicolon, nil
	case '#':
		return Hash, nil
	case '_':
		return Underscore, nil
	case '$':
		return Dollar, nil
	case '/':
		return Slash, nil
	case '^':
		return Hat, nil
	case '&':
		return MathAlignPoint, nil
	case '√', '∛', '∜':
		return Root, nil
	case '\'':
		l.s.EatWhile(func(r rune) bool { return r == '\'' })
		return MathPrimes, nil
	case '(':
		return LeftParen, nil
	case ')':
		return RightParen, nil
	case '[':
		if l.s.EatIf('|') {
			return LeftBrace, nil
		}
		return LeftBracket, nil
	case ']':
		return RightBracket, nil
	case '{':
		return LeftBrace, nil
	case '}':
		return RightBrace, nil
	}

	// Check for opening/closing delimiters
	if isOpeningDelimiter(c) {
		return LeftBrace, nil
	}
	if isClosingDelimiter(c) {
		return RightBrace, nil
	}

	// Identifiers
	if isMathIDStart(c) && l.s.At(isMathIDContinue) {
		l.s.EatWhile(isMathIDContinue)
		return l.mathIdentOrField(start)
	}

	// Math text
	return l.mathText(start, c), nil
}

func (l *Lexer) mathIdentOrField(start int) (SyntaxKind, *SyntaxNode) {
	kind := MathIdent
	node := SyntaxNode{}.Leaf(kind, l.s.From(start))

	for {
		ident := l.maybeDotIdent()
		if ident == "" {
			break
		}
		kind = FieldAccess
		children := []*SyntaxNode{
			node,
			SyntaxNode{}.Leaf(Dot, "."),
			SyntaxNode{}.Leaf(Ident, ident),
		}
		node = SyntaxNode{}.Inner(kind, children)
	}

	return kind, node
}

func (l *Lexer) maybeDotIdent() string {
	if l.s.Scout(1) != 0 && isMathIDStart(l.s.Scout(1)) && l.s.EatIf('.') {
		identStart := l.s.cursor
		l.s.Eat()
		l.s.EatWhile(isMathIDContinue)
		return l.s.From(identStart)
	}
	return ""
}

func (l *Lexer) mathText(start int, c rune) SyntaxKind {
	if unicode.IsDigit(c) {
		l.s.EatWhile(unicode.IsDigit)
		s := l.s.Clone()
		if s.EatIf('.') {
			if digits := s.EatWhile(unicode.IsDigit); digits != "" {
				l.s = s
			}
		}
	}
	return MathText
}

// MaybeMathNamedArg handles named arguments in math function call.
func (l *Lexer) MaybeMathNamedArg(start int) *SyntaxNode {
	cursor := l.s.cursor
	l.s.Jump(start)
	if l.s.At(IsIDStart) {
		l.s.Eat()
		l.s.EatWhile(isIDContinue)
		// Check that a colon directly follows the identifier, not := or ::=
		if l.s.At(func(r rune) bool { return r == ':' }) && !l.s.AtStr(":=") && !l.s.AtStr("::=") {
			// Check that the identifier is not just `_`
			ident := l.s.From(start)
			if ident != "_" {
				return SyntaxNode{}.Leaf(Ident, ident)
			}
			msg := NewSyntaxError("expected identifier, found underscore")
			return SyntaxNode{}.Error(msg, ident)
		}
	}
	l.s.Jump(cursor)
	return nil
}

// MaybeMathSpreadArg handles spread arguments in math function call.
func (l *Lexer) MaybeMathSpreadArg(start int) *SyntaxNode {
	cursor := l.s.cursor
	l.s.Jump(start)
	if l.s.EatIfStr("..") {
		// We only infer a spread operator if it is not followed by:
		// - a space/trivia/end
		// - a dot (would clash with `...` shorthand)
		// - an end of arg character
		if !l.spaceOrEnd() && !l.s.At(func(r rune) bool {
			return r == '.' || r == ',' || r == ';' || r == ')' || r == '$'
		}) {
			return SyntaxNode{}.Leaf(Dots, l.s.From(start))
		}
	}
	l.s.Jump(cursor)
	return nil
}

// Code mode lexing
func (l *Lexer) code(start int, c rune) SyntaxKind {
	switch c {
	case '<':
		if l.s.At(isIDContinue) {
			return l.label()
		}
		if l.s.EatIf('=') {
			return LtEq
		}
		return Lt
	case '"':
		return l.str()
	case '=':
		if l.s.EatIf('=') {
			return EqEq
		}
		if l.s.EatIf('>') {
			return Arrow
		}
		return Eq
	case '!':
		if l.s.EatIf('=') {
			return ExclEq
		}
		return l.setError(fmt.Sprintf("the character `%c` is not valid in code", c))
	case '>':
		if l.s.EatIf('=') {
			return GtEq
		}
		return Gt
	case '+':
		if l.s.EatIf('=') {
			return PlusEq
		}
		return Plus
	case '-', '\u2212': // minus sign
		if l.s.EatIf('=') {
			return HyphEq
		}
		return Minus
	case '*':
		if l.s.EatIf('=') {
			return StarEq
		}
		return Star
	case '/':
		if l.s.EatIf('=') {
			return SlashEq
		}
		return Slash
	case '.':
		if l.s.EatIf('.') {
			return Dots
		}
		if l.s.At(isASCIIDigit) {
			return l.number(start, c)
		}
		return Dot
	case '{':
		return LeftBrace
	case '}':
		return RightBrace
	case '[':
		return LeftBracket
	case ']':
		return RightBracket
	case '(':
		return LeftParen
	case ')':
		return RightParen
	case '$':
		return Dollar
	case ',':
		return Comma
	case ';':
		return Semicolon
	case ':':
		return Colon
	}

	if c >= '0' && c <= '9' {
		return l.number(start, c)
	}

	if IsIDStart(c) {
		return l.ident(start)
	}

	return l.setError(fmt.Sprintf("the character `%c` is not valid in code", c))
}

func (l *Lexer) ident(start int) SyntaxKind {
	l.s.EatWhile(isIDContinue)
	identStr := l.s.From(start)

	prev := l.s.text[:start]
	if (!strings.HasSuffix(prev, ".") && !strings.HasSuffix(prev, "@")) || strings.HasSuffix(prev, "..") {
		if kw := keyword(identStr); kw != End {
			return kw
		}
	}

	if identStr == "_" {
		return Underscore
	}
	return Ident
}

func (l *Lexer) number(start int, firstC rune) SyntaxKind {
	// Handle alternative integer bases
	base := 10
	if firstC == '0' {
		if l.s.EatIf('b') {
			base = 2
		} else if l.s.EatIf('o') {
			base = 8
		} else if l.s.EatIf('x') {
			base = 16
		}
	}

	// Read initial digits
	if base == 16 {
		l.s.EatWhile(isASCIIAlphanumeric)
	} else {
		l.s.EatWhile(isASCIIDigit)
	}

	// Read floating point digits and exponents
	isFloat := false
	if base == 10 {
		if firstC == '.' {
			isFloat = true
		} else if !l.s.AtStr("..") && !isMathIDStart(l.s.Scout(1)) && l.s.EatIf('.') {
			isFloat = true
			l.s.EatWhile(isASCIIDigit)
		}

		// Read exponent
		if !l.s.AtStr("em") && (l.s.EatIf('e') || l.s.EatIf('E')) {
			isFloat = true
			l.s.EatIf('+')
			l.s.EatIf('-')
			l.s.EatWhile(isASCIIDigit)
		}
	}

	numStr := l.s.From(start)
	suffix := l.s.EatWhile(func(c rune) bool {
		return isASCIIAlphanumeric(c) || c == '%'
	})

	// Validate suffix
	validSuffix := suffix == "" ||
		suffix == "pt" || suffix == "mm" || suffix == "cm" ||
		suffix == "in" || suffix == "deg" || suffix == "rad" ||
		suffix == "em" || suffix == "fr" || suffix == "%"

	if !validSuffix {
		return l.setError(fmt.Sprintf("invalid number suffix: %s", suffix))
	}

	// Validate number
	if isFloat {
		if _, err := strconv.ParseFloat(numStr, 64); err != nil {
			return l.setError(fmt.Sprintf("invalid floating point number: %s", numStr))
		}
	} else if base != 10 {
		// Skip the prefix (0b, 0o, 0x)
		digits := numStr[2:]
		if _, err := strconv.ParseInt(digits, base, 64); err != nil {
			name := map[int]string{2: "binary", 8: "octal", 16: "hexadecimal"}[base]
			return l.setError(fmt.Sprintf("invalid %s number: %s", name, numStr))
		}
		if suffix != "" {
			return l.setError(fmt.Sprintf("%s numbers cannot have a suffix", map[int]string{2: "binary", 8: "octal", 16: "hexadecimal"}[base]))
		}
	}

	if isFloat {
		return Float
	}
	if suffix != "" {
		return Numeric
	}
	return Int
}

func (l *Lexer) str() SyntaxKind {
	escaped := false
	l.s.EatUntil(func(c rune) bool {
		stop := c == '"' && !escaped
		escaped = c == '\\' && !escaped
		return stop
	})

	if !l.s.EatIf('"') {
		return l.setError("unclosed string")
	}

	return Str
}

// keyword returns the keyword kind for an identifier, or End if not a keyword.
func keyword(ident string) SyntaxKind {
	switch ident {
	case "none":
		return None
	case "auto":
		return Auto
	case "true", "false":
		return Bool
	case "not":
		return Not
	case "and":
		return And
	case "or":
		return Or
	case "let":
		return Let
	case "set":
		return Set
	case "show":
		return Show
	case "context":
		return Context
	case "if":
		return If
	case "else":
		return Else
	case "for":
		return For
	case "in":
		return In
	case "while":
		return While
	case "break":
		return Break
	case "continue":
		return Continue
	case "return":
		return Return
	case "import":
		return Import
	case "include":
		return Include
	case "as":
		return As
	default:
		return End
	}
}

// Scanner provides text scanning functionality.
type Scanner struct {
	text   string
	cursor int
}

// NewScanner creates a new scanner for the given text.
func NewScanner(text string) *Scanner {
	return &Scanner{text: text, cursor: 0}
}

// Clone creates a copy of the scanner.
func (s *Scanner) Clone() *Scanner {
	return &Scanner{text: s.text, cursor: s.cursor}
}

// Jump moves the cursor to the given position.
func (s *Scanner) Jump(pos int) {
	if pos < 0 {
		pos = 0
	}
	if pos > len(s.text) {
		pos = len(s.text)
	}
	s.cursor = pos
}

// Advance moves the cursor forward by the given number of bytes.
func (s *Scanner) Advance(by int) {
	s.Jump(s.cursor + by)
}

// Done returns true if at end of text.
func (s *Scanner) Done() bool {
	return s.cursor >= len(s.text)
}

// Eat consumes and returns the next rune.
func (s *Scanner) Eat() (rune, bool) {
	if s.Done() {
		return 0, false
	}
	r, size := utf8.DecodeRuneInString(s.text[s.cursor:])
	s.cursor += size
	return r, true
}

// Uneat moves back one rune.
func (s *Scanner) Uneat() {
	if s.cursor > 0 {
		_, size := utf8.DecodeLastRuneInString(s.text[:s.cursor])
		s.cursor -= size
	}
}

// Peek returns the next rune without consuming it.
func (s *Scanner) Peek() rune {
	if s.Done() {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(s.text[s.cursor:])
	return r
}

// Scout looks at a rune at offset from cursor (negative for before).
func (s *Scanner) Scout(offset int) rune {
	if offset >= 0 {
		pos := s.cursor
		for i := 0; i <= offset; i++ {
			if pos >= len(s.text) {
				return 0
			}
			r, size := utf8.DecodeRuneInString(s.text[pos:])
			if i == offset {
				return r
			}
			pos += size
		}
		return 0
	}

	pos := s.cursor
	for i := 0; i > offset; i-- {
		if pos <= 0 {
			return 0
		}
		_, size := utf8.DecodeLastRuneInString(s.text[:pos])
		pos -= size
	}
	if pos <= 0 {
		return 0
	}
	_, size := utf8.DecodeLastRuneInString(s.text[:pos])
	r, _ := utf8.DecodeRuneInString(s.text[pos-size:])
	return r
}

// EatIf consumes the next rune if it matches.
func (s *Scanner) EatIf(c rune) bool {
	if s.Peek() == c {
		s.Eat()
		return true
	}
	return false
}

// EatIfStr consumes the prefix if it matches.
func (s *Scanner) EatIfStr(prefix string) bool {
	if strings.HasPrefix(s.text[s.cursor:], prefix) {
		s.cursor += len(prefix)
		return true
	}
	return false
}

// At checks if the next rune matches the predicate.
func (s *Scanner) At(pred func(rune) bool) bool {
	return !s.Done() && pred(s.Peek())
}

// AtStr checks if the text starts with the given string.
func (s *Scanner) AtStr(prefix string) bool {
	return strings.HasPrefix(s.text[s.cursor:], prefix)
}

// EatWhile consumes runes while predicate is true.
func (s *Scanner) EatWhile(pred func(rune) bool) string {
	start := s.cursor
	for !s.Done() && pred(s.Peek()) {
		s.Eat()
	}
	return s.text[start:s.cursor]
}

// EatUntil consumes runes until predicate is true.
func (s *Scanner) EatUntil(pred func(rune) bool) string {
	return s.EatWhile(func(r rune) bool { return !pred(r) })
}

// EatNewline consumes a newline sequence.
func (s *Scanner) EatNewline() bool {
	if s.Done() {
		return false
	}
	r := s.Peek()
	if !IsNewline(r) {
		return false
	}
	s.Eat()
	if r == '\r' {
		s.EatIf('\n')
	}
	return true
}

// From returns text from start to cursor.
func (s *Scanner) From(start int) string {
	if start < 0 {
		start = 0
	}
	if start > s.cursor {
		return ""
	}
	return s.text[start:s.cursor]
}

// Before returns text before cursor.
func (s *Scanner) Before() string {
	return s.text[:s.cursor]
}

// After returns text after cursor.
func (s *Scanner) After() string {
	return s.text[s.cursor:]
}

// Helper functions

// IsNewline returns whether a character is a newline.
func IsNewline(c rune) bool {
	switch c {
	case '\n', '\x0B', '\x0C', '\r', '\u0085', '\u2028', '\u2029':
		return true
	}
	return false
}

// IsIDStart returns whether a character can start an identifier.
func IsIDStart(c rune) bool {
	return unicode.Is(unicode.L, c) || c == '_'
}

// IsIDContinue returns whether a character can continue an identifier.
func IsIDContinue(c rune) bool {
	return unicode.Is(unicode.L, c) || unicode.Is(unicode.N, c) || c == '_' || c == '-'
}

// isIDContinue is an internal alias for IsIDContinue.
func isIDContinue(c rune) bool {
	return IsIDContinue(c)
}

func isMathIDStart(c rune) bool {
	return unicode.Is(unicode.L, c)
}

func isMathIDContinue(c rune) bool {
	return unicode.Is(unicode.L, c) || unicode.Is(unicode.N, c) && c != '_'
}

func isValidInLabelLiteral(c rune) bool {
	return isIDContinue(c) || c == ':' || c == '.'
}

func isSpace(c rune, mode SyntaxMode) bool {
	if mode == ModeMarkup {
		return c == ' ' || c == '\t' || IsNewline(c)
	}
	return unicode.IsSpace(c)
}

func isASCIIDigit(c rune) bool {
	return c >= '0' && c <= '9'
}

func isASCIIAlphanumeric(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isOpeningDelimiter(c rune) bool {
	// Common opening delimiters
	switch c {
	case '(', '[', '{', '\u2308', '\u230A', '\u27E6', '\u27E8', '\u27EA', '\u2329':
		return true
	}
	return false
}

func isClosingDelimiter(c rune) bool {
	// Common closing delimiters
	switch c {
	case ')', ']', '}', '\u2309', '\u230B', '\u27E7', '\u27E9', '\u27EB', '\u232A':
		return true
	}
	return false
}

func countNewlines(text string) int {
	count := 0
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if IsNewline(r) {
			if r == '\r' && i+size < len(text) && text[i+size] == '\n' {
				size++
			}
			count++
		}
		i += size
	}
	return count
}

func allWhitespace(s string) bool {
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

func countLeadingWhitespace(s string) int {
	count := 0
	for _, r := range s {
		if !unicode.IsSpace(r) {
			break
		}
		count++
	}
	return count
}

func runeOffset(s string, n int) int {
	offset := 0
	for i := 0; i < n && offset < len(s); i++ {
		_, size := utf8.DecodeRuneInString(s[offset:])
		offset += size
	}
	return offset
}

// IsIdent returns whether a string is a valid Typst identifier.
func IsIdent(s string) bool {
	if len(s) == 0 {
		return false
	}
	r, size := utf8.DecodeRuneInString(s)
	if !IsIDStart(r) {
		return false
	}
	for _, c := range s[size:] {
		if !isIDContinue(c) {
			return false
		}
	}
	return true
}

// IsValidLabelLiteralID returns whether a string is valid in a label literal.
func IsValidLabelLiteralID(id string) bool {
	if len(id) == 0 {
		return false
	}
	for _, c := range id {
		if !isValidInLabelLiteral(c) {
			return false
		}
	}
	return true
}

// LinkPrefix extracts a prefix of text that is a link.
// Returns the link text and whether brackets are balanced.
func LinkPrefix(text string) (string, bool) {
	s := NewScanner(text)
	var brackets []byte

	for !s.Done() {
		c := s.Peek()
		switch c {
		case '[':
			brackets = append(brackets, '[')
			s.Eat()
		case '(':
			brackets = append(brackets, '(')
			s.Eat()
		case ']':
			if len(brackets) > 0 && brackets[len(brackets)-1] == '[' {
				brackets = brackets[:len(brackets)-1]
				s.Eat()
			} else {
				goto done
			}
		case ')':
			if len(brackets) > 0 && brackets[len(brackets)-1] == '(' {
				brackets = brackets[:len(brackets)-1]
				s.Eat()
			} else {
				goto done
			}
		default:
			if isLinkChar(c) {
				s.Eat()
			} else {
				goto done
			}
		}
	}

done:
	// Don't include trailing punctuation
	for {
		c := s.Scout(-1)
		if c != '!' && c != ',' && c != '.' && c != ':' && c != ';' && c != '?' && c != '\'' {
			break
		}
		s.Uneat()
	}

	return s.Before(), len(brackets) == 0
}

func isLinkChar(c rune) bool {
	if c >= '0' && c <= '9' {
		return true
	}
	if c >= 'a' && c <= 'z' {
		return true
	}
	if c >= 'A' && c <= 'Z' {
		return true
	}
	switch c {
	case '!', '#', '$', '%', '&', '*', '+', ',', '-', '.', '/', ':', ';', '=', '?', '@', '_', '~', '\'':
		return true
	}
	return false
}

// SplitNewlines splits text at newlines. Newline characters are not kept.
func SplitNewlines(text string) []string {
	var lines []string
	start := 0
	end := 0

	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if IsNewline(r) {
			lines = append(lines, text[start:end])
			i += size
			if r == '\r' && i < len(text) && text[i] == '\n' {
				i++
			}
			start = i
			end = i
		} else {
			i += size
			end = i
		}
	}

	lines = append(lines, text[start:])
	return lines
}
