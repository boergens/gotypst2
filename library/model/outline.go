package model

type OutlineElem struct {
	Title  Settable
	Target Settable
	Depth  Settable
	Indent Settable
}

type OutlineNode struct {
	Entry    interface{}
	Level    NonZeroUsize
	Children []OutlineNode
}

type OutlineIndent int

type Outlinable interface{}

type OutlineEntry struct {
	Level   NonZeroUsize
	Element Content
	Fill    Settable
}

type PackedOutline struct{}

type PrefixInfo struct{}

func (r OutlineElem) New() OutlineElem { panic("unimplemented") }

func (r OutlineElem) WithTitle(title Smart) OutlineElem { panic("unimplemented") }

func (r OutlineElem) WithTarget(target LocatableSelector) OutlineElem { panic("unimplemented") }

func (r OutlineElem) WithDepth(depth *NonZeroUsize) OutlineElem { panic("unimplemented") }

func (r OutlineElem) WithIndent(indent Smart) OutlineElem { panic("unimplemented") }

func (r OutlineElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r OutlineElem) Scope() Scope { panic("unimplemented") }

func (r OutlineEntry) New(level NonZeroUsize, element Content) OutlineEntry { panic("unimplemented") }

func (r OutlineEntry) WithFill(fill *Content) OutlineEntry { panic("unimplemented") }

func (r OutlineEntry) Indented(engine Engine, context Tracked, span Span, prefix *Content, inner Content, gap Length) SourceResult {
	panic("unimplemented")
}

func (r OutlineEntry) Prefix(engine Engine, context Tracked, span Span) SourceResult {
	panic("unimplemented")
}

func (r OutlineEntry) Inner(engine Engine, context Tracked, span Span) SourceResult {
	panic("unimplemented")
}

func (r OutlineEntry) Body() StrResult { panic("unimplemented") }

func (r OutlineEntry) Page(engine Engine, context Tracked, span Span) SourceResult {
	panic("unimplemented")
}

func (r OutlineEntry) Constructor() *NativeFuncData { panic("unimplemented") }

func (r OutlineEntry) Scope() Scope { panic("unimplemented") }

func (r OutlineEntry) BuildInner(context Tracked, span Span, body Content, page Content) SourceResult {
	panic("unimplemented")
}

func (r OutlineEntry) ElementLocation() HintedStrResult { panic("unimplemented") }

func (r OutlineNode) BuildTree(flat ImplIntoIterator) []OutlineNode { panic("unimplemented") }

func (r PackedOutline) RealizeTitle(styles StyleChain) *Content { panic("unimplemented") }

func (r PackedOutline) RealizeFlat(engine Engine, styles StyleChain) SourceResult {
	panic("unimplemented")
}

func (r PackedOutline) RealizeTree(engine Engine, styles StyleChain) SourceResult {
	panic("unimplemented")
}

func (r PackedOutline) ShowSet(styles StyleChain) Styles { panic("unimplemented") }

func (r PrefixInfo) New(key Location, level NonZeroUsize, inset Abs) PrefixInfo {
	panic("unimplemented")
}
