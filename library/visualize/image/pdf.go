package image


type PdfDocument struct {
	Field0 PdfDocumentInner
}

type PdfImage struct {
	Field0 PdfImageInner
}

func (r PdfDocument) New(data Bytes) (PdfDocument, error) { panic("unimplemented") }

func (r PdfDocument) Pdf() Pdf { panic("unimplemented") }

func (r PdfDocument) NumPages() uint { panic("unimplemented") }

func (r PdfImage) New(document PdfDocument, pageIndex uint) *PdfImage { panic("unimplemented") }

func (r PdfImage) Document() PdfDocument { panic("unimplemented") }

func (r PdfImage) Page() Page { panic("unimplemented") }

func (r PdfImage) Width() float32 { panic("unimplemented") }

func (r PdfImage) Height() float32 { panic("unimplemented") }

func (r PdfImage) PageIndex() uint { panic("unimplemented") }
