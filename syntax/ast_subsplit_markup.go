package syntax

import (
	"strings"
	"unicode/utf8"
)

// Text is plain text without markup.
type AstText struct{ node *SyntaxNode }

func (t AstText) ToUntyped() *SyntaxNode { return t.node }
func (t AstText) AstSpan() Span          { return t.node.Span() }
func (t AstText) exprMarker()            {}
func (t AstText) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Text.
func (AstText) FromUntyped(node *SyntaxNode) (AstText, bool) {
	if node.Kind() == kindText {
		return AstText{node}, true
	}
	return AstText{}, false
}

// Get returns the text content.
func (t AstText) Get() string {
	return t.node.Text()
}

// Space is whitespace in markup or math.
type AstSpace struct{ node *SyntaxNode }

func (s AstSpace) ToUntyped() *SyntaxNode { return s.node }
func (s AstSpace) AstSpan() Span          { return s.node.Span() }
func (s AstSpace) exprMarker()            {}
func (s AstSpace) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Space.
func (AstSpace) FromUntyped(node *SyntaxNode) (AstSpace, bool) {
	if node.Kind() == kindSpace {
		return AstSpace{node}, true
	}
	return AstSpace{}, false
}

// Linebreak is a forced line break: `\`.
type AstLinebreak struct{ node *SyntaxNode }

func (l AstLinebreak) ToUntyped() *SyntaxNode { return l.node }
func (l AstLinebreak) AstSpan() Span          { return l.node.Span() }
func (l AstLinebreak) exprMarker()            {}
func (l AstLinebreak) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Linebreak.
func (AstLinebreak) FromUntyped(node *SyntaxNode) (AstLinebreak, bool) {
	if node.Kind() == kindLinebreak {
		return AstLinebreak{node}, true
	}
	return AstLinebreak{}, false
}

// Parbreak is a paragraph break, indicated by one or multiple blank lines.
type AstParbreak struct{ node *SyntaxNode }

func (p AstParbreak) ToUntyped() *SyntaxNode { return p.node }
func (p AstParbreak) AstSpan() Span          { return p.node.Span() }
func (p AstParbreak) exprMarker()            {}
func (p AstParbreak) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Parbreak.
func (AstParbreak) FromUntyped(node *SyntaxNode) (AstParbreak, bool) {
	if node.Kind() == kindParbreak {
		return AstParbreak{node}, true
	}
	return AstParbreak{}, false
}

// Escape is an escape sequence: `\#`, `\u{1F5FA}`.
type AstEscape struct{ node *SyntaxNode }

func (e AstEscape) ToUntyped() *SyntaxNode { return e.node }
func (e AstEscape) AstSpan() Span          { return e.node.Span() }
func (e AstEscape) exprMarker()            {}
func (e AstEscape) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Escape.
func (AstEscape) FromUntyped(node *SyntaxNode) (AstEscape, bool) {
	if node.Kind() == kindEscape {
		return AstEscape{node}, true
	}
	return AstEscape{}, false
}

// Get returns the escaped character.
func (e AstEscape) Get() rune {
	text := e.node.Text()
	if len(text) < 2 || text[0] != '\\' {
		return 0
	}

	// Handle unicode escape: \u{XXXX}
	if strings.HasPrefix(text[1:], "u{") {
		hex := strings.TrimPrefix(text[1:], "u{")
		hex = strings.TrimSuffix(hex, "}")
		var codepoint rune
		for _, c := range hex {
			codepoint *= 16
			switch {
			case c >= '0' && c <= '9':
				codepoint += rune(c - '0')
			case c >= 'a' && c <= 'f':
				codepoint += rune(c - 'a' + 10)
			case c >= 'A' && c <= 'F':
				codepoint += rune(c - 'A' + 10)
			}
		}
		return codepoint
	}

	// Simple escape
	r, _ := utf8.DecodeRuneInString(text[1:])
	return r
}

// ShorthandList is the list of all shorthands in markup mode.
var ShorthandList = []struct {
	Text string
	Char rune
}{
	{"...", '…'},
	{"~", '\u00A0'},   // Non-breaking space
	{"-", '\u2212'},   // Only before a digit
	{"--", '\u2013'},  // En dash
	{"---", '\u2014'}, // Em dash
	{"-?", '\u00AD'},  // Soft hyphen
}

