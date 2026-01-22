package syntax

import "strings"

// Tag is a syntax highlighting tag.
type Tag int

const (
	// TagComment is a line or block comment.
	TagComment Tag = iota
	// TagPunctuation is punctuation in code.
	TagPunctuation
	// TagEscape is an escape sequence or shorthand.
	TagEscape
	// TagStrong is strong markup.
	TagStrong
	// TagEmph is emphasized markup.
	TagEmph
	// TagLink is a hyperlink.
	TagLink
	// TagRaw is raw text.
	TagRaw
	// TagLabel is a label.
	TagLabel
	// TagRef is a reference to a label.
	TagRef
	// TagHeading is a section heading.
	TagHeading
	// TagListMarker is a marker of a list, enumeration, or term list.
	TagListMarker
	// TagListTerm is a term in a term list.
	TagListTerm
	// TagMathDelimiter is the delimiters of an equation.
	TagMathDelimiter
	// TagMathOperator is an operator with special meaning in an equation.
	TagMathOperator
	// TagKeyword is a keyword.
	TagKeyword
	// TagOperator is an operator in code.
	TagOperator
	// TagNumber is a numeric literal.
	TagNumber
	// TagString is a string literal.
	TagString
	// TagFunction is a function or method name.
	TagFunction
	// TagInterpolated is an interpolated variable in markup or math.
	TagInterpolated
	// TagError is a syntax error.
	TagError
)

// TagList is the list of all tags, in the same order as they are defined.
var TagList = []Tag{
	TagComment,
	TagPunctuation,
	TagEscape,
	TagStrong,
	TagEmph,
	TagLink,
	TagRaw,
	TagLabel,
	TagRef,
	TagHeading,
	TagListMarker,
	TagListTerm,
	TagMathDelimiter,
	TagMathOperator,
	TagKeyword,
	TagOperator,
	TagNumber,
	TagString,
	TagFunction,
	TagInterpolated,
	TagError,
}

// TmScope returns the recommended TextMate grammar scope for the highlighting tag.
func (t Tag) TmScope() string {
	switch t {
	case TagComment:
		return "comment.typst"
	case TagPunctuation:
		return "punctuation.typst"
	case TagEscape:
		return "constant.character.escape.typst"
	case TagStrong:
		return "markup.bold.typst"
	case TagEmph:
		return "markup.italic.typst"
	case TagLink:
		return "markup.underline.link.typst"
	case TagRaw:
		return "markup.raw.typst"
	case TagMathDelimiter:
		return "punctuation.definition.math.typst"
	case TagMathOperator:
		return "keyword.operator.math.typst"
	case TagHeading:
		return "markup.heading.typst"
	case TagListMarker:
		return "punctuation.definition.list.typst"
	case TagListTerm:
		return "markup.list.term.typst"
	case TagLabel:
		return "entity.name.label.typst"
	case TagRef:
		return "markup.other.reference.typst"
	case TagKeyword:
		return "keyword.typst"
	case TagOperator:
		return "keyword.operator.typst"
	case TagNumber:
		return "constant.numeric.typst"
	case TagString:
		return "string.quoted.double.typst"
	case TagFunction:
		return "entity.name.function.typst"
	case TagInterpolated:
		return "meta.interpolation.typst"
	case TagError:
		return "invalid.typst"
	default:
		return ""
	}
}

// CSSClass returns the recommended CSS class for the highlighting tag.
func (t Tag) CSSClass() string {
	switch t {
	case TagComment:
		return "typ-comment"
	case TagPunctuation:
		return "typ-punct"
	case TagEscape:
		return "typ-escape"
	case TagStrong:
		return "typ-strong"
	case TagEmph:
		return "typ-emph"
	case TagLink:
		return "typ-link"
	case TagRaw:
		return "typ-raw"
	case TagLabel:
		return "typ-label"
	case TagRef:
		return "typ-ref"
	case TagHeading:
		return "typ-heading"
	case TagListMarker:
		return "typ-marker"
	case TagListTerm:
		return "typ-term"
	case TagMathDelimiter:
		return "typ-math-delim"
	case TagMathOperator:
		return "typ-math-op"
	case TagKeyword:
		return "typ-key"
	case TagOperator:
		return "typ-op"
	case TagNumber:
		return "typ-num"
	case TagString:
		return "typ-str"
	case TagFunction:
		return "typ-func"
	case TagInterpolated:
		return "typ-pol"
	case TagError:
		return "typ-error"
	default:
		return ""
	}
}

