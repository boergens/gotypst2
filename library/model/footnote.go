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

func (r FootnoteElem) New(body FootnoteBody) FootnoteElem {
	return FootnoteElem{Body: body}
}

func (r *FootnoteElem) WithNumbering(numbering Numbering) FootnoteElem {
	r.Numbering = Settable{Value: numbering, IsSet: true}
	return *r
}

func (r FootnoteElem) Constructor() *NativeFuncData {
	return nil
}

func (r FootnoteElem) Scope() Scope {
	return Scope{}
}

func (r FootnoteElem) AltText(styles StyleChain, num string) string {
	return "Footnote " + num
}

func (r FootnoteElem) WithContent(content Content) FootnoteElem {
	return FootnoteElem{Body: FootnoteBodyContent{V: content}}
}

func (r FootnoteElem) WithLabel(label Label) FootnoteElem {
	return FootnoteElem{Body: FootnoteBodyReference{V: label}}
}

func (r FootnoteElem) IntoRef(label Label) FootnoteElem {
	return FootnoteElem{Body: FootnoteBodyReference{V: label}}
}

func (r FootnoteElem) IsRef() bool {
	_, ok := r.Body.(FootnoteBodyReference)
	return ok
}

func (r FootnoteElem) BodyContent() *Content {
	if c, ok := r.Body.(FootnoteBodyContent); ok {
		return &c.V
	}
	return nil
}

func (r FootnoteEntry) New(note Packed) FootnoteEntry {
	return FootnoteEntry{Note: note}
}

func (r *FootnoteEntry) WithSeparator(separator Content) FootnoteEntry {
	r.Separator = Settable{Value: separator, IsSet: true}
	return *r
}

func (r *FootnoteEntry) WithClearance(clearance Length) FootnoteEntry {
	r.Clearance = Settable{Value: clearance, IsSet: true}
	return *r
}

func (r *FootnoteEntry) WithGap(gap Length) FootnoteEntry {
	r.Gap = Settable{Value: gap, IsSet: true}
	return *r
}

func (r *FootnoteEntry) WithIndent(indent Length) FootnoteEntry {
	r.Indent = Settable{Value: indent, IsSet: true}
	return *r
}

func (r FootnoteMarker) New() FootnoteMarker {
	return FootnoteMarker{}
}

func (r PackedFootnote) Realize(engine Engine, styles StyleChain) (interface{}, error) {
	return nil, nil
}

func (r PackedFootnote) DeclarationLocation(engine Engine) (Location, error) {
	return Location{}, nil
}

func (r PackedFootnote) Update() *CounterUpdate {
	return nil
}

func (r PackedFootnoteEntry) Realize(engine Engine, styles StyleChain) (interface{}, error) {
	return nil, nil
}

func (r PackedFootnoteEntry) ShowSet(p0 StyleChain) Styles {
	return Styles{}
}
