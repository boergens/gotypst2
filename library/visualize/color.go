package visualize

type Oklab int

type Oklch int

type LinearRgb int

type Rgb int

type Hsl int

type Hsv int

type Luma int

type Color int

type Cmyk struct {
	C float32
	M float32
	Y float32
	K float32
}

type WeightedColor struct {
	Color  Color
	Weight float64
}

type ColorSpace int

type RatioComponent struct {
	Field0 Ratio
}

type ChromaComponent struct {
	Field0 float32
}

type Component struct {
	Field0 Ratio
}

func (r Color) Luma(args Args) SourceResult { panic("unimplemented") }

func (r Color) Oklab(args Args) SourceResult { panic("unimplemented") }

func (r Color) Oklch(args Args) SourceResult { panic("unimplemented") }

func (r Color) LinearRgb(args Args) SourceResult { panic("unimplemented") }

func (r Color) Rgb(args Args) SourceResult { panic("unimplemented") }

func (r Color) Cmyk(args Args) SourceResult { panic("unimplemented") }

func (r Color) Hsl(args Args) SourceResult { panic("unimplemented") }

func (r Color) Hsv(args Args) SourceResult { panic("unimplemented") }

func (r Color) Components(alpha bool) Array { panic("unimplemented") }

func (r Color) Space() ColorSpace { panic("unimplemented") }

func (r Color) ToHex() string { panic("unimplemented") }

func (r Color) Lighten(factor Ratio) Color { panic("unimplemented") }

func (r Color) Darken(factor Ratio) Color { panic("unimplemented") }

func (r Color) Saturate(span Span, factor Ratio) SourceResult { panic("unimplemented") }

func (r Color) Desaturate(span Span, factor Ratio) SourceResult { panic("unimplemented") }

func (r Color) Negate(space ColorSpace) Color { panic("unimplemented") }

func (r Color) Rotate(span Span, angle Angle, space ColorSpace) SourceResult { panic("unimplemented") }

func (r Color) Mix(colors []WeightedColor, space ColorSpace) StrResult { panic("unimplemented") }

func (r Color) Transparentize(scale Ratio) StrResult { panic("unimplemented") }

func (r Color) Opacify(scale Ratio) StrResult { panic("unimplemented") }

func (r Color) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Color) Scope() Scope { panic("unimplemented") }

func (r Color) MixIter(colors ImplIntoIterator, space ColorSpace) StrResult { panic("unimplemented") }

func (r Color) FromU8(r uint8, g uint8, b uint8, a uint8) Color { panic("unimplemented") }

func (r Color) FromU32(color uint32) Color { panic("unimplemented") }

func (r Color) Alpha() *float32 { panic("unimplemented") }

func (r Color) WithAlpha(alpha float32) Color { panic("unimplemented") }

func (r Color) ToVec4() [4]float32 { panic("unimplemented") }

func (r Color) ToVec4U8() [4]uint8 { panic("unimplemented") }

func (r Color) ToSpace(space ColorSpace) Color { panic("unimplemented") }

func (r Color) ToLuma() Luma { panic("unimplemented") }

func (r Color) ToOklab() Oklab { panic("unimplemented") }

func (r Color) ToOklch() Oklch { panic("unimplemented") }

func (r Color) ToRgb() Rgb { panic("unimplemented") }

func (r Color) ToLinearRgb() LinearRgb { panic("unimplemented") }

func (r Color) ToCmyk() Cmyk { panic("unimplemented") }

func (r Color) ToHsl() Hsl { panic("unimplemented") }

func (r Color) ToHsv() Hsv { panic("unimplemented") }

func (r Color) Repr() string { panic("unimplemented") }

func (r Color) FromStr(hexStr string) (Color, error) { panic("unimplemented") }

func (r ColorSpace) HueIndex() *uint { panic("unimplemented") }

func (r WeightedColor) New(color Color, weight float64) WeightedColor { panic("unimplemented") }
