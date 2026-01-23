package model


type FootnoteElem struct {
	Numbering Settable
	Body FootnoteBody
}

type FootnoteBody interface { isFootnoteBody() }

type FootnoteBodyContent struct { V Content }
type FootnoteBodyReference struct { V Label }

func (FootnoteBodyContent) isFootnoteBody() {}
func (FootnoteBodyReference) isFootnoteBody() {}

type FootnoteEntry struct {
	Note Packed
	Separator Settable
	Clearance Settable
	Gap Settable
	Indent Settable
}

type FootnoteMarker struct{}

type PackedFootnote struct{}

type PackedFootnoteEntry struct{}

func (r FootnoteElem) New(body FootnoteBody) FootnoteElem { panic("unimplemented") }

func (r *FootnoteElem) WithNumbering(numbering Numbering) FootnoteElem { panic("unimplemented") }

func (r FootnoteElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r FootnoteElem) Scope() Scope { panic("unimplemented") }

func (r FootnoteElem) AltText(styles StyleChain, num string) string { panic("unimplemented") }

func (r FootnoteElem) WithContent(content Content) FootnoteElem { panic("unimplemented") }

func (r FootnoteElem) WithLabel(label Label) FootnoteElem { panic("unimplemented") }

func (r FootnoteElem) IntoRef(label Label) FootnoteElem { panic("unimplemented") }

func (r FootnoteElem) IsRef() bool { panic("unimplemented") }

func (r FootnoteElem) BodyContent() *Content { panic("unimplemented") }

func (r FootnoteEntry) New(note Packed) FootnoteEntry { panic("unimplemented") }

func (r *FootnoteEntry) WithSeparator(separator Content) FootnoteEntry { panic("unimplemented") }

func (r *FootnoteEntry) WithClearance(clearance Length) FootnoteEntry { panic("unimplemented") }

func (r *FootnoteEntry) WithGap(gap Length) FootnoteEntry { panic("unimplemented") }

func (r *FootnoteEntry) WithIndent(indent Length) FootnoteEntry { panic("unimplemented") }

func (r FootnoteMarker) New() FootnoteMarker { panic("unimplemented") }

func (r PackedFootnote) Realize(engine Engine, styles StyleChain) (interface{}, error) { panic("unimplemented") }

func (r PackedFootnote) DeclarationLocation(engine Engine) (Location, error) { panic("unimplemented") }

func (r PackedFootnote) Update() *CounterUpdate { panic("unimplemented") }

func (r PackedFootnoteEntry) Realize(engine Engine, styles StyleChain) (interface{}, error) { panic("unimplemented") }

func (r PackedFootnoteEntry) ShowSet(p0 StyleChain) Styles { panic("unimplemented") }
