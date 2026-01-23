package pdf

type ArtifactElem struct {
	Kind Settable
	Body Content
}

type ArtifactKind int

type TableCellKind int

type TableHeaderScope int

type PdfMarkerTag struct {
	Body Content
	Kind PdfMarkerTagKind
}

type PdfMarkerTagKind int

type DataCell struct{}

type HeaderCell struct{}

type TableSummary struct{}

func NewTableSummary(summary *string, table TableElem) Content { panic("unimplemented") }

func NewHeaderCell(level NonZeroU32, scope TableHeaderScope, cell TableCell) Content {
	panic("unimplemented")
}

func NewDataCell(cell TableCell) Content { panic("unimplemented") }

func (r ArtifactElem) New(body Content) ArtifactElem { panic("unimplemented") }

func (r ArtifactElem) WithKind(kind ArtifactKind) ArtifactElem { panic("unimplemented") }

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
