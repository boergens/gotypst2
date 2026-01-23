package image

// PdfDocumentInner is the internal representation of a PdfDocument.
type PdfDocumentInner struct {
	Pdf  Pdf
	Data Bytes
}

// PdfImageInner is the internal representation of a PdfImage.
type PdfImageInner struct {
	Document  PdfDocument
	PageIndex uint
	Width     float32
	Height    float32
}

type PdfDocument struct {
	Field0 PdfDocumentInner
}

type PdfImage struct {
	Field0 PdfImageInner
}

func (r PdfDocument) New(data Bytes) (PdfDocument, error) {
	pdf, err := Pdf{}.New(data)
	if err != nil {
		return PdfDocument{}, err
	}
	return PdfDocument{Field0: PdfDocumentInner{Pdf: pdf, Data: data}}, nil
}

func (r PdfDocument) Pdf() Pdf {
	return r.Field0.Pdf
}

func (r PdfDocument) NumPages() uint {
	return uint(len(r.Field0.Pdf.Pages()))
}

func (r PdfImage) New(document PdfDocument, pageIndex uint) *PdfImage {
	pages := document.Field0.Pdf.Pages()
	if pageIndex >= uint(len(pages)) {
		return nil
	}
	page := pages[pageIndex]
	width, height := page.RenderDimensions()
	img := PdfImage{Field0: PdfImageInner{
		Document:  document,
		PageIndex: pageIndex,
		Width:     width,
		Height:    height,
	}}
	return &img
}

func (r PdfImage) Document() PdfDocument {
	return r.Field0.Document
}

func (r PdfImage) Page() Page {
	return r.Field0.Document.Field0.Pdf.Pages()[r.Field0.PageIndex]
}

func (r PdfImage) Width() float32 {
	return r.Field0.Width
}

func (r PdfImage) Height() float32 {
	return r.Field0.Height
}

func (r PdfImage) PageIndex() uint {
	return r.Field0.PageIndex
}