// Shorthand is a shorthand for a unicode codepoint.
type AstShorthand struct{ node *SyntaxNode }

func (s AstShorthand) ToUntyped() *SyntaxNode { return s.node }
func (s AstShorthand) AstSpan() Span          { return s.node.Span() }
func (s AstShorthand) exprMarker()            {}
func (s AstShorthand) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Shorthand.
func (AstShorthand) FromUntyped(node *SyntaxNode) (AstShorthand, bool) {
	if node.Kind() == kindShorthand {
		return AstShorthand{node}, true
	}
	return AstShorthand{}, false
}

// Get returns the shorthanded character.
func (s AstShorthand) Get() rune {
	text := s.node.Text()
	for _, sh := range ShorthandList {
		if sh.Text == text {
			return sh.Char
		}
	}
	return 0
}

// SmartQuote is a smart quote: `'` or `"`.
type AstSmartQuote struct{ node *SyntaxNode }

func (q AstSmartQuote) ToUntyped() *SyntaxNode { return q.node }
func (q AstSmartQuote) AstSpan() Span          { return q.node.Span() }
func (q AstSmartQuote) exprMarker()            {}
func (q AstSmartQuote) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to SmartQuote.
func (AstSmartQuote) FromUntyped(node *SyntaxNode) (AstSmartQuote, bool) {
	if node.Kind() == kindSmartQuote {
		return AstSmartQuote{node}, true
	}
	return AstSmartQuote{}, false
}

// Double returns whether this is a double quote.
func (q AstSmartQuote) Double() bool {
	return q.node.Text() == "\""
}

// Strong is strong content: `*Strong*`.
type AstStrong struct{ node *SyntaxNode }

func (s AstStrong) ToUntyped() *SyntaxNode { return s.node }
func (s AstStrong) AstSpan() Span          { return s.node.Span() }
func (s AstStrong) exprMarker()            {}
func (s AstStrong) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Strong.
func (AstStrong) FromUntyped(node *SyntaxNode) (AstStrong, bool) {
	if node.Kind() == kindStrong {
		return AstStrong{node}, true
	}
	return AstStrong{}, false
}

// Body returns the contents of the strong node.
func (s AstStrong) Body() AstMarkup {
	return castFirst(s.node, (AstMarkup{}).FromUntyped)
}

// Emph is emphasized content: `_Emphasized_`.
type AstEmph struct{ node *SyntaxNode }

func (e AstEmph) ToUntyped() *SyntaxNode { return e.node }
func (e AstEmph) AstSpan() Span          { return e.node.Span() }
func (e AstEmph) exprMarker()            {}
func (e AstEmph) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Emph.
func (AstEmph) FromUntyped(node *SyntaxNode) (AstEmph, bool) {
	if node.Kind() == kindEmph {
		return AstEmph{node}, true
	}
	return AstEmph{}, false
}

// Body returns the contents of the emphasis node.
func (e AstEmph) Body() AstMarkup {
	return castFirst(e.node, (AstMarkup{}).FromUntyped)
}

// Raw is raw text with optional syntax highlighting: `` `...` ``.
type AstRaw struct{ node *SyntaxNode }

func (r AstRaw) ToUntyped() *SyntaxNode { return r.node }
func (r AstRaw) AstSpan() Span          { return r.node.Span() }
func (r AstRaw) exprMarker()            {}
func (r AstRaw) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Raw.
func (AstRaw) FromUntyped(node *SyntaxNode) (AstRaw, bool) {
	if node.Kind() == kindRaw {
		return AstRaw{node}, true
	}
	return AstRaw{}, false
}

// Lines returns the lines in the raw block.
func (r AstRaw) Lines() []AstText {
	var lines []AstText
	for _, child := range r.node.Children() {
		if t, ok := (AstText{}).FromUntyped(child); ok {
			lines = append(lines, t)
		}
	}
	return lines
}

