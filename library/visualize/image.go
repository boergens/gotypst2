package visualize

type ImageElem struct {
	Source  DataSource
	Format  Settable
	Width   Settable
	Height  Settable
	Alt     Settable
	Page    Settable
	Fit     Settable
	Scaling Settable
	Icc     Settable
	Locale  *Locale
}

type ImageFit int

type Image struct {
	Field0 ImageInner
}

type ImageKind int

type ImageFormat int

type VectorFormat int

type ImageScaling int

type PackedImage struct{}

func (r Image) New(kind ImplInto, alt *string, scaling Smart) Image { panic("unimplemented") }

func (r Image) Plain(kind ImplInto) Image { panic("unimplemented") }

func (r Image) Format() ImageFormat { panic("unimplemented") }

func (r Image) Width() float64 { panic("unimplemented") }

func (r Image) Height() float64 { panic("unimplemented") }

func (r Image) Dpi() *float64 { panic("unimplemented") }

func (r Image) Alt() *string { panic("unimplemented") }

func (r Image) Scaling() Smart { panic("unimplemented") }

func (r Image) Kind() ImageKind { panic("unimplemented") }

func (r ImageElem) New(source DataSource) ImageElem { panic("unimplemented") }

func (r ImageElem) WithFormat(format Smart) ImageElem { panic("unimplemented") }

func (r ImageElem) WithWidth(width Smart) ImageElem { panic("unimplemented") }

func (r ImageElem) WithHeight(height Sizing) ImageElem { panic("unimplemented") }

func (r ImageElem) WithAlt(alt *string) ImageElem { panic("unimplemented") }

func (r ImageElem) WithPage(page NonZeroUsize) ImageElem { panic("unimplemented") }

func (r ImageElem) WithFit(fit ImageFit) ImageElem { panic("unimplemented") }

func (r ImageElem) WithScaling(scaling Smart) ImageElem { panic("unimplemented") }

func (r ImageElem) WithIcc(icc Smart) ImageElem { panic("unimplemented") }

func (r ImageElem) WithLocale(locale Locale) ImageElem { panic("unimplemented") }

func (r ImageElem) Decode(span Span, data Spanned, format *Smart, width *Smart, height *Sizing, alt *string, fit *ImageFit, scaling *Smart) StrResult {
	panic("unimplemented")
}

func (r ImageElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r ImageElem) Scope() Scope { panic("unimplemented") }

func (r ImageFormat) Detect(data []uint8) *ImageFormat { panic("unimplemented") }

func (r PackedImage) Synthesize(p0 Engine, styles StyleChain) SourceResult { panic("unimplemented") }

func (r PackedImage) Decode(engine Engine, styles StyleChain) SourceResult { panic("unimplemented") }
