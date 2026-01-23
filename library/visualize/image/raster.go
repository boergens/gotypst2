package image


type RasterImage struct {
	Field0 RasterImageInner
}

type RasterFormat interface { isRasterFormat() }

type RasterFormatExchange struct { V ExchangeFormat }
type RasterFormatPixel struct { V PixelFormat }

func (RasterFormatExchange) isRasterFormat() {}
func (RasterFormatPixel) isRasterFormat() {}

type ExchangeFormat int

const (
	ExchangeFormatPng ExchangeFormat = iota
	ExchangeFormatJpg
	ExchangeFormatGif
	ExchangeFormatWebp
)

type PixelFormat struct {
	Encoding PixelEncoding
	Width uint32
	Height uint32
}

type PixelEncoding int

const (
	PixelEncodingRgb8 PixelEncoding = iota
	PixelEncodingRgba8
	PixelEncodingLuma8
	PixelEncodingLumaa8
)

func (r ExchangeFormat) Detect(data []uint8) *ExchangeFormat { panic("unimplemented") }

func (r RasterImage) New(data Bytes, format ImplInto, icc Smart) (RasterImage, error) { panic("unimplemented") }

func (r RasterImage) Plain(data Bytes, format ImplInto) (RasterImage, error) { panic("unimplemented") }

func (r RasterImage) Data() Bytes { panic("unimplemented") }

func (r RasterImage) Format() RasterFormat { panic("unimplemented") }

func (r RasterImage) Width() uint32 { panic("unimplemented") }

func (r RasterImage) Height() uint32 { panic("unimplemented") }

func (r RasterImage) ExifRotation() *uint32 { panic("unimplemented") }

func (r RasterImage) Dpi() *float64 { panic("unimplemented") }

func (r RasterImage) Dynamic() DynamicImage { panic("unimplemented") }

func (r RasterImage) Icc() *Bytes { panic("unimplemented") }
