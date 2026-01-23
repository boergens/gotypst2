package text


type UnderlineElem struct {
	Stroke     Settable
	Offset     Settable
	Extent     Settable
	Evade      Settable
	Background Settable
	Body       Content
}

type OverlineElem struct {
	Stroke     Settable
	Offset     Settable
	Extent     Settable
	Evade      Settable
	Background Settable
	Body       Content
}

type StrikeElem struct {
	Stroke     Settable
	Offset     Settable
	Extent     Settable
	Background Settable
	Body       Content
}

type HighlightElem struct {
	Fill       Settable
	Stroke     Settable
	TopEdge    Settable
	BottomEdge Settable
	Extent     Settable
	Radius     Settable
	Body       Content
}

type Decoration struct {
	Line   DecoLine
	Extent Abs
}

type DecoLine interface{ isDecoLine() }

type DecoLineUnderline struct {
	Stroke     Stroke
	Offset     Smart
	Evade      bool
	Background bool
}
type DecoLineStrikethrough struct {
	Stroke     Stroke
	Offset     Smart
	Background bool
}
type DecoLineOverline struct {
	Stroke     Stroke
	Offset     Smart
	Evade      bool
	Background bool
}
type DecoLineHighlight struct {
	Fill       *Paint
	Stroke     Sides
	TopEdge    TopEdge
	BottomEdge BottomEdge
	Radius     Corners
}

func (DecoLineUnderline) isDecoLine()     {}
func (DecoLineStrikethrough) isDecoLine() {}
func (DecoLineOverline) isDecoLine()      {}
func (DecoLineHighlight) isDecoLine()     {}

func (r HighlightElem) New(body Content) HighlightElem {
	return HighlightElem{Body: body}
}

func (r *HighlightElem) WithFill(fill *Paint) HighlightElem {
	r.Fill = Settable{Value: fill, IsSet: true}
	return *r
}

func (r *HighlightElem) WithStroke(stroke Sides) HighlightElem {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}

func (r *HighlightElem) WithTopEdge(topEdge TopEdge) HighlightElem {
	r.TopEdge = Settable{Value: topEdge, IsSet: true}
	return *r
}

func (r *HighlightElem) WithBottomEdge(bottomEdge BottomEdge) HighlightElem {
	r.BottomEdge = Settable{Value: bottomEdge, IsSet: true}
	return *r
}

func (r *HighlightElem) WithExtent(extent Length) HighlightElem {
	r.Extent = Settable{Value: extent, IsSet: true}
	return *r
}

func (r *HighlightElem) WithRadius(radius Corners) HighlightElem {
	r.Radius = Settable{Value: radius, IsSet: true}
	return *r
}

func (r OverlineElem) New(body Content) OverlineElem {
	return OverlineElem{Body: body}
}

func (r *OverlineElem) WithStroke(stroke Smart) OverlineElem {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}

func (r *OverlineElem) WithOffset(offset Smart) OverlineElem {
	r.Offset = Settable{Value: offset, IsSet: true}
	return *r
}

func (r *OverlineElem) WithExtent(extent Length) OverlineElem {
	r.Extent = Settable{Value: extent, IsSet: true}
	return *r
}

func (r *OverlineElem) WithEvade(evade bool) OverlineElem {
	r.Evade = Settable{Value: evade, IsSet: true}
	return *r
}

func (r *OverlineElem) WithBackground(background bool) OverlineElem {
	r.Background = Settable{Value: background, IsSet: true}
	return *r
}

func (r StrikeElem) New(body Content) StrikeElem {
	return StrikeElem{Body: body}
}

func (r *StrikeElem) WithStroke(stroke Smart) StrikeElem {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}

func (r *StrikeElem) WithOffset(offset Smart) StrikeElem {
	r.Offset = Settable{Value: offset, IsSet: true}
	return *r
}

func (r *StrikeElem) WithExtent(extent Length) StrikeElem {
	r.Extent = Settable{Value: extent, IsSet: true}
	return *r
}

func (r *StrikeElem) WithBackground(background bool) StrikeElem {
	r.Background = Settable{Value: background, IsSet: true}
	return *r
}

func (r UnderlineElem) New(body Content) UnderlineElem {
	return UnderlineElem{Body: body}
}

func (r *UnderlineElem) WithStroke(stroke Smart) UnderlineElem {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}

func (r *UnderlineElem) WithOffset(offset Smart) UnderlineElem {
	r.Offset = Settable{Value: offset, IsSet: true}
	return *r
}

func (r *UnderlineElem) WithExtent(extent Length) UnderlineElem {
	r.Extent = Settable{Value: extent, IsSet: true}
	return *r
}

func (r *UnderlineElem) WithEvade(evade bool) UnderlineElem {
	r.Evade = Settable{Value: evade, IsSet: true}
	return *r
}

func (r *UnderlineElem) WithBackground(background bool) UnderlineElem {
	r.Background = Settable{Value: background, IsSet: true}
	return *r
}
