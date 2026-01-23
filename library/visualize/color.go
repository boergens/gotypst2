package visualize


type Oklab int

type Oklch int

type LinearRgb int

type Rgb int

type Hsl int

type Hsv int

type Luma int

type Color interface { isColor() }

type ColorLuma struct { V Luma }
type ColorOklab struct { V Oklab }
type ColorOklch struct { V Oklch }
type ColorRgb struct { V Rgb }
type ColorLinearRgb struct { V LinearRgb }
type ColorCmyk struct { V Cmyk }
type ColorHsl struct { V Hsl }
type ColorHsv struct { V Hsv }

func (ColorLuma) isColor() {}
func (ColorOklab) isColor() {}
func (ColorOklch) isColor() {}
func (ColorRgb) isColor() {}
func (ColorLinearRgb) isColor() {}
func (ColorCmyk) isColor() {}
func (ColorHsl) isColor() {}
func (ColorHsv) isColor() {}

type Cmyk struct {
	C float32
	M float32
	Y float32
	K float32
}

type WeightedColor struct {
	Color Color
	Weight float64
}

type ColorSpace int

const (
	ColorSpaceOklab ColorSpace = iota
	ColorSpaceOklch
	ColorSpaceSrgb
	ColorSpaceD65Gray
	ColorSpaceLinearRgb
	ColorSpaceHsl
	ColorSpaceHsv
	ColorSpaceCmyk
)

type RatioComponent struct {
	Field0 Ratio
}

type ChromaComponent struct {
	Field0 float32
}

type Component struct {
	Field0 Ratio
}

func (r ColorSpace) HueIndex() *uint {
	switch r {
	case ColorSpaceHsl, ColorSpaceHsv:
		idx := uint(0)
		return &idx
	case ColorSpaceOklch:
		idx := uint(2)
		return &idx
	default:
		return nil
	}
}

func (r WeightedColor) New(color Color, weight float64) WeightedColor {
	return WeightedColor{Color: color, Weight: weight}
}
