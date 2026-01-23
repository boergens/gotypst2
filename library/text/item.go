package text

type TextItem struct {
	Font   Font
	Size   Abs
	Fill   Paint
	Stroke *FixedStroke
	Lang   Lang
	Region *Region
	Text   string
	Glyphs []Glyph
}

type Glyph struct {
	ID         uint16
	XAdvance   Em
	XOffset    Em
	YAdvance   Em
	YOffset    Em
	RangeField Range
	Span       interface{}
}

type TextItemView struct {
	Item       interface{}
	GlyphRange Range
}

func (r Glyph) Range() Range { panic("unimplemented") }

func (r TextItem) Width() Abs { panic("unimplemented") }

func (r TextItem) Height() Abs { panic("unimplemented") }

func (r TextItem) Bbox() Rect { panic("unimplemented") }

func (r TextItemView) Full(text interface{}) TextItemView { panic("unimplemented") }

func (r TextItemView) FromGlyphRange(text interface{}, glyphRange Range) TextItemView {
	panic("unimplemented")
}

func (r TextItemView) Glyphs() []Glyph { panic("unimplemented") }

func (r TextItemView) GlyphText(glyph Glyph) string { panic("unimplemented") }

func (r TextItemView) Width() Abs { panic("unimplemented") }

func (r TextItemView) Height() Abs { panic("unimplemented") }
