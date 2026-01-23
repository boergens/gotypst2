package model


type OutlineElem struct {
	Title Settable
	Target Settable
	Depth Settable
	Indent Settable
}

type OutlineNode struct {
	Entry interface{}
	Level NonZeroUsize
	Children []OutlineNode
}

type OutlineIndent interface { isOutlineIndent() }

type OutlineIndentRel struct { V Rel }
type OutlineIndentFunc struct { V Func }

func (OutlineIndentRel) isOutlineIndent() {}
func (OutlineIndentFunc) isOutlineIndent() {}

type Outlinable interface {
	Outlined() bool
	Level() NonZeroUsize
	Prefix(numbers Content) Content
	Body() Content
}

type OutlineEntry struct {
	Level NonZeroUsize
	Element Content
	Fill Settable
}

type PackedOutline struct{}

type PrefixInfo struct{}

func (r OutlineElem) New() OutlineElem { panic("unimplemented") }

func (r *OutlineElem) WithTitle(title Smart) OutlineElem { panic("unimplemented") }

func (r *OutlineElem) WithTarget(target LocatableSelector) OutlineElem { panic("unimplemented") }

func (r *OutlineElem) WithDepth(depth *NonZeroUsize) OutlineElem { panic("unimplemented") }

func (r *OutlineElem) WithIndent(indent Smart) OutlineElem { panic("unimplemented") }

func (r OutlineElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r OutlineElem) Scope() Scope { panic("unimplemented") }

func (r OutlineEntry) New(level NonZeroUsize, element Content) OutlineEntry { panic("unimplemented") }

func (r *OutlineEntry) WithFill(fill *Content) OutlineEntry { panic("unimplemented") }

func (r OutlineEntry) Indented(engine Engine, context Tracked, span Span, prefix *Content, inner Content, gap Length) (Content, error) { panic("unimplemented") }

func (r OutlineEntry) Prefix(engine Engine, context Tracked, span Span) (*Content, error) { panic("unimplemented") }

func (r OutlineEntry) Inner(engine Engine, context Tracked, span Span) (Content, error) { panic("unimplemented") }

func (r OutlineEntry) Body() (Content, error) { panic("unimplemented") }

func (r OutlineEntry) Page(engine Engine, context Tracked, span Span) (Content, error) { panic("unimplemented") }

func (r OutlineEntry) Constructor() *NativeFuncData { panic("unimplemented") }

func (r OutlineEntry) Scope() Scope { panic("unimplemented") }

func (r OutlineEntry) BuildInner(context Tracked, span Span, body Content, page Content) (Content, error) { panic("unimplemented") }

func (r OutlineEntry) ElementLocation() (Location, error) { panic("unimplemented") }

func (r OutlineNode) BuildTree(flat ImplIntoIterator) []OutlineNode { panic("unimplemented") }

func (r PackedOutline) RealizeTitle(styles StyleChain) *Content { panic("unimplemented") }

func (r PackedOutline) RealizeFlat(engine Engine, styles StyleChain) ([]Packed, error) { panic("unimplemented") }

func (r PackedOutline) RealizeTree(engine Engine, styles StyleChain) ([]OutlineNode, error) { panic("unimplemented") }

func (r PackedOutline) ShowSet(styles StyleChain) Styles { panic("unimplemented") }

func (r PrefixInfo) New(key Location, level NonZeroUsize, inset Abs) PrefixInfo { panic("unimplemented") }
