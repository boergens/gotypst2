package image


type SvgImage struct {
	Field0 SvgImageInner
}

func (r SvgImage) New(data Bytes) (SvgImage, error) { panic("unimplemented") }

func (r SvgImage) WithFontsImages(data Bytes, world Tracked, families []string, svgFile *FileId) (SvgImage, error) { panic("unimplemented") }

func (r SvgImage) Data() Bytes { panic("unimplemented") }

func (r SvgImage) Width() float64 { panic("unimplemented") }

func (r SvgImage) Height() float64 { panic("unimplemented") }

func (r SvgImage) Tree() Tree { panic("unimplemented") }
