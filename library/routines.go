package library

// Routines defines implementation of various Typst compiler routines as a table
// of function pointers. This is essentially dynamic linking and done to allow
// for crate splitting.
type Routines struct {
	Rules          NativeRuleMap
	EvalString     func(routines *Routines, world World, sink *Sink, introspector *Introspector, context *Context, s string, span Span, mode SyntaxMode, scope Scope) (Value, error)
	EvalClosure    func(f *Func, closure *Closure, routines *Routines, world World, introspector *Introspector, traced *Traced, sink *Sink, route *Route, context *Context, args Args) (Value, error)
	Realize        func(kind RealizationKind, engine *Engine, locator *SplitLocator, arenas *Arenas, content *Content, styles StyleChain) ([]Pair, error)
	LayoutFrame    func(engine *Engine, content *Content, locator Locator, styles StyleChain, region Region) (Frame, error)
	HTMLModule     func() Module
	HTMLSpanFilled func(content Content, color Color) Content
}

// RealizationKind defines what kind of realization we are performing.
type RealizationKind interface{ isRealizationKind() }

// RealizationKindLayoutDocument is the root realization for layout. Requires a
// mutable reference to document metadata that will be filled from set document rules.
type RealizationKindLayoutDocument struct {
	Info *DocumentInfo
}

// RealizationKindLayoutFragment is a nested realization in a container (e.g. a block).
// Requires a mutable reference to an enum that will be set to FragmentKindInline
// if the fragment's content was fully inline.
type RealizationKindLayoutFragment struct {
	Kind *FragmentKind
}

// RealizationKindLayoutPar is a nested realization in a paragraph (i.e. a par).
type RealizationKindLayoutPar struct{}

// RealizationKindHtmlDocument is the root realization for HTML. Requires a mutable
// reference to document metadata that will be filled from set document rules.
// The IsPhrasing function checks whether content consists of a "phrasing content"
// HTML element.
type RealizationKindHtmlDocument struct {
	Info       *DocumentInfo
	IsPhrasing func(*Content) bool
}

// RealizationKindHtmlFragment is a nested realization in a container (e.g. a block).
// Requires a mutable reference to an enum that will be set to FragmentKindInline
// if the fragment's content was fully inline.
type RealizationKindHtmlFragment struct {
	Kind       *FragmentKind
	IsPhrasing func(*Content) bool
}

// RealizationKindMath is a realization within math.
type RealizationKindMath struct{}

func (RealizationKindLayoutDocument) isRealizationKind() {}
func (RealizationKindLayoutFragment) isRealizationKind() {}
func (RealizationKindLayoutPar) isRealizationKind()      {}
func (RealizationKindHtmlDocument) isRealizationKind()   {}
func (RealizationKindHtmlFragment) isRealizationKind()   {}
func (RealizationKindMath) isRealizationKind()           {}

// RealizationKindIsHTML reports whether this is a realization for HTML export.
func RealizationKindIsHTML(k RealizationKind) bool {
	switch k.(type) {
	case RealizationKindHtmlDocument, RealizationKindHtmlFragment:
		return true
	default:
		return false
	}
}

// RealizationKindIsFragment reports whether this is a realization for a container.
func RealizationKindIsFragment(k RealizationKind) bool {
	switch k.(type) {
	case RealizationKindLayoutFragment, RealizationKindHtmlFragment:
		return true
	default:
		return false
	}
}

// RealizationKindIsDocument reports whether this is a realization for the whole document.
func RealizationKindIsDocument(k RealizationKind) bool {
	switch k.(type) {
	case RealizationKindLayoutDocument, RealizationKindHtmlDocument:
		return true
	default:
		return false
	}
}

// RealizationKindAsDocumentMut accesses the document info if this is a
// document-level realization. Returns nil otherwise.
func RealizationKindAsDocumentMut(k RealizationKind) *DocumentInfo {
	switch v := k.(type) {
	case RealizationKindLayoutDocument:
		return v.Info
	case RealizationKindHtmlDocument:
		return v.Info
	default:
		return nil
	}
}

// RealizationKindAsFragmentMut accesses the fragment kind if this is a
// container-level realization. Returns nil otherwise.
func RealizationKindAsFragmentMut(k RealizationKind) *FragmentKind {
	switch v := k.(type) {
	case RealizationKindLayoutFragment:
		return v.Kind
	case RealizationKindHtmlFragment:
		return v.Kind
	default:
		return nil
	}
}

// FragmentKind represents the kind of fragment output that realization produced.
type FragmentKind int

const (
	// FragmentKindInline means the fragment's contents were fully inline.
	FragmentKindInline FragmentKind = iota
	// FragmentKindBlock means the fragment contained non-inline content,
	// so inline content was forced into paragraphs.
	FragmentKindBlock
)

// Arenas provides temporary storage arenas for lifetime extension during realization.
// Must be kept live while the content returned from realization is processed.
type Arenas struct {
	Content Arena
	Styles  Arena
	Bump    Bump
}

// Pair is a pair of content and a style chain that applies to it.
type Pair struct {
	Content *Content
	Styles  StyleChain
}
