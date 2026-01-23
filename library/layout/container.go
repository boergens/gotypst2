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

func (r BlockElem) New() BlockElem { return BlockElem{} }

func (r *BlockElem) WithWidth(width Smart) BlockElem { return *r }

func (r *BlockElem) WithHeight(height Sizing) BlockElem { return *r }

func (r *BlockElem) WithBreakable(breakable bool) BlockElem { return *r }

func (r *BlockElem) WithFill(fill *Paint) BlockElem { return *r }

func (r *BlockElem) WithStroke(stroke Sides) BlockElem { return *r }

func (r *BlockElem) WithRadius(radius Corners) BlockElem { return *r }

func (r *BlockElem) WithInset(inset Sides) BlockElem { return *r }

func (r *BlockElem) WithOutset(outset Sides) BlockElem { return *r }

func (r *BlockElem) WithAbove(above Smart) BlockElem { return *r }

func (r *BlockElem) WithBelow(below Smart) BlockElem { return *r }

func (r *BlockElem) WithClip(clip bool) BlockElem { return *r }

func (r *BlockElem) WithSticky(sticky bool) BlockElem { return *r }

func (r *BlockElem) WithBody(body *BlockBody) BlockElem { return *r }

func (r BlockElem) SingleLayouter(captured Packed, f interface{}) BlockElem {
	elem := BlockElem{}.New()
	result := (&elem).WithBreakable(false)
	callback := BlockSingleCallback{}.New(captured, f)
	body := BlockBody(BlockBodySingleLayouter{V: callback})
	return (&result).WithBody(&body)
}

func (r BlockElem) MultiLayouter(captured Packed, f interface{}) BlockElem {
	elem := BlockElem{}.New()
	callback := BlockMultiCallback{}.New(captured, f)
	body := BlockBody(BlockBodyMultiLayouter{V: callback})
	return (&elem).WithBody(&body)
}

func (r BoxElem) New() BoxElem { return BoxElem{} }

func (r *BoxElem) WithWidth(width Sizing) BoxElem { return *r }

func (r *BoxElem) WithHeight(height Smart) BoxElem { return *r }

func (r *BoxElem) WithBaseline(baseline Rel) BoxElem { return *r }

func (r *BoxElem) WithFill(fill *Paint) BoxElem { return *r }

func (r *BoxElem) WithStroke(stroke Sides) BoxElem { return *r }

func (r *BoxElem) WithRadius(radius Corners) BoxElem { return *r }

func (r *BoxElem) WithInset(inset Sides) BoxElem { return *r }

func (r *BoxElem) WithOutset(outset Sides) BoxElem { return *r }

func (r *BoxElem) WithClip(clip bool) BoxElem { return *r }

func (r *BoxElem) WithBody(body *Content) BoxElem { return *r }

func (r InlineElem) New(body InlineCallback) InlineElem {
	return InlineElem{Body: body}
}

func (r InlineElem) Layouter(captured Packed, callback interface{}) InlineElem {
	cb := InlineCallback{}.New(captured, callback)
	return InlineElem{}.New(cb)
}

func (r PackedInline) Layout(engine Engine, locator Locator, styles StyleChain, region Size) ([]InlineItem, error) {
	return nil, nil
}
