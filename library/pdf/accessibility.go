package pdf


type ArtifactElem struct {
	Kind Settable
	Body Content
}

type ArtifactKind int

const (
	ArtifactKindHeader ArtifactKind = iota
	ArtifactKindFooter
	ArtifactKindPage
	ArtifactKindOther
)

type TableCellKind interface{ isTableCellKind() }

type TableCellKindHeader struct {
	V0 NonZeroU32
	V1 TableHeaderScope
}
type TableCellKindFooter struct{}
type TableCellKindData struct{}

func (TableCellKindHeader) isTableCellKind() {}
func (TableCellKindFooter) isTableCellKind() {}
func (TableCellKindData) isTableCellKind()   {}

type TableHeaderScope int

const (
	TableHeaderScopeBoth TableHeaderScope = iota
	TableHeaderScopeColumn
	TableHeaderScopeRow
)

type PdfMarkerTag struct {
	Body Content
	Kind PdfMarkerTagKind
}

type PdfMarkerTagKind interface{ isPdfMarkerTagKind() }

type PdfMarkerTagKindOutlineBody struct{}
type PdfMarkerTagKindBibliography struct{ V bool }
type PdfMarkerTagKindBibEntry struct{}
type PdfMarkerTagKindListItemLabel struct{}
type PdfMarkerTagKindListItemBody struct{}
type PdfMarkerTagKindTermsItemLabel struct{}
type PdfMarkerTagKindTermsItemBody struct{}
type PdfMarkerTagKindLabel struct{}

func (PdfMarkerTagKindOutlineBody) isPdfMarkerTagKind()   {}
func (PdfMarkerTagKindBibliography) isPdfMarkerTagKind()  {}
func (PdfMarkerTagKindBibEntry) isPdfMarkerTagKind()      {}
func (PdfMarkerTagKindListItemLabel) isPdfMarkerTagKind() {}
func (PdfMarkerTagKindListItemBody) isPdfMarkerTagKind()  {}
func (PdfMarkerTagKindTermsItemLabel) isPdfMarkerTagKind() {}
func (PdfMarkerTagKindTermsItemBody) isPdfMarkerTagKind()  {}
func (PdfMarkerTagKindLabel) isPdfMarkerTagKind()          {}

type DataCell struct{}

type HeaderCell struct{}

type TableSummary struct{}

func NewTableSummary(summary *string, table TableElem) Content {
	_ = summary
	_ = table
	return Content{}
}

func NewHeaderCell(level NonZeroU32, scope TableHeaderScope, cell TableCell) Content {
	_ = level
	_ = scope
	_ = cell
	return Content{}
}

func NewDataCell(cell TableCell) Content {
	_ = cell
	return Content{}
}

func (r ArtifactElem) New(body Content) ArtifactElem {
	return ArtifactElem{Body: body}
}

func (r *ArtifactElem) WithKind(kind ArtifactKind) ArtifactElem {
	r.Kind = Settable{Value: kind, IsSet: true}
	return *r
}

func (r DataCell) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r HeaderCell) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r PdfMarkerTag) New(body Content, kind PdfMarkerTagKind) PdfMarkerTag {
	return PdfMarkerTag{Body: body, Kind: kind}
}

func (r PdfMarkerTag) OutlineBody(body Content) Content {
	tag := PdfMarkerTag{}.New(body, PdfMarkerTagKindOutlineBody{})
	return tag.pack()
}

func (r PdfMarkerTag) Bibliography(numbered bool, body Content) Content {
	tag := PdfMarkerTag{}.New(body, PdfMarkerTagKindBibliography{V: numbered})
	return tag.pack()
}

func (r PdfMarkerTag) BibEntry(body Content) Content {
	tag := PdfMarkerTag{}.New(body, PdfMarkerTagKindBibEntry{})
	return tag.pack()
}

func (r PdfMarkerTag) ListItemLabel(body Content) Content {
	tag := PdfMarkerTag{}.New(body, PdfMarkerTagKindListItemLabel{})
	return tag.pack()
}

func (r PdfMarkerTag) ListItemBody(body Content) Content {
	tag := PdfMarkerTag{}.New(body, PdfMarkerTagKindListItemBody{})
	return tag.pack()
}

func (r PdfMarkerTag) TermsItemLabel(body Content) Content {
	tag := PdfMarkerTag{}.New(body, PdfMarkerTagKindTermsItemLabel{})
	return tag.pack()
}

func (r PdfMarkerTag) TermsItemBody(body Content) Content {
	tag := PdfMarkerTag{}.New(body, PdfMarkerTagKindTermsItemBody{})
	return tag.pack()
}

func (r PdfMarkerTag) Label(body Content) Content {
	tag := PdfMarkerTag{}.New(body, PdfMarkerTagKindLabel{})
	return tag.pack()
}

func (r TableHeaderScope) RefersToColumn() bool {
	return r == TableHeaderScopeBoth || r == TableHeaderScopeColumn
}

func (r TableHeaderScope) RefersToRow() bool {
	return r == TableHeaderScopeBoth || r == TableHeaderScopeRow
}

func (r TableSummary) Data() NativeFuncData {
	return NativeFuncData{}
}

// pack converts a PdfMarkerTag to Content (stub).
func (r PdfMarkerTag) pack() Content {
	return Content{}
}
