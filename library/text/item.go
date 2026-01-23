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

func (r Glyph) Range() Range {
	return r.RangeField
}

func (r TextItem) Width() Abs {
	var w Abs
	for _, g := range r.Glyphs {
		w += Abs(g.XAdvance.Resolve(r.Size))
	}
	return w
}

func (r TextItem) Height() Abs {
	return r.Size
}

func (r TextItem) Bbox() Rect {
	return Rect{}
}

func (r TextItemView) Full(text interface{}) TextItemView {
	return TextItemView{Item: text, GlyphRange: Range{}}
}

func (r TextItemView) FromGlyphRange(text interface{}, glyphRange Range) TextItemView {
	return TextItemView{Item: text, GlyphRange: glyphRange}
}

func (r TextItemView) Glyphs() []Glyph {
	return nil
}

func (r TextItemView) GlyphText(glyph Glyph) string {
	_ = glyph
	return ""
}

func (r TextItemView) Width() Abs {
	return 0
}

func (r TextItemView) Height() Abs {
	return 0
}
