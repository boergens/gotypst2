package visualize


type ImageElem struct {
	Source DataSource
	Format Settable
	Width  Settable
	Height Settable
	Alt    Settable
	Page   Settable
	Fit    Settable
	Scaling Settable
	Icc    Settable
	Locale *Locale
}

type ImageFit int

const (
	ImageFitCover ImageFit = iota
	ImageFitContain
	ImageFitStretch
)

type Image struct {
	Field0 ImageInner
}

type ImageKind interface{ isImageKind() }

type ImageKindRaster struct{ V RasterImage }
type ImageKindSvg struct{ V SvgImage }
type ImageKindPdf struct{ V PdfImage }

func (ImageKindRaster) isImageKind() {}
func (ImageKindSvg) isImageKind()    {}
func (ImageKindPdf) isImageKind()    {}

type ImageFormat interface{ isImageFormat() }

type ImageFormatRaster struct{ V RasterFormat }
type ImageFormatVector struct{ V VectorFormat }

func (ImageFormatRaster) isImageFormat() {}
func (ImageFormatVector) isImageFormat() {}

type VectorFormat int

const (
	VectorFormatSvg VectorFormat = iota
	VectorFormatPdf
)

type ImageScaling int

const (
	ImageScalingSmooth ImageScaling = iota
	ImageScalingPixelated
)

type PackedImage struct{}

func (r Image) New(kind ImplInto, alt *string, scaling Smart) Image {
	k, _ := kind.(ImageKind)
	return Image{Field0: ImageInner{
		Kind:    k,
		Alt:     alt,
		Scaling: scaling,
	}}
}

func (r Image) Plain(kind ImplInto) Image {
	return r.New(kind, nil, SmartAuto{})
}

func (r Image) Format() ImageFormat {
	switch v := r.Field0.Kind.(type) {
	case ImageKindRaster:
		return ImageFormatRaster{V: v.V.Format()}
	case ImageKindSvg:
		return ImageFormatVector{V: VectorFormatSvg}
	case ImageKindPdf:
		return ImageFormatVector{V: VectorFormatPdf}
	default:
		return nil
	}
}

func (r Image) Width() float64 {
	switch v := r.Field0.Kind.(type) {
	case ImageKindRaster:
		return float64(v.V.Width())
	case ImageKindSvg:
		return v.V.Width()
	case ImageKindPdf:
		return float64(v.V.Width())
	default:
		return 0
	}
}

func (r Image) Height() float64 {
	switch v := r.Field0.Kind.(type) {
	case ImageKindRaster:
		return float64(v.V.Height())
	case ImageKindSvg:
		return v.V.Height()
	case ImageKindPdf:
		return float64(v.V.Height())
	default:
		return 0
	}
}

func (r Image) Dpi() *float64 {
	switch v := r.Field0.Kind.(type) {
	case ImageKindRaster:
		return v.V.Dpi()
	case ImageKindSvg:
		dpi := 96.0
		return &dpi
	case ImageKindPdf:
		dpi := 72.0
		return &dpi
	default:
		return nil
	}
}

func (r Image) Alt() *string {
	return r.Field0.Alt
}

func (r Image) Scaling() Smart {
	return r.Field0.Scaling
}

func (r Image) Kind() ImageKind {
	return r.Field0.Kind
}

func (r ImageElem) New(source DataSource) ImageElem {
	return ImageElem{Source: source}
}

func (r *ImageElem) WithFormat(format Smart) ImageElem {
	r.Format = Settable{Value: format, IsSet: true}
	return *r
}

func (r *ImageElem) WithWidth(width Smart) ImageElem {
	r.Width = Settable{Value: width, IsSet: true}
	return *r
}

func (r *ImageElem) WithHeight(height Sizing) ImageElem {
	r.Height = Settable{Value: height, IsSet: true}
	return *r
}

func (r *ImageElem) WithAlt(alt *string) ImageElem {
	r.Alt = Settable{Value: alt, IsSet: true}
	return *r
}

func (r *ImageElem) WithPage(page NonZeroUsize) ImageElem {
	r.Page = Settable{Value: page, IsSet: true}
	return *r
}

func (r *ImageElem) WithFit(fit ImageFit) ImageElem {
	r.Fit = Settable{Value: fit, IsSet: true}
	return *r
}

func (r *ImageElem) WithScaling(scaling Smart) ImageElem {
	r.Scaling = Settable{Value: scaling, IsSet: true}
	return *r
}

func (r *ImageElem) WithIcc(icc Smart) ImageElem {
	r.Icc = Settable{Value: icc, IsSet: true}
	return *r
}

func (r *ImageElem) WithLocale(locale Locale) ImageElem {
	r.Locale = &locale
	return *r
}

func (r ImageElem) Decode(span Span, data Spanned, format *Smart, width *Smart, height *Sizing, alt *string, fit *ImageFit, scaling *Smart) (Content, error) {
	elem := ImageElem{}.New(DataSource{})
	if format != nil {
		elem.Format = Settable{Value: *format, IsSet: true}
	}
	if width != nil {
		elem.Width = Settable{Value: *width, IsSet: true}
	}
	if height != nil {
		elem.Height = Settable{Value: *height, IsSet: true}
	}
	if alt != nil {
		elem.Alt = Settable{Value: alt, IsSet: true}
	}
	if fit != nil {
		elem.Fit = Settable{Value: *fit, IsSet: true}
	}
	if scaling != nil {
		elem.Scaling = Settable{Value: *scaling, IsSet: true}
	}
	c := Content{}.New(elem)
	return c.Spanned(span), nil
}

func (r ImageElem) Constructor() *NativeFuncData {
	return nil
}

func (r ImageElem) Scope() Scope {
	return Scope{}
}

func (r *PackedImage) Synthesize(p0 Engine, styles StyleChain) error {
	return nil
}

func (r PackedImage) Decode(engine Engine, styles StyleChain) (Image, error) {
	return Image{}, nil
}
