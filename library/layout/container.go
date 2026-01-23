package layout


type BoxElem struct {
	Width Settable
	Height Settable
	Baseline Settable
	Fill Settable
	Stroke Settable
	Radius Settable
	Inset Settable
	Outset Settable
	Clip Settable
	Body Settable
}

type InlineElem struct {
	Body InlineCallback
}

type InlineItem interface { isInlineItem() }

type InlineItemSpace struct {
	V0 Abs
	V1 bool
}
type InlineItemFrame struct { V Frame }

func (InlineItemSpace) isInlineItem() {}
func (InlineItemFrame) isInlineItem() {}

type BlockElem struct {
	Width Settable
	Height Settable
	Breakable Settable
	Fill Settable
	Stroke Settable
	Radius Settable
	Inset Settable
	Outset Settable
	Above Settable
	Below Settable
	Clip Settable
	Sticky Settable
	Body Settable
}

type BlockBody interface { isBlockBody() }

type BlockBodyContent struct { V Content }
type BlockBodySingleLayouter struct { V BlockSingleCallback }
type BlockBodyMultiLayouter struct { V BlockMultiCallback }

func (BlockBodyContent) isBlockBody() {}
func (BlockBodySingleLayouter) isBlockBody() {}
func (BlockBodyMultiLayouter) isBlockBody() {}

type Sizing interface { isSizing() }

type SizingAuto struct{}
type SizingRel struct { V Rel }
type SizingFr struct { V Fr }

func (SizingAuto) isSizing() {}
func (SizingRel) isSizing() {}
func (SizingFr) isSizing() {}

type PackedInline struct{}

func (r BlockElem) New() BlockElem { panic("unimplemented") }

func (r *BlockElem) WithWidth(width Smart) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithHeight(height Sizing) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithBreakable(breakable bool) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithFill(fill *Paint) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithStroke(stroke Sides) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithRadius(radius Corners) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithInset(inset Sides) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithOutset(outset Sides) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithAbove(above Smart) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithBelow(below Smart) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithClip(clip bool) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithSticky(sticky bool) BlockElem { panic("unimplemented") }

func (r *BlockElem) WithBody(body *BlockBody) BlockElem { panic("unimplemented") }

func (r BlockElem) SingleLayouter(captured Packed, f interface{}) BlockElem { panic("unimplemented") }

func (r BlockElem) MultiLayouter(captured Packed, f interface{}) BlockElem { panic("unimplemented") }

func (r BoxElem) New() BoxElem { panic("unimplemented") }

func (r *BoxElem) WithWidth(width Sizing) BoxElem { panic("unimplemented") }

func (r *BoxElem) WithHeight(height Smart) BoxElem { panic("unimplemented") }

func (r *BoxElem) WithBaseline(baseline Rel) BoxElem { panic("unimplemented") }

func (r *BoxElem) WithFill(fill *Paint) BoxElem { panic("unimplemented") }

func (r *BoxElem) WithStroke(stroke Sides) BoxElem { panic("unimplemented") }

func (r *BoxElem) WithRadius(radius Corners) BoxElem { panic("unimplemented") }

func (r *BoxElem) WithInset(inset Sides) BoxElem { panic("unimplemented") }

func (r *BoxElem) WithOutset(outset Sides) BoxElem { panic("unimplemented") }

func (r *BoxElem) WithClip(clip bool) BoxElem { panic("unimplemented") }

func (r *BoxElem) WithBody(body *Content) BoxElem { panic("unimplemented") }

func (r InlineElem) New(body InlineCallback) InlineElem { panic("unimplemented") }

func (r InlineElem) Layouter(captured Packed, callback interface{}) InlineElem { panic("unimplemented") }

func (r PackedInline) Layout(engine Engine, locator Locator, styles StyleChain, region Size) ([]InlineItem, error) { panic("unimplemented") }