// Lang returns an optional identifier specifying the language to syntax-highlight in.
func (r AstRaw) Lang() (AstRawLang, bool) {
	// Only blocky literals are supposed to contain a language
	delim, ok := tryCastFirst(r.node, (AstRawDelim{}).FromUntyped)
	if !ok || len(delim.node.Text()) < 3 {
		return AstRawLang{}, false
	}
	return tryCastFirst(r.node, (AstRawLang{}).FromUntyped)
}

// Block returns whether the raw text should be displayed in a separate block.
func (r AstRaw) Block() bool {
	delim, ok := tryCastFirst(r.node, (AstRawDelim{}).FromUntyped)
	if !ok || len(delim.node.Text()) < 3 {
		return false
	}
	for _, child := range r.node.Children() {
		if child.Kind() == kindRawTrimmed {
			text := child.Text()
			for _, c := range text {
				if c == '\n' || c == '\r' {
					return true
				}
			}
		}
	}
	return false
}

// RawLang is a language tag at the start of raw element: ``typ ``.
type AstRawLang struct{ node *SyntaxNode }

func (l AstRawLang) ToUntyped() *SyntaxNode { return l.node }
func (l AstRawLang) AstSpan() Span          { return l.node.Span() }

// FromUntyped converts an untyped node to RawLang.
func (AstRawLang) FromUntyped(node *SyntaxNode) (AstRawLang, bool) {
	if node.Kind() == kindRawLang {
		return AstRawLang{node}, true
	}
	return AstRawLang{}, false
}

// Get returns the language tag.
func (l AstRawLang) Get() string {
	return l.node.Text()
}

// RawDelim is a raw delimiter in single or 3+ backticks.
type AstRawDelim struct{ node *SyntaxNode }

func (d AstRawDelim) ToUntyped() *SyntaxNode { return d.node }
func (d AstRawDelim) AstSpan() Span          { return d.node.Span() }

// FromUntyped converts an untyped node to RawDelim.
func (AstRawDelim) FromUntyped(node *SyntaxNode) (AstRawDelim, bool) {
	if node.Kind() == kindRawDelim {
		return AstRawDelim{node}, true
	}
	return AstRawDelim{}, false
}

// Link is a hyperlink: `https://typst.org`.
type AstLink struct{ node *SyntaxNode }

func (l AstLink) ToUntyped() *SyntaxNode { return l.node }
func (l AstLink) AstSpan() Span          { return l.node.Span() }
func (l AstLink) exprMarker()            {}
func (l AstLink) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Link.
func (AstLink) FromUntyped(node *SyntaxNode) (AstLink, bool) {
	if node.Kind() == kindLink {
		return AstLink{node}, true
	}
	return AstLink{}, false
}

// Get returns the URL.
func (l AstLink) Get() string {
	return l.node.Text()
}

// Label is a label: `<intro>`.
type AstLabel struct{ node *SyntaxNode }

func (l AstLabel) ToUntyped() *SyntaxNode { return l.node }
func (l AstLabel) AstSpan() Span          { return l.node.Span() }
func (l AstLabel) exprMarker()            {}
func (l AstLabel) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Label.
func (AstLabel) FromUntyped(node *SyntaxNode) (AstLabel, bool) {
	if node.Kind() == kindLabel {
		return AstLabel{node}, true
	}
	return AstLabel{}, false
}

// Get returns the label's text (without angle brackets).
func (l AstLabel) Get() string {
	text := l.node.Text()
	text = strings.TrimPrefix(text, "<")
	text = strings.TrimSuffix(text, ">")
	return text
}

// Ref is a reference: `@target`, `@target[..]`.
type AstRef struct{ node *SyntaxNode }

func (r AstRef) ToUntyped() *SyntaxNode { return r.node }
func (r AstRef) AstSpan() Span          { return r.node.Span() }
func (r AstRef) exprMarker()            {}
func (r AstRef) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Ref.
func (AstRef) FromUntyped(node *SyntaxNode) (AstRef, bool) {
	if node.Kind() == kindRef {
		return AstRef{node}, true
	}
	return AstRef{}, false
}

// Target returns the target of the reference.
func (r AstRef) Target() string {
	for _, child := range r.node.Children() {
		if child.Kind() == kindRefMarker {
			return strings.TrimPrefix(child.Text(), "@")
		}
	}
	return ""
}

