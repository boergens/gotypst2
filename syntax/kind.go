// Package syntax provides parsing and syntax tree types for Typst files.
package syntax

// SyntaxKind represents a syntactical building block of a Typst file.
// Can be created by the lexer or by the parser.
type SyntaxKind uint8

const (
	// End is the end of token stream.
	End SyntaxKind = iota
	// Error is an invalid sequence of characters.
	Error

	// Shebang is a shebang: `#! ...`
	Shebang
	// LineComment is a line comment: `// ...`.
	LineComment
	// BlockComment is a block comment: `/* ... */`.
	BlockComment

	// Markup is the contents of a file or content block.
	Markup
	// Text is plain text without markup.
	Text
	// Space is whitespace. Contains at most one newline in markup, as more indicate a paragraph break.
	Space
	// Linebreak is a forced line break: `\`.
	Linebreak
	// Parbreak is a paragraph break, indicated by one or multiple blank lines.
	Parbreak
	// Escape is an escape sequence: `\#`, `\u{1F5FA}`.
	Escape
	// Shorthand is a shorthand for a unicode codepoint. For example, `~` for non-breaking space or `-?` for a soft hyphen.
	Shorthand
	// SmartQuote is a smart quote: `'` or `"`.
	SmartQuote
	// Strong is strong content: `*Strong*`.
	Strong
	// Emph is emphasized content: `_Emphasized_`.
	Emph
	// Raw is raw text with optional syntax highlighting: `` `...` ``.
	Raw
	// RawLang is a language tag at the start of raw text: ``typ ``.
	RawLang
	// RawDelim is a raw delimiter consisting of 1 or 3+ backticks: `` ` ``.
	RawDelim
	// RawTrimmed is a sequence of whitespace to ignore in a raw text: `    `.
	RawTrimmed
	// Link is a hyperlink: `https://typst.org`.
	Link
	// Label is a label: `<intro>`.
	Label
	// Ref is a reference: `@target`, `@target[..]`.
	Ref
	// RefMarker introduces a reference: `@target`.
	RefMarker
	// Heading is a section heading: `= Introduction`.
	Heading
	// HeadingMarker introduces a section heading: `=`, `==`, ...
	HeadingMarker
	// ListItem is an item in a bullet list: `- ...`.
	ListItem
	// ListMarker introduces a list item: `-`.
	ListMarker
	// EnumItem is an item in an enumeration (numbered list): `+ ...` or `1. ...`.
	EnumItem
	// EnumMarker introduces an enumeration item: `+`, `1.`.
	EnumMarker
	// TermItem is an item in a term list: `/ Term: Details`.
	TermItem
	// TermMarker introduces a term item: `/`.
	TermMarker
	// Equation is a mathematical equation: `$x$`, `$ x^2 $`.
	Equation

	// Math is the contents of a mathematical equation: `x^2 + 1`.
	Math
	// MathText is a lone text fragment in math: `x`, `25`, `3.1415`, `=`, `|`, `[`.
	MathText
	// MathIdent is an identifier in math: `pi`.
	MathIdent
	// MathShorthand is a shorthand for a unicode codepoint in math: `a <= b`.
	MathShorthand
	// MathAlignPoint is an alignment point in math: `&`.
	MathAlignPoint
	// MathDelimited is matched delimiters in math: `[x + y]`.
	MathDelimited
	// MathAttach is a base with optional attachments in math: `a_1^2`.
	MathAttach
	// MathPrimes is grouped primes in math: `a'''`.
	MathPrimes
	// MathFrac is a fraction in math: `x/2`.
	MathFrac
	// MathRoot is a root in math: `√x`, `∛x` or `∜x`.
	MathRoot

	// Hash is a hash that switches into code mode: `#`.
	Hash
	// LeftBrace is a left curly brace, starting a code block: `{`.
	LeftBrace
	// RightBrace is a right curly brace, terminating a code block: `}`.
	RightBrace
	// LeftBracket is a left square bracket, starting a content block: `[`.
	LeftBracket
	// RightBracket is a right square bracket, terminating a content block: `]`.
	RightBracket
	// LeftParen is a left round parenthesis: `(`.
	LeftParen
	// RightParen is a right round parenthesis: `)`.
	RightParen
	// Comma is a comma separator in a sequence: `,`.
	Comma
	// Semicolon is a semicolon terminating an expression: `;`.
	Semicolon
	// Colon is a colon between name/key and value: `:`.
	Colon
	// Star is the strong text toggle, multiplication operator, and wildcard import symbol: `*`.
	Star
	// Underscore toggles emphasized text and indicates a subscript in math: `_`.
	Underscore
	// Dollar starts and ends a mathematical equation: `$`.
	Dollar
	// Plus is the unary plus and binary addition operator: `+`.
	Plus
	// Minus is the unary negation and binary subtraction operator: `-`.
	Minus
	// Slash is the division operator and fraction operator in math: `/`.
	Slash
	// Hat is the superscript operator in math: `^`.
	Hat
	// Dot is the field access and method call operator: `.`.
	Dot
	// Eq is the assignment operator: `=`.
	Eq
	// EqEq is the equality operator: `==`.
	EqEq
	// ExclEq is the inequality operator: `!=`.
	ExclEq
	// Lt is the less-than operator: `<`.
	Lt
	// LtEq is the less-than or equal operator: `<=`.
	LtEq
	// Gt is the greater-than operator: `>`.
	Gt
	// GtEq is the greater-than or equal operator: `>=`.
	GtEq
	// PlusEq is the add-assign operator: `+=`.
	PlusEq
	// HyphEq is the subtract-assign operator: `-=`.
	HyphEq
	// StarEq is the multiply-assign operator: `*=`.
	StarEq
	// SlashEq is the divide-assign operator: `/=`.
	SlashEq
	// Dots indicates a spread or sink: `..`.
	Dots
	// Arrow is an arrow between a closure's parameters and body: `=>`.
	Arrow
	// Root is a root: `√`, `∛` or `∜`.
	Root
	// Bang is an exclamation mark; groups with directly preceding text in math: `!`.
	Bang

	// Not is the `not` operator.
	Not
	// And is the `and` operator.
	And
	// Or is the `or` operator.
	Or
	// None is the `none` literal.
	None
	// Auto is the `auto` literal.
	Auto
	// Let is the `let` keyword.
	Let
	// Set is the `set` keyword.
	Set
	// Show is the `show` keyword.
	Show
	// Context is the `context` keyword.
	Context
	// If is the `if` keyword.
	If
	// Else is the `else` keyword.
	Else
	// For is the `for` keyword.
	For
	// In is the `in` keyword.
	In
	// While is the `while` keyword.
	While
	// Break is the `break` keyword.
	Break
	// Continue is the `continue` keyword.
	Continue
	// Return is the `return` keyword.
	Return
	// Import is the `import` keyword.
	Import
	// Include is the `include` keyword.
	Include
	// As is the `as` keyword.
	As

	// Code is the contents of a code block.
	Code
	// Ident is an identifier: `it`.
	Ident
	// Bool is a boolean: `true`, `false`.
	Bool
	// Int is an integer: `120`.
	Int
	// Float is a floating-point number: `1.2`, `10e-4`.
	Float
	// Numeric is a numeric value with a unit: `12pt`, `3cm`, `2em`, `90deg`, `50%`.
	Numeric
	// Str is a quoted string: `"..."`.
	Str
	// CodeBlock is a code block: `{ let x = 1; x + 2 }`.
	CodeBlock
	// ContentBlock is a content block: `[*Hi* there!]`.
	ContentBlock
	// Parenthesized is a grouped expression: `(1 + 2)`.
	Parenthesized
	// Array is an array: `(1, "hi", 12cm)`.
	Array
	// Dict is a dictionary: `(thickness: 3pt, dash: "solid")`.
	Dict
	// Named is a named pair: `thickness: 3pt`.
	Named
	// Keyed is a keyed pair: `"spacy key": true`.
	Keyed
	// Unary is a unary operation: `-x`.
	Unary
	// Binary is a binary operation: `a + b`.
	Binary
	// FieldAccess is a field access: `properties.age`.
	FieldAccess
	// FuncCall is an invocation of a function or method: `f(x, y)`.
	FuncCall
	// Args is a function call's argument list: `(12pt, y)`.
	Args
	// Spread is spread arguments or an argument sink: `..x`.
	Spread
	// Closure is a closure: `(x, y) => z`.
	Closure
	// Params is a closure's parameters: `(x, y)`.
	Params
	// LetBinding is a let binding: `let x = 1`.
	LetBinding
	// SetRule is a set rule: `set text(...)`.
	SetRule
	// ShowRule is a show rule: `show heading: it => emph(it.body)`.
	ShowRule
	// Contextual is a contextual expression: `context text.lang`.
	Contextual
	// Conditional is an if-else conditional: `if x { y } else { z }`.
	Conditional
	// WhileLoop is a while loop: `while x { y }`.
	WhileLoop
	// ForLoop is a for loop: `for x in y { z }`.
	ForLoop
	// ModuleImport is a module import: `import "utils.typ": a, b, c`.
	ModuleImport
	// ImportItems is items to import from a module: `a, b, c`.
	ImportItems
	// ImportItemPath is a path to an imported name from a submodule: `a.b.c`.
	ImportItemPath
	// RenamedImportItem is a renamed import item: `a as d`.
	RenamedImportItem
	// ModuleInclude is a module include: `include "chapter1.typ"`.
	ModuleInclude
	// LoopBreak is a break from a loop: `break`.
	LoopBreak
	// LoopContinue is a continue in a loop: `continue`.
	LoopContinue
	// FuncReturn is a return from a function: `return`, `return x + 1`.
	FuncReturn
	// Destructuring is a destructuring pattern: `(x, _, ..y)`.
	Destructuring
	// DestructAssignment is a destructuring assignment expression: `(x, y) = (1, 2)`.
	DestructAssignment
)