// Highlight determines the highlight tag of a linked syntax node.
// Returns the tag and true if the node should be highlighted, or false otherwise.
func Highlight(node *LinkedNode) (Tag, bool) {
	switch node.Kind() {
	case Markup:
		parentKind, hasParent := node.ParentKind()
		if hasParent && parentKind == TermItem {
			nextKind, hasNext := node.NextSiblingKind()
			if hasNext && nextKind == Colon {
				return TagListTerm, true
			}
		}
		return 0, false
	case Text:
		return 0, false
	case Space:
		return 0, false
	case Linebreak:
		return TagEscape, true
	case Parbreak:
		return 0, false
	case Escape:
		return TagEscape, true
	case Shorthand:
		return TagEscape, true
	case SmartQuote:
		return 0, false
	case Strong:
		return TagStrong, true
	case Emph:
		return TagEmph, true
	case Raw:
		return TagRaw, true
	case RawLang:
		return 0, false
	case RawTrimmed:
		return 0, false
	case RawDelim:
		return 0, false
	case Link:
		return TagLink, true
	case Label:
		return TagLabel, true
	case Ref:
		return TagRef, true
	case RefMarker:
		return 0, false
	case Heading:
		return TagHeading, true
	case HeadingMarker:
		return 0, false
	case ListItem:
		return 0, false
	case ListMarker:
		return TagListMarker, true
	case EnumItem:
		return 0, false
	case EnumMarker:
		return TagListMarker, true
	case TermItem:
		return 0, false
	case TermMarker:
		return TagListMarker, true
	case Equation:
		return 0, false

	case Math:
		return 0, false
	case MathText:
		return 0, false
	case MathIdent:
		return highlightIdent(node)
	case MathShorthand:
		return TagEscape, true
	case MathAlignPoint:
		return TagMathOperator, true
	case MathDelimited:
		return 0, false
	case MathAttach:
		return 0, false
	case MathFrac:
		return 0, false
	case MathRoot:
		return 0, false
	case MathPrimes:
		return TagMathOperator, true

	case Hash:
		return highlightHash(node)
	case LeftBrace:
		return TagPunctuation, true
	case RightBrace:
		return TagPunctuation, true
	case LeftBracket:
		return TagPunctuation, true
	case RightBracket:
		return TagPunctuation, true
	case LeftParen:
		return TagPunctuation, true
	case RightParen:
		return TagPunctuation, true
	case Comma:
		return TagPunctuation, true
	case Semicolon:
		return TagPunctuation, true
	case Colon:
		return TagPunctuation, true
	case Star:
		parentKind, hasParent := node.ParentKind()
		if hasParent && parentKind == Strong {
			return 0, false
		}
		return TagOperator, true
	case Underscore:
		parentKind, hasParent := node.ParentKind()
		if hasParent && parentKind == MathAttach {
			return TagMathOperator, true
		}
		return 0, false
	case Dollar:
		return TagMathDelimiter, true
	case Plus:
		return TagOperator, true
	case Minus:
		return TagOperator, true
	case Slash:
		parentKind, hasParent := node.ParentKind()
		if hasParent && parentKind == MathFrac {
			return TagMathOperator, true
		}
		return TagOperator, true
	case Hat:
		return TagMathOperator, true
	case Dot:
		return TagPunctuation, true
	case Eq:
		parentKind, hasParent := node.ParentKind()
		if hasParent && parentKind == Heading {
			return 0, false
		}
		return TagOperator, true
	case EqEq:
		return TagOperator, true
	case ExclEq:
		return TagOperator, true
	case Lt:
		return TagOperator, true
	case LtEq:
		return TagOperator, true
	case Gt:
		return TagOperator, true
	case GtEq:
		return TagOperator, true
	case PlusEq:
		return TagOperator, true
	case HyphEq:
		return TagOperator, true
	case StarEq:
		return TagOperator, true
	case SlashEq:
		return TagOperator, true
	case Dots:
		return TagOperator, true
	case Arrow:
		return TagOperator, true
	case Root:
		return TagMathOperator, true
	case Bang:
		return 0, false

	case Not:
		return TagKeyword, true
	case And:
		return TagKeyword, true
	case Or:
		return TagKeyword, true
	case None:
		return TagKeyword, true
	case Auto:
		return TagKeyword, true
	case Let:
		return TagKeyword, true
	case Set:
		return TagKeyword, true
	case Show:
		return TagKeyword, true
	case Context:
		return TagKeyword, true
	case If:
		return TagKeyword, true
	case Else:
		return TagKeyword, true
	case For:
		return TagKeyword, true
	case In:
		return TagKeyword, true
	case While:
		return TagKeyword, true
	case Break:
		return TagKeyword, true
	case Continue:
		return TagKeyword, true
	case Return:
		return TagKeyword, true
	case Import:
		return TagKeyword, true
	case Include:
		return TagKeyword, true
	case As:
		return TagKeyword, true

	case Code:
		return 0, false
	case Ident:
		return highlightIdent(node)
	case Bool:
		return TagKeyword, true
	case Int:
		return TagNumber, true
	case Float:
		return TagNumber, true
	case Numeric:
		return TagNumber, true
	case Str:
		return TagString, true
	case CodeBlock:
		return 0, false
	case ContentBlock:
		return 0, false
	case Parenthesized:
		return 0, false
	case Array:
		return 0, false
	case Dict:
		return 0, false
	case Named:
		return 0, false
	case Keyed:
		return 0, false
	case Unary:
		return 0, false
	case Binary:
		return 0, false
	case FieldAccess:
		return 0, false
	case FuncCall:
		return 0, false
	case Args:
		return 0, false
	case Spread:
		return 0, false
	case Closure:
		return 0, false
	case Params:
		return 0, false
	case LetBinding:
		return 0, false
	case SetRule:
		return 0, false
	case ShowRule:
		return 0, false
	case Contextual:
		return 0, false
	case Conditional:
		return 0, false
	case WhileLoop:
		return 0, false
	case ForLoop:
		return 0, false
	case ModuleImport:
		return 0, false
	case ImportItems:
		return 0, false
	case ImportItemPath:
		return 0, false
	case RenamedImportItem:
		return 0, false
	case ModuleInclude:
		return 0, false
	case LoopBreak:
		return 0, false
	case LoopContinue:
		return 0, false
	case FuncReturn:
		return 0, false
	case Destructuring:
		return 0, false
	case DestructAssignment:
		return 0, false

	case Shebang:
		return TagComment, true
	case LineComment:
		return TagComment, true
	case BlockComment:
		return TagComment, true
	case Error:
		return TagError, true
	case End:
		return 0, false
	}

	return 0, false
}

