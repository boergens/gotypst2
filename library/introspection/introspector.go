package introspection


type Introspector struct {
	PagesField uint
	PageNumberings []*Numbering
	PageSupplements []Content
	Elems []Pair
	Keys MultiMap
	Locations FxHashMap
	Labels MultiMap
	HTMLIds FxHashMap
	Queries QueryCache
}

type IntrospectorBuilder struct {
	Pages uint
	PageNumberings []*Numbering
	PageSupplements []Content
	HTMLIds FxHashMap
	Seen FxHashSet
	Insertions MultiMap
	Keys MultiMap
	Locations FxHashMap
	Labels MultiMap
}

type HtmlPosition struct {
	ElementField []uint
	Inner *InnerHtmlPosition
}

type InnerHtmlPosition interface { isInnerHtmlPosition() }

type InnerHtmlPositionFrame struct { V Point }
type InnerHtmlPositionCharacter struct { V uint }

func (InnerHtmlPositionFrame) isInnerHtmlPosition() {}
func (InnerHtmlPositionCharacter) isInnerHtmlPosition() {}

type DocumentPosition interface { isDocumentPosition() }

type DocumentPositionPaged struct { V Position }
type DocumentPositionHTML struct { V HtmlPosition }

func (DocumentPositionPaged) isDocumentPosition() {}
func (DocumentPositionHTML) isDocumentPosition() {}

type ComemoSurface struct{}

type ComemoSurfaceMut struct{}

func (r ComemoSurface) Query(selector Selector) []Content { panic("unimplemented") }

func (r ComemoSurface) QueryFirst(selector Selector) *Content { panic("unimplemented") }

func (r ComemoSurface) QueryUnique(selector Selector) (Content, error) { panic("unimplemented") }

func (r ComemoSurface) QueryLabel(label Label) (Content, error) { panic("unimplemented") }

func (r ComemoSurface) QueryCountBefore(selector Selector, end Location) uint { panic("unimplemented") }

func (r ComemoSurface) Pages() NonZeroUsize { panic("unimplemented") }

func (r ComemoSurface) Page(location Location) NonZeroUsize { panic("unimplemented") }

func (r ComemoSurface) Position(location Location) DocumentPosition { panic("unimplemented") }

func (r ComemoSurface) PageNumbering(location Location) *Numbering { panic("unimplemented") }

func (r ComemoSurface) PageSupplement(location Location) Content { panic("unimplemented") }

func (r ComemoSurface) HTMLID(location Location) *string { panic("unimplemented") }

func (r ComemoSurface) Locator(key uint64, anchor Location) *Location { panic("unimplemented") }

func (r ComemoSurfaceMut) Query(selector Selector) []Content { panic("unimplemented") }

func (r ComemoSurfaceMut) QueryFirst(selector Selector) *Content { panic("unimplemented") }

func (r ComemoSurfaceMut) QueryUnique(selector Selector) (Content, error) { panic("unimplemented") }

func (r ComemoSurfaceMut) QueryLabel(label Label) (Content, error) { panic("unimplemented") }

func (r ComemoSurfaceMut) QueryCountBefore(selector Selector, end Location) uint { panic("unimplemented") }

func (r ComemoSurfaceMut) Pages() NonZeroUsize { panic("unimplemented") }

func (r ComemoSurfaceMut) Page(location Location) NonZeroUsize { panic("unimplemented") }

func (r ComemoSurfaceMut) Position(location Location) DocumentPosition { panic("unimplemented") }

func (r ComemoSurfaceMut) PageNumbering(location Location) *Numbering { panic("unimplemented") }

func (r ComemoSurfaceMut) PageSupplement(location Location) Content { panic("unimplemented") }

func (r ComemoSurfaceMut) HTMLID(location Location) *string { panic("unimplemented") }

func (r ComemoSurfaceMut) Locator(key uint64, anchor Location) *Location { panic("unimplemented") }

func (r HtmlPosition) New(element []uint) HtmlPosition { panic("unimplemented") }

func (r HtmlPosition) AtChar(offset uint) HtmlPosition { panic("unimplemented") }

func (r HtmlPosition) InFrame(point Point) HtmlPosition { panic("unimplemented") }

func (r HtmlPosition) Details() *InnerHtmlPosition { panic("unimplemented") }

func (r HtmlPosition) Element() ImplIterator { panic("unimplemented") }

func (r Introspector) All() ImplIterator { panic("unimplemented") }

func (r Introspector) LabelCount(label Label) uint { panic("unimplemented") }

func (r *Introspector) SetHTMLIds(htmlIds FxHashMap) {}

func (r Introspector) Query(selector Selector) []Content { panic("unimplemented") }

func (r Introspector) QueryFirst(selector Selector) *Content { panic("unimplemented") }

func (r Introspector) QueryUnique(selector Selector) (Content, error) { panic("unimplemented") }

func (r Introspector) QueryLabel(label Label) (Content, error) { panic("unimplemented") }

func (r Introspector) QueryCountBefore(selector Selector, end Location) uint { panic("unimplemented") }

func (r Introspector) Pages() NonZeroUsize { panic("unimplemented") }

func (r Introspector) Page(location Location) NonZeroUsize { panic("unimplemented") }

func (r Introspector) Position(location Location) DocumentPosition { panic("unimplemented") }

func (r Introspector) PageNumbering(location Location) *Numbering { panic("unimplemented") }

func (r Introspector) PageSupplement(location Location) Content { panic("unimplemented") }

func (r Introspector) HTMLID(location Location) *string { panic("unimplemented") }

func (r Introspector) Locator(key uint64, anchor Location) *Location { panic("unimplemented") }

func (r IntrospectorBuilder) New() IntrospectorBuilder { panic("unimplemented") }

func (r *IntrospectorBuilder) DiscoverInFrame(sink []Pair, frame Frame, ts Transform, toPos interface{}) {}

func (r *IntrospectorBuilder) DiscoverInTag(sink []Pair, tag Tag, position DocumentPosition) {}

func (r *IntrospectorBuilder) RegisterInsertion(parent Location, nested []Pair) {}

func (r *IntrospectorBuilder) Finalize(root []Pair) Introspector { panic("unimplemented") }