// IsGrouping returns whether this is a bracket, brace, or parenthesis.
func (k SyntaxKind) IsGrouping() bool {
	switch k {
	case LeftBracket, LeftBrace, LeftParen, RightBracket, RightBrace, RightParen:
		return true
	}
	return false
}

// IsTerminator returns whether this node terminates a preceding expression.
func (k SyntaxKind) IsTerminator() bool {
	switch k {
	case End, Semicolon, RightBrace, RightParen, RightBracket:
		return true
	}
	return false
}

// IsBlock returns whether this is a code or content block.
func (k SyntaxKind) IsBlock() bool {
	return k == CodeBlock || k == ContentBlock
}

// IsStmt returns whether this node needs termination through a semicolon or linebreak.
func (k SyntaxKind) IsStmt() bool {
	switch k {
	case LetBinding, SetRule, ShowRule, ModuleImport, ModuleInclude:
		return true
	}
	return false
}

// IsKeyword returns whether this node is a keyword.
func (k SyntaxKind) IsKeyword() bool {
	switch k {
	case Not, And, Or, None, Auto, Let, Set, Show, Context, If, Else, For, In, While, Break, Continue, Return, Import, Include, As:
		return true
	}
	return false
}

// IsTrivia returns whether this kind of node is automatically skipped by the parser in code and math mode.
func (k SyntaxKind) IsTrivia() bool {
	switch k {
	case Shebang, LineComment, BlockComment, Space, Parbreak:
		return true
	}
	return false
}