// highlightIdent highlights an identifier based on context.
func highlightIdent(node *LinkedNode) (Tag, bool) {
	// Are we directly before an argument list?
	nextLeaf := node.NextLeaf()
	if nextLeaf != nil {
		_, nodeEnd := node.Range()
		if nodeEnd == nextLeaf.Offset() {
			nextKind := nextLeaf.Kind()
			nextParentKind, hasParent := nextLeaf.ParentKind()
			if nextKind == LeftParen && hasParent && (nextParentKind == Args || nextParentKind == Params) {
				return TagFunction, true
			}
			if nextKind == LeftBracket && hasParent && nextParentKind == ContentBlock {
				return TagFunction, true
			}
		}
	}

	// Are we in math?
	if node.Kind() == MathIdent {
		return TagInterpolated, true
	}

	// Find the first non-field access ancestor.
	ancestor := node
	for {
		parentKind, hasParent := ancestor.ParentKind()
		if !hasParent || parentKind != FieldAccess {
			break
		}
		parent := ancestor.Parent()
		if parent == nil {
			break
		}
		ancestor = parent
	}

	// Are we directly before or behind a show rule colon?
	ancestorParentKind, hasAncestorParent := ancestor.ParentKind()
	if hasAncestorParent && ancestorParentKind == ShowRule {
		if nextLeaf != nil && nextLeaf.Kind() == Colon {
			return TagFunction, true
		}
		prevLeaf := node.PrevLeaf()
		if prevLeaf != nil && prevLeaf.Kind() == Colon {
			return TagFunction, true
		}
	}

	// Are we (or an ancestor field access) directly after a hash.
	ancestorPrev := ancestor.PrevLeaf()
	if ancestorPrev != nil && ancestorPrev.Kind() == Hash {
		return TagInterpolated, true
	}

	// Are we behind a dot, that is behind another identifier?
	prev := node.PrevLeaf()
	if prev == nil {
		return 0, false
	}
	if prev.Kind() == Dot {
		prevPrev := prev.PrevLeaf()
		if prevPrev == nil {
			return 0, false
		}
		if isIdentNode(prevPrev) {
			return highlightIdent(prevPrev)
		}
	}

	return 0, false
}

// highlightHash highlights a hash based on context.
func highlightHash(node *LinkedNode) (Tag, bool) {
	next := node.NextSibling()
	if next == nil {
		return 0, false
	}
	expr, ok := exprFromNode(next.Deref())
	if !ok {
		return 0, false
	}
	if !ExprHash(expr) {
		return 0, false
	}
	leaf := next.LeftmostLeaf()
	if leaf == nil {
		return 0, false
	}
	return Highlight(leaf)
}

// isIdentNode returns whether the node is one of the two identifier nodes.
func isIdentNode(node *LinkedNode) bool {
	k := node.Kind()
	return k == Ident || k == MathIdent
}

// HighlightHTML highlights a node to an HTML code element.
// This uses the CSS classes from Tag.CSSClass.
func HighlightHTML(root *SyntaxNode) string {
	var buf strings.Builder
	buf.WriteString("<code>")
	node := NewLinkedNode(root)
	highlightHTMLImpl(&buf, node)
	buf.WriteString("</code>")
	return buf.String()
}

// highlightHTMLImpl highlights one source node, emitting HTML.
func highlightHTMLImpl(html *strings.Builder, node *LinkedNode) {
	span := false
	if tag, ok := Highlight(node); ok && tag != TagError {
		span = true
		html.WriteString("<span class=\"")
		html.WriteString(tag.CSSClass())
		html.WriteString("\">")
	}

	text := node.Text()
	if text != "" {
		for _, c := range text {
			switch c {
			case '<':
				html.WriteString("&lt;")
			case '>':
				html.WriteString("&gt;")
			case '&':
				html.WriteString("&amp;")
			case '\'':
				html.WriteString("&#39;")
			case '"':
				html.WriteString("&quot;")
			default:
				html.WriteRune(c)
			}
		}
	} else {
		for _, child := range node.Children() {
			highlightHTMLImpl(html, child)
		}
	}

	if span {
		html.WriteString("</span>")
	}
}
