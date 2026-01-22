package syntax

import (
	"strconv"
	"strings"
)

// Ident is an identifier: `it`.
type AstIdent struct{ node *SyntaxNode }

func (i AstIdent) ToUntyped() *SyntaxNode { return i.node }
func (i AstIdent) AstSpan() Span          { return i.node.Span() }
func (i AstIdent) exprMarker()            {}
func (i AstIdent) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Ident.
func (AstIdent) FromUntyped(node *SyntaxNode) (AstIdent, bool) {
	if node.Kind() == kindIdent {
		return AstIdent{node}, true
	}
	return AstIdent{}, false
}

// Get returns the identifier.
func (i AstIdent) Get() string {
	return i.node.Text()
}

// AsStr returns the identifier as a string.
func (i AstIdent) AsStr() string {
	return i.Get()
}

// None is the `none` literal.
type AstNone struct{ node *SyntaxNode }

func (n AstNone) ToUntyped() *SyntaxNode { return n.node }
func (n AstNone) AstSpan() Span          { return n.node.Span() }
func (n AstNone) exprMarker()            {}
func (n AstNone) IsLiteral() bool        { return true }

// FromUntyped converts an untyped node to None.
func (AstNone) FromUntyped(node *SyntaxNode) (AstNone, bool) {
	if node.Kind() == kindNone {
		return AstNone{node}, true
	}
	return AstNone{}, false
}

// Auto is the `auto` literal.
type AstAuto struct{ node *SyntaxNode }

func (a AstAuto) ToUntyped() *SyntaxNode { return a.node }
func (a AstAuto) AstSpan() Span          { return a.node.Span() }
func (a AstAuto) exprMarker()            {}
func (a AstAuto) IsLiteral() bool        { return true }

// FromUntyped converts an untyped node to Auto.
func (AstAuto) FromUntyped(node *SyntaxNode) (AstAuto, bool) {
	if node.Kind() == kindAuto {
		return AstAuto{node}, true
	}
	return AstAuto{}, false
}

// Bool is a boolean: `true`, `false`.
type AstBool struct{ node *SyntaxNode }

func (b AstBool) ToUntyped() *SyntaxNode { return b.node }
func (b AstBool) AstSpan() Span          { return b.node.Span() }
func (b AstBool) exprMarker()            {}
func (b AstBool) IsLiteral() bool        { return true }

// FromUntyped converts an untyped node to Bool.
func (AstBool) FromUntyped(node *SyntaxNode) (AstBool, bool) {
	if node.Kind() == kindBool {
		return AstBool{node}, true
	}
	return AstBool{}, false
}

// Get returns the boolean value.
func (b AstBool) Get() bool {
	return b.node.Text() == "true"
}

// Int is an integer: `120`.
type AstInt struct{ node *SyntaxNode }

func (i AstInt) ToUntyped() *SyntaxNode { return i.node }
func (i AstInt) AstSpan() Span          { return i.node.Span() }
func (i AstInt) exprMarker()            {}
func (i AstInt) IsLiteral() bool        { return true }

// FromUntyped converts an untyped node to Int.
func (AstInt) FromUntyped(node *SyntaxNode) (AstInt, bool) {
	if node.Kind() == kindInt {
		return AstInt{node}, true
	}
	return AstInt{}, false
}

// Get returns the integer value.
func (i AstInt) Get() int64 {
	text := i.node.Text()

	// Handle different bases
	if strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") {
		n, _ := strconv.ParseInt(text[2:], 16, 64)
		return n
	}
	if strings.HasPrefix(text, "0o") || strings.HasPrefix(text, "0O") {
		n, _ := strconv.ParseInt(text[2:], 8, 64)
		return n
	}
	if strings.HasPrefix(text, "0b") || strings.HasPrefix(text, "0B") {
		n, _ := strconv.ParseInt(text[2:], 2, 64)
		return n
	}

	n, _ := strconv.ParseInt(text, 10, 64)
	return n
}

// Float is a floating-point number: `1.2`, `10e-4`.
type AstFloat struct{ node *SyntaxNode }