// IsError returns whether this is an error.
func (k SyntaxKind) IsError() bool {
	return k == Error
}

// Name returns a human-readable name for the kind.
func (k SyntaxKind) Name() string {
	switch k {
	case End:
		return "end of tokens"
	case Error:
		return "syntax error"
	case Shebang:
		return "shebang"
	case LineComment:
		return "line comment"
	case BlockComment:
		return "block comment"
	case Markup:
		return "markup"
	case Text:
		return "text"
	case Space:
		return "space"
	case Linebreak:
		return "line break"
	case Parbreak:
		return "paragraph break"
	case Escape:
		return "escape sequence"
	case Shorthand:
		return "shorthand"
	case SmartQuote:
		return "smart quote"
	case Strong:
		return "strong content"
	case Emph:
		return "emphasized content"
	case Raw:
		return "raw block"
	case RawLang:
		return "raw language tag"
	case RawTrimmed:
		return "raw trimmed"
	case RawDelim:
		return "raw delimiter"
	case Link:
		return "link"
	case Label:
		return "label"
	case Ref:
		return "reference"
	case RefMarker:
		return "reference marker"
	case Heading:
		return "heading"
	case HeadingMarker:
		return "heading marker"
	case ListItem:
		return "list item"
	case ListMarker:
		return "list marker"
	case EnumItem:
		return "enum item"
	case EnumMarker:
		return "enum marker"
	case TermItem:
		return "term list item"
	case TermMarker:
		return "term marker"
	case Equation:
		return "equation"
	case Math:
		return "math"
	case MathText:
		return "math text"
	case MathIdent:
		return "math identifier"
	case MathShorthand:
		return "math shorthand"
	case MathAlignPoint:
		return "math alignment point"
	case MathDelimited:
		return "delimited math"
	case MathAttach:
		return "math attachments"
	case MathFrac:
		return "math fraction"
	case MathRoot:
		return "math root"
	case MathPrimes:
		return "math primes"
	case Hash:
		return "hash"
	case LeftBrace:
		return "opening brace"
	case RightBrace:
		return "closing brace"
	case LeftBracket:
		return "opening bracket"
	case RightBracket:
		return "closing bracket"
	case LeftParen:
		return "opening paren"
	case RightParen:
		return "closing paren"
	case Comma:
		return "comma"
	case Semicolon:
		return "semicolon"
	case Colon:
		return "colon"
	case Star:
		return "star"
	case Underscore:
		return "underscore"
	case Dollar:
		return "dollar sign"
	case Plus:
		return "plus"
	case Minus:
		return "minus"
	case Slash:
		return "slash"
	case Hat:
		return "hat"
	case Dot:
		return "dot"
	case Eq:
		return "equals sign"
	case EqEq:
		return "equality operator"
	case ExclEq:
		return "inequality operator"
	case Lt:
		return "less-than operator"
	case LtEq:
		return "less-than or equal operator"
	case Gt:
		return "greater-than operator"
	case GtEq:
		return "greater-than or equal operator"
	case PlusEq:
		return "add-assign operator"
	case HyphEq:
		return "subtract-assign operator"
	case StarEq:
		return "multiply-assign operator"
	case SlashEq:
		return "divide-assign operator"
	case Dots:
		return "dots"
	case Arrow:
		return "arrow"
	case Root:
		return "root"
	case Bang:
		return "exclamation mark"
	case Not:
		return "operator `not`"
	case And:
		return "operator `and`"
	case Or:
		return "operator `or`"
	case None:
		return "`none`"
	case Auto:
		return "`auto`"
	case Let:
		return "keyword `let`"
	case Set:
		return "keyword `set`"
	case Show:
		return "keyword `show`"
	case Context:
		return "keyword `context`"
	case If:
		return "keyword `if`"
	case Else:
		return "keyword `else`"
	case For:
		return "keyword `for`"
	case In:
		return "keyword `in`"
	case While:
		return "keyword `while`"
	case Break:
		return "keyword `break`"
	case Continue:
		return "keyword `continue`"
	case Return:
		return "keyword `return`"
	case Import:
		return "keyword `import`"
	case Include:
		return "keyword `include`"
	case As:
		return "keyword `as`"
	case Code:
		return "code"
	case Ident:
		return "identifier"
	case Bool:
		return "boolean"
	case Int:
		return "integer"
	case Float:
		return "float"
	case Numeric:
		return "numeric value"
	case Str:
		return "string"
	case CodeBlock:
		return "code block"
	case ContentBlock:
		return "content block"
	case Parenthesized:
		return "group"
	case Array:
		return "array"
	case Dict:
		return "dictionary"
	case Named:
		return "named pair"
	case Keyed:
		return "keyed pair"
	case Unary:
		return "unary expression"
	case Binary:
		return "binary expression"
	case FieldAccess:
		return "field access"
	case FuncCall:
		return "function call"
	case Args:
		return "call arguments"
	case Spread:
		return "spread"
	case Closure:
		return "closure"
	case Params:
		return "closure parameters"
	case LetBinding:
		return "`let` expression"
	case SetRule:
		return "`set` expression"
	case ShowRule:
		return "`show` expression"
	case Contextual:
		return "`context` expression"
	case Conditional:
		return "`if` expression"
	case WhileLoop:
		return "while-loop expression"
	case ForLoop:
		return "for-loop expression"
	case ModuleImport:
		return "`import` expression"
	case ImportItems:
		return "import items"
	case ImportItemPath:
		return "imported item path"
	case RenamedImportItem:
		return "renamed import item"
	case ModuleInclude:
		return "`include` expression"
	case LoopBreak:
		return "`break` expression"
	case LoopContinue:
		return "`continue` expression"
	case FuncReturn:
		return "`return` expression"
	case Destructuring:
		return "destructuring pattern"
	case DestructAssignment:
		return "destructuring assignment expression"
	default:
		return "unknown"
	}
}

