package text


type UnderlineElem struct {
	Stroke Settable
	Offset Settable
	Extent Settable
	Evade Settable
	Background Settable
	Body Content
}

type OverlineElem struct {
	Stroke Settable
	Offset Settable
	Extent Settable
	Evade Settable
	Background Settable
	Body Content
}

type StrikeElem struct {
	Stroke Settable
	Offset Settable
	Extent Settable
	Background Settable
	Body Content
}

type HighlightElem struct {
	Fill Settable
	Stroke Settable
	TopEdge Settable
	BottomEdge Settable
	Extent Settable
	Radius Settable
	Body Content
}

type Decoration struct {
	Line DecoLine
	Extent Abs
}

type DecoLine interface { isDecoLine() }

type DecoLineUnderline struct {
	Stroke Stroke
	Offset Smart
	Evade bool
	Background bool
}
type DecoLineStrikethrough struct {
	Stroke Stroke
	Offset Smart
	Background bool
}
type DecoLineOverline struct {
	Stroke Stroke
	Offset Smart
	Evade bool
	Background bool
}
type DecoLineHighlight struct {
	Fill *Paint
	Stroke Sides
	TopEdge TopEdge
	BottomEdge BottomEdge
	Radius Corners
}

func (DecoLineUnderline) isDecoLine() {}
func (DecoLineStrikethrough) isDecoLine() {}
func (DecoLineOverline) isDecoLine() {}
func (DecoLineHighlight) isDecoLine() {}

func (r HighlightElem) New(body Content) HighlightElem { panic("unimplemented") }

func (r *HighlightElem) WithFill(fill *Paint) HighlightElem { panic("unimplemented") }

func (r *HighlightElem) WithStroke(stroke Sides) HighlightElem { panic("unimplemented") }

func (r *HighlightElem) WithTopEdge(topEdge TopEdge) HighlightElem { panic("unimplemented") }

func (r *HighlightElem) WithBottomEdge(bottomEdge BottomEdge) HighlightElem { panic("unimplemented") }

func (r *HighlightElem) WithExtent(extent Length) HighlightElem { panic("unimplemented") }

func (r *HighlightElem) WithRadius(radius Corners) HighlightElem { panic("unimplemented") }

func (r OverlineElem) New(body Content) OverlineElem { panic("unimplemented") }

func (r *OverlineElem) WithStroke(stroke Smart) OverlineElem { panic("unimplemented") }

func (r *OverlineElem) WithOffset(offset Smart) OverlineElem { panic("unimplemented") }

func (r *OverlineElem) WithExtent(extent Length) OverlineElem { panic("unimplemented") }

func (r *OverlineElem) WithEvade(evade bool) OverlineElem { panic("unimplemented") }

func (r *OverlineElem) WithBackground(background bool) OverlineElem { panic("unimplemented") }

func (r StrikeElem) New(body Content) StrikeElem { panic("unimplemented") }

func (r *StrikeElem) WithStroke(stroke Smart) StrikeElem { panic("unimplemented") }

func (r *StrikeElem) WithOffset(offset Smart) StrikeElem { panic("unimplemented") }

func (r *StrikeElem) WithExtent(extent Length) StrikeElem { panic("unimplemented") }

func (r *StrikeElem) WithBackground(background bool) StrikeElem { panic("unimplemented") }

func (r UnderlineElem) New(body Content) UnderlineElem { panic("unimplemented") }

func (r *UnderlineElem) WithStroke(stroke Smart) UnderlineElem { panic("unimplemented") }

func (r *UnderlineElem) WithOffset(offset Smart) UnderlineElem { panic("unimplemented") }

func (r *UnderlineElem) WithExtent(extent Length) UnderlineElem { panic("unimplemented") }

func (r *UnderlineElem) WithEvade(evade bool) UnderlineElem { panic("unimplemented") }

func (r *UnderlineElem) WithBackground(background bool) UnderlineElem { panic("unimplemented") }