func (f AstFloat) ToUntyped() *SyntaxNode { return f.node }
func (f AstFloat) AstSpan() Span          { return f.node.Span() }
func (f AstFloat) exprMarker()            {}
func (f AstFloat) IsLiteral() bool        { return true }

// FromUntyped converts an untyped node to Float.
func (AstFloat) FromUntyped(node *SyntaxNode) (AstFloat, bool) {
	if node.Kind() == kindFloat {
		return AstFloat{node}, true
	}
	return AstFloat{}, false
}

// Get returns the float value.
func (f AstFloat) Get() float64 {
	n, _ := strconv.ParseFloat(f.node.Text(), 64)
	return n
}

// Unit is a unit suffix for numeric values.
type Unit int

const (
	UnitPt Unit = iota
	UnitMm
	UnitCm
	UnitIn
	UnitDeg
	UnitRad
	UnitEm
	UnitFr
	UnitPercent
)

// UnitSuffix returns the string representation of a unit.
func (u Unit) Suffix() string {
	switch u {
	case UnitPt:
		return "pt"
	case UnitMm:
		return "mm"
	case UnitCm:
		return "cm"
	case UnitIn:
		return "in"
	case UnitDeg:
		return "deg"
	case UnitRad:
		return "rad"
	case UnitEm:
		return "em"
	case UnitFr:
		return "fr"
	case UnitPercent:
		return "%"
	}
	return ""
}

// Numeric is a numeric value with a unit: `12pt`, `3cm`, `2em`, `90deg`, `50%`.
type AstNumeric struct{ node *SyntaxNode }

func (n AstNumeric) ToUntyped() *SyntaxNode { return n.node }
func (n AstNumeric) AstSpan() Span          { return n.node.Span() }
func (n AstNumeric) exprMarker()            {}
func (n AstNumeric) IsLiteral() bool        { return true }

// FromUntyped converts an untyped node to Numeric.
func (AstNumeric) FromUntyped(node *SyntaxNode) (AstNumeric, bool) {
	if node.Kind() == kindNumeric {
		return AstNumeric{node}, true
	}
	return AstNumeric{}, false
}

// Get returns the value and unit.
func (n AstNumeric) Get() (float64, Unit) {
	text := n.node.Text()

	// Try each unit suffix
	suffixes := []struct {
		suffix string
		unit   Unit
	}{
		{"%", UnitPercent},
		{"pt", UnitPt},
		{"mm", UnitMm},
		{"cm", UnitCm},
		{"in", UnitIn},
		{"deg", UnitDeg},
		{"rad", UnitRad},
		{"em", UnitEm},
		{"fr", UnitFr},
	}

	for _, s := range suffixes {
		if strings.HasSuffix(text, s.suffix) {
			numPart := strings.TrimSuffix(text, s.suffix)
			val, _ := strconv.ParseFloat(numPart, 64)
			return val, s.unit
		}
	}

	val, _ := strconv.ParseFloat(text, 64)
	return val, UnitPt
}

// Str is a quoted string: `"..."`.
type AstStr struct{ node *SyntaxNode }

func (s AstStr) ToUntyped() *SyntaxNode { return s.node }
func (s AstStr) AstSpan() Span          { return s.node.Span() }
func (s AstStr) exprMarker()            {}
func (s AstStr) IsLiteral() bool        { return true }

// FromUntyped converts an untyped node to Str.
func (AstStr) FromUntyped(node *SyntaxNode) (AstStr, bool) {
	if node.Kind() == kindStr {
		return AstStr{node}, true
	}
	return AstStr{}, false
}

