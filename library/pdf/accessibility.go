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

type TableCellKind interface { isTableCellKind() }

type TableCellKindHeader struct {
	V0 NonZeroU32
	V1 TableHeaderScope
}
type TableCellKindFooter struct{}
type TableCellKindData struct{}

func (TableCellKindHeader) isTableCellKind() {}
func (TableCellKindFooter) isTableCellKind() {}
func (TableCellKindData) isTableCellKind() {}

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

type PdfMarkerTagKind interface { isPdfMarkerTagKind() }

type PdfMarkerTagKindOutlineBody struct{}
type PdfMarkerTagKindBibliography struct { V bool }
type PdfMarkerTagKindBibEntry struct{}
type PdfMarkerTagKindListItemLabel struct{}
type PdfMarkerTagKindListItemBody struct{}
type PdfMarkerTagKindTermsItemLabel struct{}
type PdfMarkerTagKindTermsItemBody struct{}
type PdfMarkerTagKindLabel struct{}

func (PdfMarkerTagKindOutlineBody) isPdfMarkerTagKind() {}
func (PdfMarkerTagKindBibliography) isPdfMarkerTagKind() {}
func (PdfMarkerTagKindBibEntry) isPdfMarkerTagKind() {}
func (PdfMarkerTagKindListItemLabel) isPdfMarkerTagKind() {}
func (PdfMarkerTagKindListItemBody) isPdfMarkerTagKind() {}
func (PdfMarkerTagKindTermsItemLabel) isPdfMarkerTagKind() {}
func (PdfMarkerTagKindTermsItemBody) isPdfMarkerTagKind() {}
func (PdfMarkerTagKindLabel) isPdfMarkerTagKind() {}

type DataCell struct{}

type HeaderCell struct{}

type TableSummary struct{}

func NewTableSummary(summary *string, table TableElem) Content { panic("unimplemented") }

func NewHeaderCell(level NonZeroU32, scope TableHeaderScope, cell TableCell) Content { panic("unimplemented") }

func NewDataCell(cell TableCell) Content { panic("unimplemented") }

func (r ArtifactElem) New(body Content) ArtifactElem { panic("unimplemented") }

func (r *ArtifactElem) WithKind(kind ArtifactKind) ArtifactElem { panic("unimplemented") }

func (r DataCell) Data() NativeFuncData { panic("unimplemented") }

func (r HeaderCell) Data() NativeFuncData { panic("unimplemented") }

func (r PdfMarkerTag) New(body Content, kind PdfMarkerTagKind) PdfMarkerTag { panic("unimplemented") }

func (r PdfMarkerTag) OutlineBody(body Content) Content { panic("unimplemented") }

func (r PdfMarkerTag) Bibliography(numbered bool, body Content) Content { panic("unimplemented") }

func (r PdfMarkerTag) BibEntry(body Content) Content { panic("unimplemented") }

func (r PdfMarkerTag) ListItemLabel(body Content) Content { panic("unimplemented") }

func (r PdfMarkerTag) ListItemBody(body Content) Content { panic("unimplemented") }

func (r PdfMarkerTag) TermsItemLabel(body Content) Content { panic("unimplemented") }

func (r PdfMarkerTag) TermsItemBody(body Content) Content { panic("unimplemented") }

func (r PdfMarkerTag) Label(body Content) Content { panic("unimplemented") }

func (r TableHeaderScope) RefersToColumn() bool { panic("unimplemented") }

func (r TableHeaderScope) RefersToRow() bool { panic("unimplemented") }

func (r TableSummary) Data() NativeFuncData { panic("unimplemented") }
