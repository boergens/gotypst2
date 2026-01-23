package font


type GlyphFrame struct {
	Upem Abs
	Item GlyphFrameItem
}

type GlyphFrameItem interface{ isGlyphFrameItem() }

type GlyphFrameItemTofu struct {
	V0 Point
	V1 Shape
}
type GlyphFrameItemImage struct {
	V0 Point
	V1 Image
	V2 Size
}

func (GlyphFrameItemTofu) isGlyphFrameItem()  {}
func (GlyphFrameItemImage) isGlyphFrameItem() {}

type ColrBuilder struct{}

type GlyphPainter struct{}

func ShouldOutline(font Font, glyphID GlyphId) bool {
	_ = font
	_ = glyphID
	return false
}

func NewGlyphFrame(font Font, glyphID uint16) *GlyphFrame {
	_ = font
	_ = glyphID
	return nil
}

func (r *ColrBuilder) MoveTo(x float32, y float32) {}

func (r *ColrBuilder) LineTo(x float32, y float32) {}

func (r *ColrBuilder) QuadTo(x1 float32, y1 float32, x float32, y float32) {}

func (r *ColrBuilder) CurveTo(x1 float32, y1 float32, x2 float32, y2 float32, x float32, y float32) {
}

func (r *ColrBuilder) Close() {}

func (r GlyphFrame) Size() Size {
	return Size{}
}

func (r *GlyphPainter) OutlineGlyph(glyphID GlyphId) {}

func (r *GlyphPainter) PushLayer(mode CompositeMode) {}

func (r *GlyphPainter) PopLayer() {}

func (r *GlyphPainter) PushTransform(transform Transform) {}

func (r *GlyphPainter) Paint(paint Paint) {}

func (r *GlyphPainter) PopTransform() {}

func (r *GlyphPainter) PushClip() {}

func (r *GlyphPainter) PopClip() {}

func (r *GlyphPainter) PushClipBox(clipbox ClipBox) {}