// Get returns the string value with escapes resolved.
func (s AstStr) Get() string {
	text := s.node.Text()

	// Strip quotes
	if len(text) >= 2 {
		text = text[1 : len(text)-1]
	}

	// Process escape sequences
	var result strings.Builder
	i := 0
	for i < len(text) {
		if text[i] == '\\' && i+1 < len(text) {
			switch text[i+1] {
			case '\\':
				result.WriteByte('\\')
				i += 2
			case '"':
				result.WriteByte('"')
				i += 2
			case 'n':
				result.WriteByte('\n')
				i += 2
			case 'r':
				result.WriteByte('\r')
				i += 2
			case 't':
				result.WriteByte('\t')
				i += 2
			case 'u':
				// Unicode escape: \u{XXXX}
				if i+3 < len(text) && text[i+2] == '{' {
					end := strings.Index(text[i+3:], "}")
					if end != -1 {
						hex := text[i+3 : i+3+end]
						if codepoint, err := strconv.ParseInt(hex, 16, 32); err == nil {
							result.WriteRune(rune(codepoint))
						}
						i += 4 + end
						continue
					}
				}
				result.WriteByte(text[i])
				i++
			default:
				result.WriteByte(text[i])
				i++
			}
		} else {
			result.WriteByte(text[i])
			i++
		}
	}

	return result.String()
}

// CodeBlock is a code block: `{ let x = 1; x + 2 }`.
type AstCodeBlock struct{ node *SyntaxNode }

func (c AstCodeBlock) ToUntyped() *SyntaxNode { return c.node }
func (c AstCodeBlock) AstSpan() Span          { return c.node.Span() }
func (c AstCodeBlock) exprMarker()            {}
func (c AstCodeBlock) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to CodeBlock.
func (AstCodeBlock) FromUntyped(node *SyntaxNode) (AstCodeBlock, bool) {
	if node.Kind() == kindCodeBlock {
		return AstCodeBlock{node}, true
	}
	return AstCodeBlock{}, false
}

// Body returns the contained code.
func (c AstCodeBlock) Body() AstCode {
	return castFirst(c.node, (AstCode{}).FromUntyped)
}

// Code is the contents of a code block.
type AstCode struct{ node *SyntaxNode }

func (c AstCode) ToUntyped() *SyntaxNode { return c.node }
func (c AstCode) AstSpan() Span          { return c.node.Span() }

// FromUntyped converts an untyped node to Code.
func (AstCode) FromUntyped(node *SyntaxNode) (AstCode, bool) {
	if node.Kind() == kindCode {
		return AstCode{node}, true
	}
	return AstCode{}, false
}

// Exprs returns the expressions in the code.
func (c AstCode) Exprs() []Expr {
	var exprs []Expr
	for _, child := range c.node.Children() {
		if expr, ok := exprFromNode(child); ok {
			exprs = append(exprs, expr)
		}
	}
	return exprs
}

// ContentBlock is a content block: `[*Hi* there!]`.
type AstContentBlock struct{ node *SyntaxNode }

func (c AstContentBlock) ToUntyped() *SyntaxNode { return c.node }
func (c AstContentBlock) AstSpan() Span          { return c.node.Span() }
func (c AstContentBlock) exprMarker()            {}
func (c AstContentBlock) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to ContentBlock.
func (AstContentBlock) FromUntyped(node *SyntaxNode) (AstContentBlock, bool) {
	if node.Kind() == kindContentBlock {
		return AstContentBlock{node}, true
	}
	return AstContentBlock{}, false
}

// Body returns the contained markup.
func (c AstContentBlock) Body() AstMarkup {
	return castFirst(c.node, (AstMarkup{}).FromUntyped)
}

// Parenthesized is a grouped expression: `(1 + 2)`.
type AstParenthesized struct{ node *SyntaxNode }

func (p AstParenthesized) ToUntyped() *SyntaxNode { return p.node }
func (p AstParenthesized) AstSpan() Span          { return p.node.Span() }
func (p AstParenthesized) exprMarker()            {}
func (p AstParenthesized) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Parenthesized.
func (AstParenthesized) FromUntyped(node *SyntaxNode) (AstParenthesized, bool) {
	if node.Kind() == kindParenthesized {
		return AstParenthesized{node}, true
	}
	return AstParenthesized{}, false
}

// Expr returns the wrapped expression.
func (p AstParenthesized) Expr() Expr {
	return castFirstExpr(p.node)
}

// Pattern returns this as a pattern.
func (p AstParenthesized) Pattern() Pattern {
	return patternFromNode(p.node)
}
