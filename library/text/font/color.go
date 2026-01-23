package font

type GlyphFrame struct {
	Upem Abs
	Item GlyphFrameItem
}

type GlyphFrameItem int

type ColrBuilder struct{}

type GlyphPainter struct{}

func ShouldOutline(font Font, glyphID GlyphId) bool { panic("unimplemented") }

func NewGlyphFrame(font Font, glyphID uint16) *GlyphFrame { panic("unimplemented") }

func (r ColrBuilder) MoveTo(x float32, y float32) {}

func (r ColrBuilder) LineTo(x float32, y float32) {}

func (r ColrBuilder) QuadTo(x1 float32, y1 float32, x float32, y float32) {}

func (r ColrBuilder) CurveTo(x1 float32, y1 float32, x2 float32, y2 float32, x float32, y float32) {}

func (r ColrBuilder) Close() {}

func (r GlyphFrame) Size() Size { panic("unimplemented") }

func (r GlyphFrameItem) Pos() Point { panic("unimplemented") }

func (r GlyphPainter) OutlineGlyph(glyphID GlyphId) {}

func (r GlyphPainter) PushLayer(mode CompositeMode) {}

func (r GlyphPainter) PopLayer() {}

func (r GlyphPainter) PushTransform(transform Transform) {}

func (r GlyphPainter) Paint(paint Paint) {}

func (r GlyphPainter) PopTransform() {}

func (r GlyphPainter) PushClip() {}

func (r GlyphPainter) PopClip() {}

func (r GlyphPainter) PushClipBox(clipbox ClipBox) {}