// UnOp represents a unary operator.
type UnOp int

const (
	// UnOpPos is the plus operator: +
	UnOpPos UnOp = iota
	// UnOpNeg is the negation operator: -
	UnOpNeg
	// UnOpNot is the boolean `not`.
	UnOpNot
)

// UnOpFromKind converts a SyntaxKind to a UnOp.
func UnOpFromKind(kind SyntaxKind) UnOp {
	switch kind {
	case Plus:
		return UnOpPos
	case Minus:
		return UnOpNeg
	case Not:
		return UnOpNot
	default:
		return UnOpPos
	}
}

// Precedence returns the precedence of this operator.
func (op UnOp) Precedence() uint8 {
	switch op {
	case UnOpPos, UnOpNeg:
		return 7
	case UnOpNot:
		return 4
	default:
		return 0
	}
}

// BinOp represents a binary operator.
type BinOp int

const (
	// BinOpAdd is the addition operator: +
	BinOpAdd BinOp = iota
	// BinOpSub is the subtraction operator: -
	BinOpSub
	// BinOpMul is the multiplication operator: *
	BinOpMul
	// BinOpDiv is the division operator: /
	BinOpDiv
	// BinOpAnd is the short-circuiting boolean `and`.
	BinOpAnd
	// BinOpOr is the short-circuiting boolean `or`.
	BinOpOr
	// BinOpEq is the equality operator: ==
	BinOpEq
	// BinOpNeq is the inequality operator: !=
	BinOpNeq
	// BinOpLt is the less-than operator: <
	BinOpLt
	// BinOpLeq is the less-than or equal operator: <=
	BinOpLeq
	// BinOpGt is the greater-than operator: >
	BinOpGt
	// BinOpGeq is the greater-than or equal operator: >=
	BinOpGeq
	// BinOpAssign is the assignment operator: =
	BinOpAssign
	// BinOpIn is the containment operator: in
	BinOpIn
	// BinOpNotIn is the inverse containment operator: not in
	BinOpNotIn
	// BinOpAddAssign is the add-assign operator: +=
	BinOpAddAssign
	// BinOpSubAssign is the subtract-assign operator: -=
	BinOpSubAssign
	// BinOpMulAssign is the multiply-assign operator: *=
	BinOpMulAssign
	// BinOpDivAssign is the divide-assign operator: /=
	BinOpDivAssign
)

