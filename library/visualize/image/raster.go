package image

type RasterImage struct {
	Field0 RasterImageInner
}

type RasterFormat int

type ExchangeFormat int

type PixelFormat struct {
	Encoding PixelEncoding
	Width    uint32
	Height   uint32
}

type PixelEncoding int

func (r ExchangeFormat) Detect(data []uint8) *ExchangeFormat { panic("unimplemented") }

func (r RasterImage) New(data Bytes, format ImplInto, icc Smart) StrResult { panic("unimplemented") }

func (r RasterImage) Plain(data Bytes, format ImplInto) StrResult { panic("unimplemented") }

func (r RasterImage) Data() Bytes { panic("unimplemented") }

func (r RasterImage) Format() RasterFormat { panic("unimplemented") }

func (r RasterImage) Width() uint32 { panic("unimplemented") }

func (r RasterImage) Height() uint32 { panic("unimplemented") }

func (r RasterImage) ExifRotation() *uint32 { panic("unimplemented") }

func (r RasterImage) Dpi() *float64 { panic("unimplemented") }

func (r RasterImage) Dynamic() DynamicImage { panic("unimplemented") }

func (r RasterImage) Icc() *Bytes { panic("unimplemented") }