// Supplement returns the supplement content block, if any.
func (r AstRef) Supplement() (AstContentBlock, bool) {
	return tryCastLast(r.node, (AstContentBlock{}).FromUntyped)
}

// Heading is a section heading: `= Introduction`.
type AstHeading struct{ node *SyntaxNode }

func (h AstHeading) ToUntyped() *SyntaxNode { return h.node }
func (h AstHeading) AstSpan() Span          { return h.node.Span() }
func (h AstHeading) exprMarker()            {}
func (h AstHeading) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Heading.
func (AstHeading) FromUntyped(node *SyntaxNode) (AstHeading, bool) {
	if node.Kind() == kindHeading {
		return AstHeading{node}, true
	}
	return AstHeading{}, false
}

// Body returns the contents of the heading.
func (h AstHeading) Body() AstMarkup {
	return castFirst(h.node, (AstMarkup{}).FromUntyped)
}

// Depth returns the section depth (number of equals signs).
func (h AstHeading) Depth() int {
	for _, child := range h.node.Children() {
		if child.Kind() == kindHeadingMarker {
			return child.Len()
		}
	}
	return 1
}

// ListItem is an item in a bullet list: `- ...`.
type AstListItem struct{ node *SyntaxNode }

func (l AstListItem) ToUntyped() *SyntaxNode { return l.node }
func (l AstListItem) AstSpan() Span          { return l.node.Span() }
func (l AstListItem) exprMarker()            {}
func (l AstListItem) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to ListItem.
func (AstListItem) FromUntyped(node *SyntaxNode) (AstListItem, bool) {
	if node.Kind() == kindListItem {
		return AstListItem{node}, true
	}
	return AstListItem{}, false
}

// Body returns the contents of the list item.
func (l AstListItem) Body() AstMarkup {
	return castFirst(l.node, (AstMarkup{}).FromUntyped)
}

// EnumItem is an item in an enumeration (numbered list): `+ ...` or `1. ...`.
type AstEnumItem struct{ node *SyntaxNode }

func (e AstEnumItem) ToUntyped() *SyntaxNode { return e.node }
func (e AstEnumItem) AstSpan() Span          { return e.node.Span() }
func (e AstEnumItem) exprMarker()            {}
func (e AstEnumItem) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to EnumItem.
func (AstEnumItem) FromUntyped(node *SyntaxNode) (AstEnumItem, bool) {
	if node.Kind() == kindEnumItem {
		return AstEnumItem{node}, true
	}
	return AstEnumItem{}, false
}

// Number returns the explicit numbering, if any.
func (e AstEnumItem) Number() (uint64, bool) {
	for _, child := range e.node.Children() {
		if child.Kind() == kindEnumMarker {
			text := strings.TrimSuffix(child.Text(), ".")
			if text == "+" {
				return 0, false
			}
			var n uint64
			for _, c := range text {
				if c >= '0' && c <= '9' {
					n = n*10 + uint64(c-'0')
				} else {
					return 0, false
				}
			}
			return n, true
		}
	}
	return 0, false
}

// Body returns the contents of the enum item.
func (e AstEnumItem) Body() AstMarkup {
	return castFirst(e.node, (AstMarkup{}).FromUntyped)
}

// TermItem is an item in a term list: `/ Term: Details`.
type AstTermItem struct{ node *SyntaxNode }

func (t AstTermItem) ToUntyped() *SyntaxNode { return t.node }
func (t AstTermItem) AstSpan() Span          { return t.node.Span() }
func (t AstTermItem) exprMarker()            {}
func (t AstTermItem) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to TermItem.
func (AstTermItem) FromUntyped(node *SyntaxNode) (AstTermItem, bool) {
	if node.Kind() == kindTermItem {
		return AstTermItem{node}, true
	}
	return AstTermItem{}, false
}

// Term returns the term described by the item.
func (t AstTermItem) Term() AstMarkup {
	return castFirst(t.node, (AstMarkup{}).FromUntyped)
}

// Description returns the description of the term.
func (t AstTermItem) Description() AstMarkup {
	return castLast(t.node, (AstMarkup{}).FromUntyped)
}