// BinOpFromKind converts a SyntaxKind to a BinOp.
func BinOpFromKind(kind SyntaxKind) BinOp {
	switch kind {
	case Plus:
		return BinOpAdd
	case Minus:
		return BinOpSub
	case Star:
		return BinOpMul
	case Slash:
		return BinOpDiv
	case And:
		return BinOpAnd
	case Or:
		return BinOpOr
	case EqEq:
		return BinOpEq
	case ExclEq:
		return BinOpNeq
	case Lt:
		return BinOpLt
	case LtEq:
		return BinOpLeq
	case Gt:
		return BinOpGt
	case GtEq:
		return BinOpGeq
	case Eq:
		return BinOpAssign
	case In:
		return BinOpIn
	case PlusEq:
		return BinOpAddAssign
	case HyphEq:
		return BinOpSubAssign
	case StarEq:
		return BinOpMulAssign
	case SlashEq:
		return BinOpDivAssign
	default:
		return BinOpAdd
	}
}

// Precedence returns the precedence of this operator.
func (op BinOp) Precedence() uint8 {
	switch op {
	case BinOpMul, BinOpDiv:
		return 6
	case BinOpAdd, BinOpSub:
		return 5
	case BinOpEq, BinOpNeq, BinOpLt, BinOpLeq, BinOpGt, BinOpGeq, BinOpIn, BinOpNotIn:
		return 4
	case BinOpAnd:
		return 3
	case BinOpOr:
		return 2
	case BinOpAssign, BinOpAddAssign, BinOpSubAssign, BinOpMulAssign, BinOpDivAssign:
		return 1
	default:
		return 0
	}
}

// Assoc returns the associativity of this operator.
// Uses Assoc type from parser.go.
func (op BinOp) Assoc() Assoc {
	switch op {
	case BinOpAssign, BinOpAddAssign, BinOpSubAssign, BinOpMulAssign, BinOpDivAssign:
		return AssocRight
	default:
		return AssocLeft
	}
}
